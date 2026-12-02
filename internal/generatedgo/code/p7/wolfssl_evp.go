package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EVP_CIPHER_CTX_free(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	if l0 != 0 {
		v2 = F_wolfSSL_EVP_CIPHER_CTX_cleanup(m, l0)
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			F_wolfSSL_Free(m, l0)
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_wolfSSL_EVP_CIPHER_CTX_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	if l0 != 0 {
		v4 = int32(0)
		base.MemoryFill(m, l0+int32(4), v4, int32(520))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4
		v9 = int32(65281)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v9)
	} else {
	}
	return
}
func F_wolfSSL_EVP_CIPHER_CTX_iv_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	v2 = int32(0)
	if l0 == v2 {
		v18 = v2
		return v18
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
		switch v6 - int32(1) {
		case 0, 1, 2, 3, 4, 5, 38:
			v18 = int32(16)
			return v18
		default:
			v18 = int32(0)
			return v18
		case 9, 11:
			return int32(8)
		case 20, 21, 22:
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
			if v9 != 0 {
				v11 = v9
			} else {
				v11 = int32(12)
			}
			return v11
		case 37:
			return int32(12)
		}
	}
}
func F_wolfSSL_EVP_CipherUpdate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v23 int32
	_ = v23
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	v6 = int32(0)
	if l0 == v6 {
		v452 = v6
		return v452
	} else {
		if l2 == int32(0) {
			v452 = v6
			return v452
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
			if l3 != 0 {
				if l3 == int32(0) {
					v452 = v6
					return v452
				} else {
					if l4 < int32(0) {
						v452 = v6
						return v452
					} else {
						v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
						switch v23 - int32(15) {
						case 0:
							if l1 == int32(0) {
								return int32(0)
							} else {
								if l4 == int32(0) {
								} else {
									base.MemoryCopy(m, l1, l3, l4)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
								return int32(1)
							}
						default:
							v202 = int32(0)
							v203 = base.B2i32(l1 != v202)
							if l1 == v202 {
								v452 = v203
								return v452
							} else {
								if l4 == int32(0) {
									v452 = v203
									return v452
								} else {
									v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
									if v208 <= int32(0) {
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v226 = l3
										v227 = l4
										v228 = v208
										v229 = v211
									} else {
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										if v212 < l4+v208 {
											v216 = v212 - v208
										} else {
											v216 = l4
										}
										if v216 != 0 {
											base.MemoryCopy(m, l0+v208+int32(436), l3, v216)
										} else {
										}
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
										v222 = v221 + v216
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v222
										v226 = l3 + v216
										v227 = l4 - v216
										v228 = v222
										v229 = v212
									}
									if v228 != v229 {
										v319 = l1
										v320 = v229
										v321 = int32(1)
										v322 = base.I32_div_s(v227, v320)
										if int32(0) < v322 {
											v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v325 != 0 {
												v340 = v319
												v341 = v320
											} else {
												v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
												if v326 != int32(1) {
													v340 = v319
													v341 = v320
												} else {
													if v320 != 0 {
														base.MemoryCopy(m, v319, l0+int32(456), v320)
													} else {
													}
													v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v332 + v333
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
													v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v340 = v319 + v338
													v341 = v338
												}
											}
											v342 = v341 * v322
											v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
											switch v344 - int32(1) {
											case 0, 1, 2:
												v348 = l0 + int32(32)
												v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v349 != 0 {
													v350 = F_wc_AesCbcEncrypt(m, v348, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v350 == int32(0))
												} else {
													v353 = F_wc_AesCbcDecrypt(m, v348, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v353 == int32(0))
												}
											case 3, 4, 5:
												v358 = F_wc_AesCtrEncrypt(m, l0+int32(32), v340, v226, v342)
												mBase = m.M
												v390 = base.B2i32(v358 == int32(0))
											case 6, 7, 8:
												v362 = l0 + int32(32)
												v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v363 != 0 {
													v364 = F_wc_AesEcbEncrypt(m, v362, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v364 == int32(0))
												} else {
													v367 = F_wc_AesEcbDecrypt(m, v362, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v367 == int32(0))
												}
											case 9:
												v371 = l0 + int32(32)
												v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v372 != 0 {
													v373 = F_wc_Des_CbcEncrypt(m, v371, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v373 == int32(0))
												} else {
													v376 = F_wc_Des_CbcDecrypt(m, v371, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v376 == int32(0))
												}
											default:
												v386 = int32(0)
												v390 = base.B2i32(v386 == int32(0))
											case 11:
												v380 = l0 + int32(32)
												v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v381 != 0 {
													v382 = F_wc_Des3_CbcEncrypt(m, v380, v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v382 == int32(0))
												} else {
													v385 = F_wc_Des3_CbcDecrypt(m, v380, v340, v226, v342)
													mBase = m.M
													v386 = v385
													v390 = base.B2i32(v386 == int32(0))
												}
											}
											if v390 == int32(0) {
												return int32(0)
											} else {
												v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v396 = v395 * v322
												v397 = v227 - v396
												v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v398 != 0 {
													v422 = v396
												} else {
													v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
													v400 = int32(1)
													v402 = int32(0)
													if base.B2i32(v399&v400 == v402)&base.B2i32(v395 != v400) == v402 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
														v422 = v396
													} else {
														if v397 != 0 {
															v422 = v396
														} else {
															v411 = int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v411
															v415 = v395 * (v322 - v411)
															if v395 == int32(0) {
																v422 = v415
															} else {
																base.MemoryCopy(m, l0+int32(456), v340+v415, v395)
																v422 = v415
															}
														}
													}
												}
												v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v423 + v422
												v428 = v226 + v396
												v429 = v397
												if v429 <= int32(0) {
													v452 = v321
												} else {
													v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
													if v435 < v436+v429 {
														v440 = v435 - v436
													} else {
														v440 = v429
													}
													if v440 != 0 {
														base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
													} else {
													}
													v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
													v452 = v321
												}
												return v452
											}
										} else {
											v428 = v226
											v429 = v227
											if v429 <= int32(0) {
												v452 = v321
											} else {
												v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
												if v435 < v436+v429 {
													v440 = v435 - v436
												} else {
													v440 = v429
												}
												if v440 != 0 {
													base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
												} else {
												}
												v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
												v452 = v321
											}
											return v452
										}
									} else {
										v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
										if v232 != 0 {
											v251 = l1
											v252 = v229
											v253 = l1
										} else {
											v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
											if v233 == int32(1) {
												if v229 != 0 {
													base.MemoryCopy(m, l1, l0+int32(456), v229)
												} else {
												}
												v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v239 + v240
												v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v245 = l1 + v243
												v246 = v243
											} else {
												v245 = l1
												v246 = v229
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(1)
											v251 = v245
											v252 = v246
											v253 = l0 + int32(456)
										}
										v255 = l0 + int32(436)
										v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
										switch v257 - int32(1) {
										case 0, 1, 2:
											v261 = l0 + int32(32)
											v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v262 != 0 {
												v263 = F_wc_AesCbcEncrypt(m, v261, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v263 == int32(0))
											} else {
												v266 = F_wc_AesCbcDecrypt(m, v261, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v266 == int32(0))
											}
										case 3, 4, 5:
											v271 = F_wc_AesCtrEncrypt(m, l0+int32(32), v253, v255, v252)
											mBase = m.M
											v303 = base.B2i32(v271 == int32(0))
										case 6, 7, 8:
											v275 = l0 + int32(32)
											v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v276 != 0 {
												v277 = F_wc_AesEcbEncrypt(m, v275, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v277 == int32(0))
											} else {
												v280 = F_wc_AesEcbDecrypt(m, v275, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v280 == int32(0))
											}
										case 9:
											v284 = l0 + int32(32)
											v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v285 != 0 {
												v286 = F_wc_Des_CbcEncrypt(m, v284, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v286 == int32(0))
											} else {
												v289 = F_wc_Des_CbcDecrypt(m, v284, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v289 == int32(0))
											}
										default:
											v299 = int32(0)
											v303 = base.B2i32(v299 == int32(0))
										case 11:
											v293 = l0 + int32(32)
											v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v294 != 0 {
												v295 = F_wc_Des3_CbcEncrypt(m, v293, v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v295 == int32(0))
											} else {
												v298 = F_wc_Des3_CbcDecrypt(m, v293, v253, v255, v252)
												mBase = m.M
												v299 = v298
												v303 = base.B2i32(v299 == int32(0))
											}
										}
										if v303 == int32(0) {
											return int32(0)
										} else {
											v308 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v308
											v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v311 == v308 {
												v319 = v251
												v320 = v310
											} else {
												v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v314 + v310
												v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v319 = v251 + v317
												v320 = v317
											}
											v321 = int32(1)
											v322 = base.I32_div_s(v227, v320)
											if int32(0) < v322 {
												v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v325 != 0 {
													v340 = v319
													v341 = v320
												} else {
													v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
													if v326 != int32(1) {
														v340 = v319
														v341 = v320
													} else {
														if v320 != 0 {
															base.MemoryCopy(m, v319, l0+int32(456), v320)
														} else {
														}
														v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v332 + v333
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
														v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v340 = v319 + v338
														v341 = v338
													}
												}
												v342 = v341 * v322
												v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
												switch v344 - int32(1) {
												case 0, 1, 2:
													v348 = l0 + int32(32)
													v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v349 != 0 {
														v350 = F_wc_AesCbcEncrypt(m, v348, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v350 == int32(0))
													} else {
														v353 = F_wc_AesCbcDecrypt(m, v348, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v353 == int32(0))
													}
												case 3, 4, 5:
													v358 = F_wc_AesCtrEncrypt(m, l0+int32(32), v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v358 == int32(0))
												case 6, 7, 8:
													v362 = l0 + int32(32)
													v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v363 != 0 {
														v364 = F_wc_AesEcbEncrypt(m, v362, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v364 == int32(0))
													} else {
														v367 = F_wc_AesEcbDecrypt(m, v362, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v367 == int32(0))
													}
												case 9:
													v371 = l0 + int32(32)
													v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v372 != 0 {
														v373 = F_wc_Des_CbcEncrypt(m, v371, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v373 == int32(0))
													} else {
														v376 = F_wc_Des_CbcDecrypt(m, v371, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v376 == int32(0))
													}
												default:
													v386 = int32(0)
													v390 = base.B2i32(v386 == int32(0))
												case 11:
													v380 = l0 + int32(32)
													v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v381 != 0 {
														v382 = F_wc_Des3_CbcEncrypt(m, v380, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v382 == int32(0))
													} else {
														v385 = F_wc_Des3_CbcDecrypt(m, v380, v340, v226, v342)
														mBase = m.M
														v386 = v385
														v390 = base.B2i32(v386 == int32(0))
													}
												}
												if v390 == int32(0) {
													return int32(0)
												} else {
													v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v396 = v395 * v322
													v397 = v227 - v396
													v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v398 != 0 {
														v422 = v396
													} else {
														v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
														v400 = int32(1)
														v402 = int32(0)
														if base.B2i32(v399&v400 == v402)&base.B2i32(v395 != v400) == v402 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
															v422 = v396
														} else {
															if v397 != 0 {
																v422 = v396
															} else {
																v411 = int32(1)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v411
																v415 = v395 * (v322 - v411)
																if v395 == int32(0) {
																	v422 = v415
																} else {
																	base.MemoryCopy(m, l0+int32(456), v340+v415, v395)
																	v422 = v415
																}
															}
														}
													}
													v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v423 + v422
													v428 = v226 + v396
													v429 = v397
													if v429 <= int32(0) {
														v452 = v321
													} else {
														v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
														if v435 < v436+v429 {
															v440 = v435 - v436
														} else {
															v440 = v429
														}
														if v440 != 0 {
															base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
														} else {
														}
														v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
														v452 = v321
													}
													return v452
												}
											} else {
												v428 = v226
												v429 = v227
												if v429 <= int32(0) {
													v452 = v321
												} else {
													v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
													if v435 < v436+v429 {
														v440 = v435 - v436
													} else {
														v440 = v429
													}
													if v440 != 0 {
														base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
													} else {
													}
													v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
													v452 = v321
												}
												return v452
											}
										}
									}
								}
							}
						case 6, 7, 8:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
							if l1 != 0 {
								if l4 == int32(0) {
									return int32(1)
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
									if base.Ui32(v38^int32(2147483647)) < base.Ui32(l4) {
										return int32(-125)
									} else {
										v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
										v46 = F_wolfSSL_Realloc(m, v44, l4+v38)
										mBase = m.M
										v49 = m.ExcPending
										if v49 != 0 {
											return int32(0)
										} else {
											if v46 == int32(0) {
												v87 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
												return v87
											} else {
												if l4 != 0 {
													v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
													base.MemoryCopy(m, v46+v52, l3, l4)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4))) = v46
												v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4))) = v56 + l4
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
												return int32(1)
											}
										}
									}
								}
							} else {
								if l4 == int32(0) {
									return int32(1)
								} else {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
									if base.Ui32(v67^int32(2147483647)) < base.Ui32(l4) {
										v87 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
										return v87
									} else {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
										v73 = F_wolfSSL_Realloc(m, v71, l4+v67)
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											if v73 == int32(0) {
												v87 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
												return v87
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v73
												if l4 != 0 {
													v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
													base.MemoryCopy(m, v73+v78, l3, l4)
												} else {
												}
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v81 + l4
												return int32(1)
											}
										}
									}
								}
							}
						case 23:
							v92 = l0 + int32(32)
							if l1 == int32(0) {
								v96 = int32(-173)
								if v92 == int32(0) {
									v130 = v96
									v132 = v130
								} else {
									if l4 != 0 {
										v100 = l3
									} else {
										v100 = int32(1)
									}
									if v100 == int32(0) {
										v130 = v96
										v132 = v130
									} else {
										v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))))
										v104 = int32(1)
										if base.Ui32(v104) < base.Ui32((v103-v104)&int32(255)) {
											v132 = int32(-192)
										} else {
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
											if base.Ui32(v111^int32(-1)) < base.Ui32(l4) {
												v132 = int32(-274)
											} else {
												v116 = int32(0)
												if l3 == v116 {
													v130 = v116
												} else {
													if l4 == int32(0) {
														v130 = v116
													} else {
														v123 = F_wc_Poly1305Update(m, l0+int32(100), l3, l4)
														mBase = m.M
														if v123 != 0 {
															v130 = v123
														} else {
															v124 = int32(2)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))) = uint8(v124)
															v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4))) = v126 + l4
															v130 = int32(0)
														}
													}
												}
												v132 = v130
											}
										}
									}
								}
								if v132 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
									return int32(1)
								} else {
									return int32(0)
								}
							} else {
								v138 = int32(-173)
								if v92 == int32(0) {
									v188 = v138
									v190 = v188
								} else {
									if l3 == int32(0) {
										v188 = v138
										v190 = v188
									} else {
										if l1 == int32(0) {
											v188 = v138
											v190 = v188
										} else {
											v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))))
											if base.Ui32(int32(2)) < base.Ui32((v145-int32(1))&int32(255)) {
												v190 = int32(-192)
											} else {
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
												if base.Ui32(v153^int32(-1)) < base.Ui32(l4) {
													v190 = int32(-274)
												} else {
													if v145&int32(255) != int32(2) {
														v162 = int32(3)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))) = uint8(v162)
														v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 157, 1))))
														if v171&int32(1) != 0 {
															v174 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
															mBase = m.M
															if v174 != 0 {
																v188 = v174
															} else {
																v177 = F_wc_Poly1305Update(m, l0+int32(100), l1, l4)
																mBase = m.M
																v183 = v177
																if v183 != 0 {
																	v188 = v183
																} else {
																	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																	v188 = int32(0)
																}
															}
														} else {
															v180 = F_wc_Poly1305Update(m, l0+int32(100), l3, l4)
															mBase = m.M
															if v180 != 0 {
																v188 = v180
															} else {
																v181 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																mBase = m.M
																v183 = v181
																if v183 != 0 {
																	v188 = v183
																} else {
																	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																	v188 = int32(0)
																}
															}
														}
													} else {
														v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
														v167 = F_wc_Poly1305_Pad(m, l0+int32(100), v166)
														mBase = m.M
														v168 = int32(3)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))) = uint8(v168)
														if v167 != 0 {
															v188 = v167
														} else {
															v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 157, 1))))
															if v171&int32(1) != 0 {
																v174 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																mBase = m.M
																if v174 != 0 {
																	v188 = v174
																} else {
																	v177 = F_wc_Poly1305Update(m, l0+int32(100), l1, l4)
																	mBase = m.M
																	v183 = v177
																	if v183 != 0 {
																		v188 = v183
																	} else {
																		v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																		v188 = int32(0)
																	}
																}
															} else {
																v180 = F_wc_Poly1305Update(m, l0+int32(100), l3, l4)
																mBase = m.M
																if v180 != 0 {
																	v188 = v180
																} else {
																	v181 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																	mBase = m.M
																	v183 = v181
																	if v183 != 0 {
																		v188 = v183
																	} else {
																		v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																		v188 = int32(0)
																	}
																}
															}
														}
													}
													v190 = v188
												}
											}
										}
									}
								}
								if v190 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
									return int32(1)
								} else {
									return int32(0)
								}
							}
						case 24:
							v197 = F_wc_Chacha_Process(m, l0+int32(32), l1, l3, l4)
							mBase = m.M
							if v197 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
								return int32(1)
							} else {
								return int32(0)
							}
						}
					}
				}
			} else {
				if l4 != 0 {
					if l3 == int32(0) {
						v452 = v6
						return v452
					} else {
						if l4 < int32(0) {
							v452 = v6
							return v452
						} else {
							v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
							switch v23 - int32(15) {
							case 0:
								if l1 == int32(0) {
									return int32(0)
								} else {
									if l4 == int32(0) {
									} else {
										base.MemoryCopy(m, l1, l3, l4)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
									return int32(1)
								}
							default:
								v202 = int32(0)
								v203 = base.B2i32(l1 != v202)
								if l1 == v202 {
									v452 = v203
									return v452
								} else {
									if l4 == int32(0) {
										v452 = v203
										return v452
									} else {
										v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
										if v208 <= int32(0) {
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											v226 = l3
											v227 = l4
											v228 = v208
											v229 = v211
										} else {
											v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
											if v212 < l4+v208 {
												v216 = v212 - v208
											} else {
												v216 = l4
											}
											if v216 != 0 {
												base.MemoryCopy(m, l0+v208+int32(436), l3, v216)
											} else {
											}
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
											v222 = v221 + v216
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v222
											v226 = l3 + v216
											v227 = l4 - v216
											v228 = v222
											v229 = v212
										}
										if v228 != v229 {
											v319 = l1
											v320 = v229
											v321 = int32(1)
											v322 = base.I32_div_s(v227, v320)
											if int32(0) < v322 {
												v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v325 != 0 {
													v340 = v319
													v341 = v320
												} else {
													v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
													if v326 != int32(1) {
														v340 = v319
														v341 = v320
													} else {
														if v320 != 0 {
															base.MemoryCopy(m, v319, l0+int32(456), v320)
														} else {
														}
														v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v332 + v333
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
														v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v340 = v319 + v338
														v341 = v338
													}
												}
												v342 = v341 * v322
												v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
												switch v344 - int32(1) {
												case 0, 1, 2:
													v348 = l0 + int32(32)
													v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v349 != 0 {
														v350 = F_wc_AesCbcEncrypt(m, v348, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v350 == int32(0))
													} else {
														v353 = F_wc_AesCbcDecrypt(m, v348, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v353 == int32(0))
													}
												case 3, 4, 5:
													v358 = F_wc_AesCtrEncrypt(m, l0+int32(32), v340, v226, v342)
													mBase = m.M
													v390 = base.B2i32(v358 == int32(0))
												case 6, 7, 8:
													v362 = l0 + int32(32)
													v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v363 != 0 {
														v364 = F_wc_AesEcbEncrypt(m, v362, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v364 == int32(0))
													} else {
														v367 = F_wc_AesEcbDecrypt(m, v362, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v367 == int32(0))
													}
												case 9:
													v371 = l0 + int32(32)
													v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v372 != 0 {
														v373 = F_wc_Des_CbcEncrypt(m, v371, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v373 == int32(0))
													} else {
														v376 = F_wc_Des_CbcDecrypt(m, v371, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v376 == int32(0))
													}
												default:
													v386 = int32(0)
													v390 = base.B2i32(v386 == int32(0))
												case 11:
													v380 = l0 + int32(32)
													v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v381 != 0 {
														v382 = F_wc_Des3_CbcEncrypt(m, v380, v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v382 == int32(0))
													} else {
														v385 = F_wc_Des3_CbcDecrypt(m, v380, v340, v226, v342)
														mBase = m.M
														v386 = v385
														v390 = base.B2i32(v386 == int32(0))
													}
												}
												if v390 == int32(0) {
													return int32(0)
												} else {
													v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v396 = v395 * v322
													v397 = v227 - v396
													v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v398 != 0 {
														v422 = v396
													} else {
														v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
														v400 = int32(1)
														v402 = int32(0)
														if base.B2i32(v399&v400 == v402)&base.B2i32(v395 != v400) == v402 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
															v422 = v396
														} else {
															if v397 != 0 {
																v422 = v396
															} else {
																v411 = int32(1)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v411
																v415 = v395 * (v322 - v411)
																if v395 == int32(0) {
																	v422 = v415
																} else {
																	base.MemoryCopy(m, l0+int32(456), v340+v415, v395)
																	v422 = v415
																}
															}
														}
													}
													v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v423 + v422
													v428 = v226 + v396
													v429 = v397
													if v429 <= int32(0) {
														v452 = v321
													} else {
														v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
														if v435 < v436+v429 {
															v440 = v435 - v436
														} else {
															v440 = v429
														}
														if v440 != 0 {
															base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
														} else {
														}
														v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
														v452 = v321
													}
													return v452
												}
											} else {
												v428 = v226
												v429 = v227
												if v429 <= int32(0) {
													v452 = v321
												} else {
													v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
													if v435 < v436+v429 {
														v440 = v435 - v436
													} else {
														v440 = v429
													}
													if v440 != 0 {
														base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
													} else {
													}
													v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
													v452 = v321
												}
												return v452
											}
										} else {
											v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
											if v232 != 0 {
												v251 = l1
												v252 = v229
												v253 = l1
											} else {
												v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
												if v233 == int32(1) {
													if v229 != 0 {
														base.MemoryCopy(m, l1, l0+int32(456), v229)
													} else {
													}
													v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v239 + v240
													v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v245 = l1 + v243
													v246 = v243
												} else {
													v245 = l1
													v246 = v229
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(1)
												v251 = v245
												v252 = v246
												v253 = l0 + int32(456)
											}
											v255 = l0 + int32(436)
											v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
											switch v257 - int32(1) {
											case 0, 1, 2:
												v261 = l0 + int32(32)
												v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v262 != 0 {
													v263 = F_wc_AesCbcEncrypt(m, v261, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v263 == int32(0))
												} else {
													v266 = F_wc_AesCbcDecrypt(m, v261, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v266 == int32(0))
												}
											case 3, 4, 5:
												v271 = F_wc_AesCtrEncrypt(m, l0+int32(32), v253, v255, v252)
												mBase = m.M
												v303 = base.B2i32(v271 == int32(0))
											case 6, 7, 8:
												v275 = l0 + int32(32)
												v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v276 != 0 {
													v277 = F_wc_AesEcbEncrypt(m, v275, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v277 == int32(0))
												} else {
													v280 = F_wc_AesEcbDecrypt(m, v275, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v280 == int32(0))
												}
											case 9:
												v284 = l0 + int32(32)
												v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v285 != 0 {
													v286 = F_wc_Des_CbcEncrypt(m, v284, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v286 == int32(0))
												} else {
													v289 = F_wc_Des_CbcDecrypt(m, v284, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v289 == int32(0))
												}
											default:
												v299 = int32(0)
												v303 = base.B2i32(v299 == int32(0))
											case 11:
												v293 = l0 + int32(32)
												v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v294 != 0 {
													v295 = F_wc_Des3_CbcEncrypt(m, v293, v253, v255, v252)
													mBase = m.M
													v303 = base.B2i32(v295 == int32(0))
												} else {
													v298 = F_wc_Des3_CbcDecrypt(m, v293, v253, v255, v252)
													mBase = m.M
													v299 = v298
													v303 = base.B2i32(v299 == int32(0))
												}
											}
											if v303 == int32(0) {
												return int32(0)
											} else {
												v308 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v308
												v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
												if v311 == v308 {
													v319 = v251
													v320 = v310
												} else {
													v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v314 + v310
													v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
													v319 = v251 + v317
													v320 = v317
												}
												v321 = int32(1)
												v322 = base.I32_div_s(v227, v320)
												if int32(0) < v322 {
													v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
													if v325 != 0 {
														v340 = v319
														v341 = v320
													} else {
														v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
														if v326 != int32(1) {
															v340 = v319
															v341 = v320
														} else {
															if v320 != 0 {
																base.MemoryCopy(m, v319, l0+int32(456), v320)
															} else {
															}
															v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v332 + v333
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
															v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v340 = v319 + v338
															v341 = v338
														}
													}
													v342 = v341 * v322
													v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
													switch v344 - int32(1) {
													case 0, 1, 2:
														v348 = l0 + int32(32)
														v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
														if v349 != 0 {
															v350 = F_wc_AesCbcEncrypt(m, v348, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v350 == int32(0))
														} else {
															v353 = F_wc_AesCbcDecrypt(m, v348, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v353 == int32(0))
														}
													case 3, 4, 5:
														v358 = F_wc_AesCtrEncrypt(m, l0+int32(32), v340, v226, v342)
														mBase = m.M
														v390 = base.B2i32(v358 == int32(0))
													case 6, 7, 8:
														v362 = l0 + int32(32)
														v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
														if v363 != 0 {
															v364 = F_wc_AesEcbEncrypt(m, v362, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v364 == int32(0))
														} else {
															v367 = F_wc_AesEcbDecrypt(m, v362, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v367 == int32(0))
														}
													case 9:
														v371 = l0 + int32(32)
														v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
														if v372 != 0 {
															v373 = F_wc_Des_CbcEncrypt(m, v371, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v373 == int32(0))
														} else {
															v376 = F_wc_Des_CbcDecrypt(m, v371, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v376 == int32(0))
														}
													default:
														v386 = int32(0)
														v390 = base.B2i32(v386 == int32(0))
													case 11:
														v380 = l0 + int32(32)
														v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
														if v381 != 0 {
															v382 = F_wc_Des3_CbcEncrypt(m, v380, v340, v226, v342)
															mBase = m.M
															v390 = base.B2i32(v382 == int32(0))
														} else {
															v385 = F_wc_Des3_CbcDecrypt(m, v380, v340, v226, v342)
															mBase = m.M
															v386 = v385
															v390 = base.B2i32(v386 == int32(0))
														}
													}
													if v390 == int32(0) {
														return int32(0)
													} else {
														v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v396 = v395 * v322
														v397 = v227 - v396
														v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
														if v398 != 0 {
															v422 = v396
														} else {
															v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
															v400 = int32(1)
															v402 = int32(0)
															if base.B2i32(v399&v400 == v402)&base.B2i32(v395 != v400) == v402 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(0)
																v422 = v396
															} else {
																if v397 != 0 {
																	v422 = v396
																} else {
																	v411 = int32(1)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v411
																	v415 = v395 * (v322 - v411)
																	if v395 == int32(0) {
																		v422 = v415
																	} else {
																		base.MemoryCopy(m, l0+int32(456), v340+v415, v395)
																		v422 = v415
																	}
																}
															}
														}
														v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v423 + v422
														v428 = v226 + v396
														v429 = v397
														if v429 <= int32(0) {
															v452 = v321
														} else {
															v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
															v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
															if v435 < v436+v429 {
																v440 = v435 - v436
															} else {
																v440 = v429
															}
															if v440 != 0 {
																base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
															} else {
															}
															v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
															v452 = v321
														}
														return v452
													}
												} else {
													v428 = v226
													v429 = v227
													if v429 <= int32(0) {
														v452 = v321
													} else {
														v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
														v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
														if v435 < v436+v429 {
															v440 = v435 - v436
														} else {
															v440 = v429
														}
														if v440 != 0 {
															base.MemoryCopy(m, l0+v436+int32(436), v428, v440)
														} else {
														}
														v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4))) = v445 + v440
														v452 = v321
													}
													return v452
												}
											}
										}
									}
								}
							case 6, 7, 8:
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
								if l1 != 0 {
									if l4 == int32(0) {
										return int32(1)
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
										if base.Ui32(v38^int32(2147483647)) < base.Ui32(l4) {
											return int32(-125)
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4)))
											v46 = F_wolfSSL_Realloc(m, v44, l4+v38)
											mBase = m.M
											v49 = m.ExcPending
											if v49 != 0 {
												return int32(0)
											} else {
												if v46 == int32(0) {
													v87 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
													return v87
												} else {
													if l4 != 0 {
														v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
														base.MemoryCopy(m, v46+v52, l3, l4)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4))) = v46
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4))) = v56 + l4
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
													return int32(1)
												}
											}
										}
									}
								} else {
									if l4 == int32(0) {
										return int32(1)
									} else {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
										if base.Ui32(v67^int32(2147483647)) < base.Ui32(l4) {
											v87 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
											return v87
										} else {
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
											v73 = F_wolfSSL_Realloc(m, v71, l4+v67)
											mBase = m.M
											v74 = m.ExcPending
											if v74 != 0 {
												return int32(0)
											} else {
												if v73 == int32(0) {
													v87 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v87
													return v87
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v73
													if l4 != 0 {
														v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
														base.MemoryCopy(m, v73+v78, l3, l4)
													} else {
													}
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v81 + l4
													return int32(1)
												}
											}
										}
									}
								}
							case 23:
								v92 = l0 + int32(32)
								if l1 == int32(0) {
									v96 = int32(-173)
									if v92 == int32(0) {
										v130 = v96
										v132 = v130
									} else {
										if l4 != 0 {
											v100 = l3
										} else {
											v100 = int32(1)
										}
										if v100 == int32(0) {
											v130 = v96
											v132 = v130
										} else {
											v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))))
											v104 = int32(1)
											if base.Ui32(v104) < base.Ui32((v103-v104)&int32(255)) {
												v132 = int32(-192)
											} else {
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
												if base.Ui32(v111^int32(-1)) < base.Ui32(l4) {
													v132 = int32(-274)
												} else {
													v116 = int32(0)
													if l3 == v116 {
														v130 = v116
													} else {
														if l4 == int32(0) {
															v130 = v116
														} else {
															v123 = F_wc_Poly1305Update(m, l0+int32(100), l3, l4)
															mBase = m.M
															if v123 != 0 {
																v130 = v123
															} else {
																v124 = int32(2)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))) = uint8(v124)
																v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4))) = v126 + l4
																v130 = int32(0)
															}
														}
													}
													v132 = v130
												}
											}
										}
									}
									if v132 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
										return int32(1)
									} else {
										return int32(0)
									}
								} else {
									v138 = int32(-173)
									if v92 == int32(0) {
										v188 = v138
										v190 = v188
									} else {
										if l3 == int32(0) {
											v188 = v138
											v190 = v188
										} else {
											if l1 == int32(0) {
												v188 = v138
												v190 = v188
											} else {
												v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))))
												if base.Ui32(int32(2)) < base.Ui32((v145-int32(1))&int32(255)) {
													v190 = int32(-192)
												} else {
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
													if base.Ui32(v153^int32(-1)) < base.Ui32(l4) {
														v190 = int32(-274)
													} else {
														if v145&int32(255) != int32(2) {
															v162 = int32(3)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))) = uint8(v162)
															v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 157, 1))))
															if v171&int32(1) != 0 {
																v174 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																mBase = m.M
																if v174 != 0 {
																	v188 = v174
																} else {
																	v177 = F_wc_Poly1305Update(m, l0+int32(100), l1, l4)
																	mBase = m.M
																	v183 = v177
																	if v183 != 0 {
																		v188 = v183
																	} else {
																		v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																		v188 = int32(0)
																	}
																}
															} else {
																v180 = F_wc_Poly1305Update(m, l0+int32(100), l3, l4)
																mBase = m.M
																if v180 != 0 {
																	v188 = v180
																} else {
																	v181 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																	mBase = m.M
																	v183 = v181
																	if v183 != 0 {
																		v188 = v183
																	} else {
																		v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																		v188 = int32(0)
																	}
																}
															}
														} else {
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
															v167 = F_wc_Poly1305_Pad(m, l0+int32(100), v166)
															mBase = m.M
															v168 = int32(3)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 1))) = uint8(v168)
															if v167 != 0 {
																v188 = v167
															} else {
																v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 157, 1))))
																if v171&int32(1) != 0 {
																	v174 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																	mBase = m.M
																	if v174 != 0 {
																		v188 = v174
																	} else {
																		v177 = F_wc_Poly1305Update(m, l0+int32(100), l1, l4)
																		mBase = m.M
																		v183 = v177
																		if v183 != 0 {
																			v188 = v183
																		} else {
																			v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																			v188 = int32(0)
																		}
																	}
																} else {
																	v180 = F_wc_Poly1305Update(m, l0+int32(100), l3, l4)
																	mBase = m.M
																	if v180 != 0 {
																		v188 = v180
																	} else {
																		v181 = F_wc_Chacha_Process(m, v92, l1, l3, l4)
																		mBase = m.M
																		v183 = v181
																		if v183 != 0 {
																			v188 = v183
																		} else {
																			v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 152, 4))) = v184 + l4
																			v188 = int32(0)
																		}
																	}
																}
															}
														}
														v190 = v188
													}
												}
											}
										}
									}
									if v190 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
										return int32(1)
									} else {
										return int32(0)
									}
								}
							case 24:
								v197 = F_wc_Chacha_Process(m, l0+int32(32), l1, l3, l4)
								mBase = m.M
								if v197 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l4
									return int32(1)
								} else {
									return int32(0)
								}
							}
						}
					}
				} else {
					return int32(1)
				}
			}
		}
	}
}
func F_wolfSSL_EVP_DigestUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186, v186__h uint64
	_, _ = v186, v186__h
	var v189 int32
	_ = v189
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v193 int32
	_ = v193
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	v4 = int32(0)
	if l0 == v4 {
		v24 = v4
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
		if v11 != 0 {
			v24 = int32(8796163)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			v15 = v13 - int32(3)
			if base.Ui32(int32(14)) < base.Ui32(v15) {
				v24 = int32(0)
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
				v24 = v22
			}
		}
	}
	v25 = int32(0)
	if v24 == v25 {
		v107 = v25
	} else {
		v32 = F_strcmp(m, v24, int32(8811604))
		mBase = m.M
		if v32 == int32(0) {
			v105 = int32(18524560)
			v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
			v107 = v106
		} else {
			v38 = F_strcmp(m, v24, int32(8817347))
			mBase = m.M
			if v38 == int32(0) {
				v105 = int32(18524572)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
				v107 = v106
			} else {
				v44 = F_strcmp(m, v24, int32(8799805))
				mBase = m.M
				if v44 == int32(0) {
					v105 = int32(18524584)
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
					v107 = v106
				} else {
					v50 = F_strcmp(m, v24, int32(8813221))
					mBase = m.M
					if v50 == int32(0) {
						v105 = int32(18524596)
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
						v107 = v106
					} else {
						v56 = F_strcmp(m, v24, int32(8810609))
						mBase = m.M
						if v56 == int32(0) {
							v105 = int32(18524608)
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
							v107 = v106
						} else {
							v62 = F_strcmp(m, v24, int32(8812810))
							mBase = m.M
							if v62 == int32(0) {
								v105 = int32(18524620)
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
								v107 = v106
							} else {
								v68 = F_strcmp(m, v24, int32(8816124))
								mBase = m.M
								if v68 == int32(0) {
									v105 = int32(18524632)
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
									v107 = v106
								} else {
									v74 = F_strcmp(m, v24, int32(8813249))
									mBase = m.M
									if v74 == int32(0) {
										v105 = int32(18524644)
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
										v107 = v106
									} else {
										v80 = F_strcmp(m, v24, int32(8810708))
										mBase = m.M
										if v80 == int32(0) {
											v105 = int32(18524656)
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
											v107 = v106
										} else {
											v86 = F_strcmp(m, v24, int32(8813240))
											mBase = m.M
											if v86 == int32(0) {
												v105 = int32(18524668)
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
												v107 = v106
											} else {
												v92 = F_strcmp(m, v24, int32(8810699))
												mBase = m.M
												if v92 == int32(0) {
													v105 = int32(18524680)
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
													v107 = v106
												} else {
													v98 = F_strcmp(m, v24, int32(8812829))
													mBase = m.M
													if v98 == int32(0) {
														v105 = int32(18524692)
														v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
														v107 = v106
													} else {
														v102 = F_strcmp(m, v24, int32(8816145))
														mBase = m.M
														if v102 != 0 {
															v107 = v25
														} else {
															v105 = int32(18524704)
															v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
															v107 = v106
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
	switch v107 - int32(3) {
	case 0:
		v115 = m.G0
		v117 = v115 - int32(16)
		m.G0 = v117
		v119 = int32(-173)
		if l0 == int32(0) {
			v227 = v119
		} else {
			if l2 != 0 {
				v123 = l1
			} else {
				v123 = int32(1)
			}
			if v123 == int32(0) {
				v227 = v119
			} else {
				v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if base.Ui32(int32(63)) < base.Ui32(v127) {
					v227 = int32(-132)
				} else {
					v130 = int32(0)
					if l1|l2 == v130 {
						v227 = v130
					} else {
						v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v135 = v134 + l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v135
						if base.Ui32(v135) < base.Ui32(v134) {
							v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v138 + int32(1)
						} else {
						}
						v143 = l0 + int32(12)
						if v127 == int32(0) {
							v171 = l1
							v172 = l2
						} else {
							v149 = int32(64) - v127
							if base.Ui32(v149) <= base.Ui32(l2) {
								v151 = int32(-1)
							} else {
								v151 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4))) = v151
							v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
							v159 = v153&v149 | l2&(v155^int32(-1))
							if v159 != 0 {
								base.MemoryCopy(m, v143+v127, l1, v159)
							} else {
							}
							v162 = v159 + v127
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
							v164 = l2 - v159
							v165 = l1 + v159
							if v162 != int32(64) {
								v171 = v165
								v172 = v164
							} else {
								F_Transform_1(m, l0, v143)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
								v171 = v165
								v172 = v164
							}
						}
						if base.Ui32(int32(64)) <= base.Ui32(v172) {
							v178 = v171
							v179 = v172
							for {
								v185 = int32(48)
								v189 = int32(32)
								v193 = int32(16)
								v197 = int32(0)
								base.Simd_p_fx23(m, v178, v143)
								F_Transform_1(m, l0, v143)
								mBase = m.M
								v202 = int32(-64)
								v203 = v178 - v202
								v205 = v179 + v202
								if base.Ui32(int32(63)) < base.Ui32(v205) {
									v178 = v203
									v179 = v205
									continue
								} else {
									break
								}
								break
							}
							v209 = v203
							v210 = v205
						} else {
							v209 = v171
							v210 = v172
						}
						if v210 == int32(0) {
							v227 = v130
						} else {
							if v210 != 0 {
								base.MemoryCopy(m, v143, v209, v210)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v210
							v227 = v130
						}
					}
				}
			}
		}
		m.G0 = v117 + int32(16)
		return base.B2i32(v227 == int32(0))
	case 1:
		v234 = F_wc_ShaUpdate(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v234 == int32(0))
	case 2:
		v238 = F_wc_Sha256Update(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v238 == int32(0))
	case 3:
		v242 = F_wc_Sha256Update(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v242 == int32(0))
	case 4:
		v246 = F_wc_Sha512Update(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v246 == int32(0))
	case 5:
		v250 = F_wc_Sha512Update(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v250 == int32(0))
	default:
		v263 = v4
		return v263
	case 13:
		v254 = F_wc_Sha512Update(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v254 == int32(0))
	case 14:
		v258 = F_wc_Sha512Update(m, l0, l1, l2)
		mBase = m.M
		return base.B2i32(v258 == int32(0))
	case 15, 16, 17:
		v263 = int32(-174)
		return v263
	}
}
func F_wolfSSL_EVP_ENCODE_CTX_free(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	if l0 != 0 {
		F_wolfSSL_Free(m, l0)
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_rsa_oaep_md(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
		v8 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v8
		return v8
	}
}
func F_wolfSSL_EVP_PKEY_CTX_set_rsa_pss_saltlen(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(2)
		return int32(1)
	}
}
func F_wolfSSL_EVP_PKEY_set1_RSA(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	v3 = int32(0)
	if l0 == v3 {
		v213 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v213
L2:
	;
	if l1 == int32(0) {
		v213 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = int32(0)
	v15 = base.AtomicRmwAdd32(m, l1+int32(44), v14, int32(1))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v16 == v14 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
	v32 = v30 & int32(247)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v32)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v34 == int32(0) {
		v46 = v32
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
	if v19&int32(8) == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	F_wolfSSL_RSA_free(m, v16)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	goto L4
L9:
	;
	v48 = v46 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v48)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v50 == int32(0) {
		v62 = v48
		goto L13
	} else {
		goto L14
	}
L10:
	;
	if v30&int32(1) == int32(0) {
		v46 = v32
		goto L9
	} else {
		goto L11
	}
L11:
	;
	F_wolfSSL_DH_free(m, v34)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
	v46 = v45
	goto L9
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16)
	v69 = v62&int32(245) | int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))) = uint8(v69)
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))) = uint16(v71)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v73&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	if v46&int32(2) == int32(0) {
		v62 = v48
		goto L13
	} else {
		goto L15
	}
L15:
	;
	F_wolfSSL_EC_KEY_free(m, v50)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 90, 1))))
	v62 = v61
	goto L13
L17:
	;
	if l1 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	goto L19
L19:
	;
	v187 = F_PopulateRSAEvpPkeyDer(m, l0)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L7
	} else {
		goto L74
	}
L20:
	;
	if v184 != int32(1) {
		v213 = v3
		goto L1
	} else {
		goto L73
	}
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v83 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v80 != 0 {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v184 = int32(-1)
	goto L20
L25:
	;
	goto L24
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16488, 4))) = int32(0)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v111 != 0 {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16488, 4))) = int32(0)
	v184 = int32(-1)
	goto L20
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v93 == int32(0) {
		goto L26
	} else {
		goto L32
	}
L29:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	if v86 == int32(0) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v89 = F_sp_copy(m, v86, v80)
	mBase = m.M
	if v89 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v96 == int32(0) {
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v101 = F_sp_copy(m, v96, v80+int32(2060))
	mBase = m.M
	if v101 == int32(0) {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	goto L27
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
	if v112 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v122 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16488, 4))) = int32(1)
	goto L37
L39:
	;
	v115 = F_sp_copy(m, v112, v80+int32(4120))
	mBase = m.M
	if v115 == int32(0) {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v184 = int32(-1)
	goto L20
L42:
	;
	goto L41
L43:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v133 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L44:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	if v125 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v128 = F_sp_copy(m, v125, v80+int32(6180))
	mBase = m.M
	if v128 == int32(0) {
		goto L43
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v184 = int32(-1)
	goto L20
L48:
	;
	goto L47
L49:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v144 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	if v136 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v139 = F_sp_copy(m, v136, v80+int32(8240))
	mBase = m.M
	if v139 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v184 = int32(-1)
	goto L20
L54:
	;
	goto L53
L55:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v155 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	if v147 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v150 = F_sp_copy(m, v147, v80+int32(10300))
	mBase = m.M
	if v150 == int32(0) {
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v184 = int32(-1)
	goto L20
L60:
	;
	goto L59
L61:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v166 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	if v158 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v161 = F_sp_copy(m, v158, v80+int32(12360))
	mBase = m.M
	if v161 == int32(0) {
		goto L61
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v184 = int32(-1)
	goto L20
L66:
	;
	goto L65
L67:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	v178 = int32(1)
	v179 = v177 | v178
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))) = uint8(v179)
	v184 = v178
	goto L20
L68:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v169 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v172 = F_sp_copy(m, v169, v80+int32(14420))
	mBase = m.M
	if v172 == int32(0) {
		goto L67
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v184 = int32(-1)
	goto L20
L72:
	;
	goto L71
L73:
	;
	goto L19
L74:
	;
	if v187 == int32(0) {
		v213 = v3
		goto L1
	} else {
		goto L75
	}
L75:
	;
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 1))))
	if v191&int32(4) == int32(0) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 36, 4)))
	v199 = l0 + int32(36)
	v201 = int32(-173)
	if v197 == int32(0) {
		v208 = v201
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v213 = int32(1)
	goto L1
L79:
	;
	if v208 != 0 {
		v213 = v3
		goto L1
	} else {
		goto L83
	}
L80:
	;
	goto L79
L81:
	;
	if v199 == int32(0) {
		v208 = v201
		goto L80
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16500, 4))) = v199
	v208 = int32(0)
	goto L80
L83:
	;
	goto L78
}
func F_wolfSSL_EVP_PKEY_verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = l1
	if l0 == v6 {
		v372 = v6
		m.G0 = v11 + int32(16)
		return v372
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v16 != int32(32) {
			v372 = v6
			m.G0 = v11 + int32(16)
			return v372
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v19 == int32(0) {
				v372 = v6
				m.G0 = v11 + int32(16)
				return v372
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				switch v23 - int32(16) {
				case 0:
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v27 = int32(0)
					if v26 == v27 {
						v109 = v27
					} else {
						v34 = F_strcmp(m, v26, int32(8811604))
						mBase = m.M
						if v34 == int32(0) {
							v107 = int32(18524560)
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
							v109 = v108
						} else {
							v40 = F_strcmp(m, v26, int32(8817347))
							mBase = m.M
							if v40 == int32(0) {
								v107 = int32(18524572)
								v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
								v109 = v108
							} else {
								v46 = F_strcmp(m, v26, int32(8799805))
								mBase = m.M
								if v46 == int32(0) {
									v107 = int32(18524584)
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
									v109 = v108
								} else {
									v52 = F_strcmp(m, v26, int32(8813221))
									mBase = m.M
									if v52 == int32(0) {
										v107 = int32(18524596)
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
										v109 = v108
									} else {
										v58 = F_strcmp(m, v26, int32(8810609))
										mBase = m.M
										if v58 == int32(0) {
											v107 = int32(18524608)
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
											v109 = v108
										} else {
											v64 = F_strcmp(m, v26, int32(8812810))
											mBase = m.M
											if v64 == int32(0) {
												v107 = int32(18524620)
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
												v109 = v108
											} else {
												v70 = F_strcmp(m, v26, int32(8816124))
												mBase = m.M
												if v70 == int32(0) {
													v107 = int32(18524632)
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
													v109 = v108
												} else {
													v76 = F_strcmp(m, v26, int32(8813249))
													mBase = m.M
													if v76 == int32(0) {
														v107 = int32(18524644)
														v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
														v109 = v108
													} else {
														v82 = F_strcmp(m, v26, int32(8810708))
														mBase = m.M
														if v82 == int32(0) {
															v107 = int32(18524656)
															v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
															v109 = v108
														} else {
															v88 = F_strcmp(m, v26, int32(8813240))
															mBase = m.M
															if v88 == int32(0) {
																v107 = int32(18524668)
																v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																v109 = v108
															} else {
																v94 = F_strcmp(m, v26, int32(8810699))
																mBase = m.M
																if v94 == int32(0) {
																	v107 = int32(18524680)
																	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																	v109 = v108
																} else {
																	v100 = F_strcmp(m, v26, int32(8812829))
																	mBase = m.M
																	if v100 == int32(0) {
																		v107 = int32(18524692)
																		v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																		v109 = v108
																	} else {
																		v104 = F_strcmp(m, v26, int32(8816145))
																		mBase = m.M
																		if v104 != 0 {
																			v109 = v27
																		} else {
																			v107 = int32(18524704)
																			v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
																			v109 = v108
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
					v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
					v113 = int32(0)
					if v112 == v113 {
						v195 = v113
					} else {
						v120 = F_strcmp(m, v112, int32(8811604))
						mBase = m.M
						if v120 == int32(0) {
							v193 = int32(18524560)
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
							v195 = v194
						} else {
							v126 = F_strcmp(m, v112, int32(8817347))
							mBase = m.M
							if v126 == int32(0) {
								v193 = int32(18524572)
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
								v195 = v194
							} else {
								v132 = F_strcmp(m, v112, int32(8799805))
								mBase = m.M
								if v132 == int32(0) {
									v193 = int32(18524584)
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
									v195 = v194
								} else {
									v138 = F_strcmp(m, v112, int32(8813221))
									mBase = m.M
									if v138 == int32(0) {
										v193 = int32(18524596)
										v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
										v195 = v194
									} else {
										v144 = F_strcmp(m, v112, int32(8810609))
										mBase = m.M
										if v144 == int32(0) {
											v193 = int32(18524608)
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
											v195 = v194
										} else {
											v150 = F_strcmp(m, v112, int32(8812810))
											mBase = m.M
											if v150 == int32(0) {
												v193 = int32(18524620)
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
												v195 = v194
											} else {
												v156 = F_strcmp(m, v112, int32(8816124))
												mBase = m.M
												if v156 == int32(0) {
													v193 = int32(18524632)
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
													v195 = v194
												} else {
													v162 = F_strcmp(m, v112, int32(8813249))
													mBase = m.M
													if v162 == int32(0) {
														v193 = int32(18524644)
														v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
														v195 = v194
													} else {
														v168 = F_strcmp(m, v112, int32(8810708))
														mBase = m.M
														if v168 == int32(0) {
															v193 = int32(18524656)
															v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
															v195 = v194
														} else {
															v174 = F_strcmp(m, v112, int32(8813240))
															mBase = m.M
															if v174 == int32(0) {
																v193 = int32(18524668)
																v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
																v195 = v194
															} else {
																v180 = F_strcmp(m, v112, int32(8810699))
																mBase = m.M
																if v180 == int32(0) {
																	v193 = int32(18524680)
																	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
																	v195 = v194
																} else {
																	v186 = F_strcmp(m, v112, int32(8812829))
																	mBase = m.M
																	if v186 == int32(0) {
																		v193 = int32(18524692)
																		v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
																		v195 = v194
																	} else {
																		v190 = F_strcmp(m, v112, int32(8816145))
																		mBase = m.M
																		if v190 != 0 {
																			v195 = v113
																		} else {
																			v193 = int32(18524704)
																			v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
																			v195 = v194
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
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v197 = F_wolfSSL_RSA_verify_mgf(m, v109, l3, l4, l1, l2, v110, v111, v195, v196)
					mBase = m.M
					v200 = m.ExcPending
					if v200 != 0 {
						return int32(0)
					} else {
						v372 = v197
						m.G0 = v11 + int32(16)
						return v372
					}
				default:
					v372 = int32(-2)
					m.G0 = v11 + int32(16)
					return v372
				case 2:
					v201 = int32(0)
					v205 = F_wolfSSL_d2i_ECDSA_SIG(m, v201, v11+int32(8), l2)
					mBase = m.M
					v206 = m.ExcPending
					if v206 != 0 {
						return int32(0)
					} else {
						if v205 == int32(0) {
							v372 = v201
							m.G0 = v11 + int32(16)
							return v372
						} else {
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 28, 4)))
							v211 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v211
							v213 = int32(-1)
							if l3 == v211 {
								v358 = v213
								v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
								if v359 != 0 {
									v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
									F_wolfSSL_Free(m, v359)
									mBase = m.M
									v362 = m.ExcPending
									if v362 != 0 {
										return int32(0)
									} else {
										v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
										if v363 != 0 {
											v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
											F_wolfSSL_Free(m, v363)
											mBase = m.M
											v366 = m.ExcPending
											if v366 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v205)
												mBase = m.M
												v368 = m.ExcPending
												if v368 != 0 {
													return int32(0)
												} else {
													v372 = v358
													m.G0 = v11 + int32(16)
													return v372
												}
											}
										} else {
											F_wolfSSL_Free(m, v205)
											mBase = m.M
											v368 = m.ExcPending
											if v368 != 0 {
												return int32(0)
											} else {
												v372 = v358
												m.G0 = v11 + int32(16)
												return v372
											}
										}
									}
								} else {
									v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
									if v363 != 0 {
										v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
										F_wolfSSL_Free(m, v363)
										mBase = m.M
										v366 = m.ExcPending
										if v366 != 0 {
											return int32(0)
										} else {
											F_wolfSSL_Free(m, v205)
											mBase = m.M
											v368 = m.ExcPending
											if v368 != 0 {
												return int32(0)
											} else {
												v372 = v358
												m.G0 = v11 + int32(16)
												return v372
											}
										}
									} else {
										F_wolfSSL_Free(m, v205)
										mBase = m.M
										v368 = m.ExcPending
										if v368 != 0 {
											return int32(0)
										} else {
											v372 = v358
											m.G0 = v11 + int32(16)
											return v372
										}
									}
								}
							} else {
								if v210 == int32(0) {
									v358 = v213
									v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
									if v359 != 0 {
										v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
										F_wolfSSL_Free(m, v359)
										mBase = m.M
										v362 = m.ExcPending
										if v362 != 0 {
											return int32(0)
										} else {
											v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
											if v363 != 0 {
												v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
												F_wolfSSL_Free(m, v363)
												mBase = m.M
												v366 = m.ExcPending
												if v366 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v205)
													mBase = m.M
													v368 = m.ExcPending
													if v368 != 0 {
														return int32(0)
													} else {
														v372 = v358
														m.G0 = v11 + int32(16)
														return v372
													}
												}
											} else {
												F_wolfSSL_Free(m, v205)
												mBase = m.M
												v368 = m.ExcPending
												if v368 != 0 {
													return int32(0)
												} else {
													v372 = v358
													m.G0 = v11 + int32(16)
													return v372
												}
											}
										}
									} else {
										v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
										if v363 != 0 {
											v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
											F_wolfSSL_Free(m, v363)
											mBase = m.M
											v366 = m.ExcPending
											if v366 != 0 {
												return int32(0)
											} else {
												F_wolfSSL_Free(m, v205)
												mBase = m.M
												v368 = m.ExcPending
												if v368 != 0 {
													return int32(0)
												} else {
													v372 = v358
													m.G0 = v11 + int32(16)
													return v372
												}
											}
										} else {
											F_wolfSSL_Free(m, v205)
											mBase = m.M
											v368 = m.ExcPending
											if v368 != 0 {
												return int32(0)
											} else {
												v372 = v358
												m.G0 = v11 + int32(16)
												return v372
											}
										}
									}
								} else {
									if base.Ui32(l4-int32(65)) < base.Ui32(int32(-49)) {
										v358 = v213
										v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
										if v359 != 0 {
											v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
											F_wolfSSL_Free(m, v359)
											mBase = m.M
											v362 = m.ExcPending
											if v362 != 0 {
												return int32(0)
											} else {
												v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
												if v363 != 0 {
													v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
													F_wolfSSL_Free(m, v363)
													mBase = m.M
													v366 = m.ExcPending
													if v366 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v205)
														mBase = m.M
														v368 = m.ExcPending
														if v368 != 0 {
															return int32(0)
														} else {
															v372 = v358
															m.G0 = v11 + int32(16)
															return v372
														}
													}
												} else {
													F_wolfSSL_Free(m, v205)
													mBase = m.M
													v368 = m.ExcPending
													if v368 != 0 {
														return int32(0)
													} else {
														v372 = v358
														m.G0 = v11 + int32(16)
														return v372
													}
												}
											}
										} else {
											v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
											if v363 != 0 {
												v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
												F_wolfSSL_Free(m, v363)
												mBase = m.M
												v366 = m.ExcPending
												if v366 != 0 {
													return int32(0)
												} else {
													F_wolfSSL_Free(m, v205)
													mBase = m.M
													v368 = m.ExcPending
													if v368 != 0 {
														return int32(0)
													} else {
														v372 = v358
														m.G0 = v11 + int32(16)
														return v372
													}
												}
											} else {
												F_wolfSSL_Free(m, v205)
												mBase = m.M
												v368 = m.ExcPending
												if v368 != 0 {
													return int32(0)
												} else {
													v372 = v358
													m.G0 = v11 + int32(16)
													return v372
												}
											}
										}
									} else {
										v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
										if v222 == int32(0) {
											v358 = v213
											v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
											if v359 != 0 {
												v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
												F_wolfSSL_Free(m, v359)
												mBase = m.M
												v362 = m.ExcPending
												if v362 != 0 {
													return int32(0)
												} else {
													v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
													if v363 != 0 {
														v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
														F_wolfSSL_Free(m, v363)
														mBase = m.M
														v366 = m.ExcPending
														if v366 != 0 {
															return int32(0)
														} else {
															F_wolfSSL_Free(m, v205)
															mBase = m.M
															v368 = m.ExcPending
															if v368 != 0 {
																return int32(0)
															} else {
																v372 = v358
																m.G0 = v11 + int32(16)
																return v372
															}
														}
													} else {
														F_wolfSSL_Free(m, v205)
														mBase = m.M
														v368 = m.ExcPending
														if v368 != 0 {
															return int32(0)
														} else {
															v372 = v358
															m.G0 = v11 + int32(16)
															return v372
														}
													}
												}
											} else {
												v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
												if v363 != 0 {
													v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
													F_wolfSSL_Free(m, v363)
													mBase = m.M
													v366 = m.ExcPending
													if v366 != 0 {
														return int32(0)
													} else {
														F_wolfSSL_Free(m, v205)
														mBase = m.M
														v368 = m.ExcPending
														if v368 != 0 {
															return int32(0)
														} else {
															v372 = v358
															m.G0 = v11 + int32(16)
															return v372
														}
													}
												} else {
													F_wolfSSL_Free(m, v205)
													mBase = m.M
													v368 = m.ExcPending
													if v368 != 0 {
														return int32(0)
													} else {
														v372 = v358
														m.G0 = v11 + int32(16)
														return v372
													}
												}
											}
										} else {
											v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 24, 1))))
											if v225&int32(1) == int32(0) {
												v230 = int32(0)
												v236 = int32(-1)
												if v210 == v230 {
													v340 = v236
												} else {
													v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
													if v239 == int32(0) {
														v340 = v236
													} else {
														v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
														if v242 == int32(0) {
															v340 = v236
														} else {
															v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
															if v245 < int32(0) {
																v329 = v236
																v330 = v230
															} else {
																v248 = F_wc_ecc_is_valid_idx(m, v245)
																mBase = m.M
																if v248 == int32(0) {
																	v329 = v236
																	v330 = v230
																} else {
																	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4))) = v252
																	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 16, 4))) = v254*int32(52) + int32(18535264)
																	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																	if v260 != 0 {
																		v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 12, 4)))
																		if v261 == int32(0) {
																			v329 = v236
																			v330 = v230
																		} else {
																			v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																			if v264 != 0 {
																				v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4)))
																				if v265 == int32(0) {
																					v290 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																					v329 = v236
																					v330 = v230
																				} else {
																					v268 = F_sp_copy(m, v265, v261)
																					mBase = m.M
																					if v268 != 0 {
																						v290 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																						v329 = v236
																						v330 = v230
																					} else {
																						v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
																						if v270 != 0 {
																							v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4)))
																							if v271 == int32(0) {
																								v290 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																								v329 = v236
																								v330 = v230
																							} else {
																								v276 = F_sp_copy(m, v271, v261+int32(2060))
																								mBase = m.M
																								if v276 != 0 {
																									v290 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																									v329 = v236
																									v330 = v230
																								} else {
																									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4)))
																									if v278 == int32(0) {
																										v293 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																										v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																										mBase = m.M
																										if v299 != 0 {
																											v329 = v236
																											v330 = v230
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																											v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																											if v304 == int32(0) {
																												v324 = int32(1)
																												v329 = v324
																												v330 = v324
																											} else {
																												v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																												if v307 == int32(0) {
																													v329 = v236
																													v330 = v230
																												} else {
																													v311 = v239 + int32(6208)
																													v312 = F_sp_copy(m, v307, v311)
																													mBase = m.M
																													if v312 != 0 {
																														v329 = v236
																														v330 = v230
																													} else {
																														v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																														if v313 == int32(0) {
																															v324 = int32(1)
																															v329 = v324
																															v330 = v324
																														} else {
																															if v260 != 0 {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																																v324 = int32(1)
																																v329 = v324
																																v330 = v324
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																																v320 = int32(1)
																																v329 = v320
																																v330 = v320
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
																										if v281 == int32(0) {
																											v290 = int32(0)
																											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																											v329 = v236
																											v330 = v230
																										} else {
																											v286 = F_sp_copy(m, v281, v261+int32(4120))
																											mBase = m.M
																											if v286 == int32(0) {
																												v293 = int32(1)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																												v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																												v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																												v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																												mBase = m.M
																												if v299 != 0 {
																													v329 = v236
																													v330 = v230
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																													v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																													if v304 == int32(0) {
																														v324 = int32(1)
																														v329 = v324
																														v330 = v324
																													} else {
																														v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																														if v307 == int32(0) {
																															v329 = v236
																															v330 = v230
																														} else {
																															v311 = v239 + int32(6208)
																															v312 = F_sp_copy(m, v307, v311)
																															mBase = m.M
																															if v312 != 0 {
																																v329 = v236
																																v330 = v230
																															} else {
																																v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																																if v313 == int32(0) {
																																	v324 = int32(1)
																																	v329 = v324
																																	v330 = v324
																																} else {
																																	if v260 != 0 {
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																																		v324 = int32(1)
																																		v329 = v324
																																		v330 = v324
																																	} else {
																																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																																		v320 = int32(1)
																																		v329 = v320
																																		v330 = v320
																																	}
																																}
																															}
																														}
																													}
																												}
																											} else {
																												v290 = int32(0)
																												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																												v329 = v236
																												v330 = v230
																											}
																										}
																									}
																								}
																							}
																						} else {
																							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4)))
																							if v278 == int32(0) {
																								v293 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																								v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																								mBase = m.M
																								if v299 != 0 {
																									v329 = v236
																									v330 = v230
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																									if v304 == int32(0) {
																										v324 = int32(1)
																										v329 = v324
																										v330 = v324
																									} else {
																										v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																										if v307 == int32(0) {
																											v329 = v236
																											v330 = v230
																										} else {
																											v311 = v239 + int32(6208)
																											v312 = F_sp_copy(m, v307, v311)
																											mBase = m.M
																											if v312 != 0 {
																												v329 = v236
																												v330 = v230
																											} else {
																												v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																												if v313 == int32(0) {
																													v324 = int32(1)
																													v329 = v324
																													v330 = v324
																												} else {
																													if v260 != 0 {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																														v324 = int32(1)
																														v329 = v324
																														v330 = v324
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																														v320 = int32(1)
																														v329 = v320
																														v330 = v320
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
																								if v281 == int32(0) {
																									v290 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																									v329 = v236
																									v330 = v230
																								} else {
																									v286 = F_sp_copy(m, v281, v261+int32(4120))
																									mBase = m.M
																									if v286 == int32(0) {
																										v293 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																										v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																										mBase = m.M
																										if v299 != 0 {
																											v329 = v236
																											v330 = v230
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																											v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																											if v304 == int32(0) {
																												v324 = int32(1)
																												v329 = v324
																												v330 = v324
																											} else {
																												v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																												if v307 == int32(0) {
																													v329 = v236
																													v330 = v230
																												} else {
																													v311 = v239 + int32(6208)
																													v312 = F_sp_copy(m, v307, v311)
																													mBase = m.M
																													if v312 != 0 {
																														v329 = v236
																														v330 = v230
																													} else {
																														v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																														if v313 == int32(0) {
																															v324 = int32(1)
																															v329 = v324
																															v330 = v324
																														} else {
																															if v260 != 0 {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																																v324 = int32(1)
																																v329 = v324
																																v330 = v324
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																																v320 = int32(1)
																																v329 = v320
																																v330 = v320
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v290 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																										v329 = v236
																										v330 = v230
																									}
																								}
																							}
																						}
																					}
																				}
																			} else {
																				v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
																				if v270 != 0 {
																					v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4)))
																					if v271 == int32(0) {
																						v290 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																						v329 = v236
																						v330 = v230
																					} else {
																						v276 = F_sp_copy(m, v271, v261+int32(2060))
																						mBase = m.M
																						if v276 != 0 {
																							v290 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																							v329 = v236
																							v330 = v230
																						} else {
																							v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4)))
																							if v278 == int32(0) {
																								v293 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																								v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																								mBase = m.M
																								if v299 != 0 {
																									v329 = v236
																									v330 = v230
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																									if v304 == int32(0) {
																										v324 = int32(1)
																										v329 = v324
																										v330 = v324
																									} else {
																										v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																										if v307 == int32(0) {
																											v329 = v236
																											v330 = v230
																										} else {
																											v311 = v239 + int32(6208)
																											v312 = F_sp_copy(m, v307, v311)
																											mBase = m.M
																											if v312 != 0 {
																												v329 = v236
																												v330 = v230
																											} else {
																												v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																												if v313 == int32(0) {
																													v324 = int32(1)
																													v329 = v324
																													v330 = v324
																												} else {
																													if v260 != 0 {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																														v324 = int32(1)
																														v329 = v324
																														v330 = v324
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																														v320 = int32(1)
																														v329 = v320
																														v330 = v320
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
																								if v281 == int32(0) {
																									v290 = int32(0)
																									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																									v329 = v236
																									v330 = v230
																								} else {
																									v286 = F_sp_copy(m, v281, v261+int32(4120))
																									mBase = m.M
																									if v286 == int32(0) {
																										v293 = int32(1)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																										v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																										v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																										v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																										mBase = m.M
																										if v299 != 0 {
																											v329 = v236
																											v330 = v230
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																											v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																											if v304 == int32(0) {
																												v324 = int32(1)
																												v329 = v324
																												v330 = v324
																											} else {
																												v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																												if v307 == int32(0) {
																													v329 = v236
																													v330 = v230
																												} else {
																													v311 = v239 + int32(6208)
																													v312 = F_sp_copy(m, v307, v311)
																													mBase = m.M
																													if v312 != 0 {
																														v329 = v236
																														v330 = v230
																													} else {
																														v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																														if v313 == int32(0) {
																															v324 = int32(1)
																															v329 = v324
																															v330 = v324
																														} else {
																															if v260 != 0 {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																																v324 = int32(1)
																																v329 = v324
																																v330 = v324
																															} else {
																																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																																v320 = int32(1)
																																v329 = v320
																																v330 = v320
																															}
																														}
																													}
																												}
																											}
																										}
																									} else {
																										v290 = int32(0)
																										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																										v329 = v236
																										v330 = v230
																									}
																								}
																							}
																						}
																					}
																				} else {
																					v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4)))
																					if v278 == int32(0) {
																						v293 = int32(1)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																						v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																						v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																						v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																						mBase = m.M
																						if v299 != 0 {
																							v329 = v236
																							v330 = v230
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																							v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																							if v304 == int32(0) {
																								v324 = int32(1)
																								v329 = v324
																								v330 = v324
																							} else {
																								v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																								if v307 == int32(0) {
																									v329 = v236
																									v330 = v230
																								} else {
																									v311 = v239 + int32(6208)
																									v312 = F_sp_copy(m, v307, v311)
																									mBase = m.M
																									if v312 != 0 {
																										v329 = v236
																										v330 = v230
																									} else {
																										v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																										if v313 == int32(0) {
																											v324 = int32(1)
																											v329 = v324
																											v330 = v324
																										} else {
																											if v260 != 0 {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																												v324 = int32(1)
																												v329 = v324
																												v330 = v324
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																												v320 = int32(1)
																												v329 = v320
																												v330 = v320
																											}
																										}
																									}
																								}
																							}
																						}
																					} else {
																						v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
																						if v281 == int32(0) {
																							v290 = int32(0)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																							v329 = v236
																							v330 = v230
																						} else {
																							v286 = F_sp_copy(m, v281, v261+int32(4120))
																							mBase = m.M
																							if v286 == int32(0) {
																								v293 = int32(1)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v293)
																								v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
																								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 12, 4)))
																								v299 = F_wc_ecc_copy_point(m, v296, v239+int32(24))
																								mBase = m.M
																								if v299 != 0 {
																									v329 = v236
																									v330 = v230
																								} else {
																									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(1)
																									v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																									if v304 == int32(0) {
																										v324 = int32(1)
																										v329 = v324
																										v330 = v324
																									} else {
																										v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																										if v307 == int32(0) {
																											v329 = v236
																											v330 = v230
																										} else {
																											v311 = v239 + int32(6208)
																											v312 = F_sp_copy(m, v307, v311)
																											mBase = m.M
																											if v312 != 0 {
																												v329 = v236
																												v330 = v230
																											} else {
																												v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																												if v313 == int32(0) {
																													v324 = int32(1)
																													v329 = v324
																													v330 = v324
																												} else {
																													if v260 != 0 {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																														v324 = int32(1)
																														v329 = v324
																														v330 = v324
																													} else {
																														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																														v320 = int32(1)
																														v329 = v320
																														v330 = v320
																													}
																												}
																											}
																										}
																									}
																								}
																							} else {
																								v290 = int32(0)
																								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 1))) = uint8(v290)
																								v329 = v236
																								v330 = v230
																							}
																						}
																					}
																				}
																			}
																		}
																	} else {
																		v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 8, 4)))
																		if v304 == int32(0) {
																			v324 = int32(1)
																			v329 = v324
																			v330 = v324
																		} else {
																			v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4)))
																			if v307 == int32(0) {
																				v329 = v236
																				v330 = v230
																			} else {
																				v311 = v239 + int32(6208)
																				v312 = F_sp_copy(m, v307, v311)
																				mBase = m.M
																				if v312 != 0 {
																					v329 = v236
																					v330 = v230
																				} else {
																					v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 2))))
																					if v313 == int32(0) {
																						v324 = int32(1)
																						v329 = v324
																						v330 = v324
																					} else {
																						if v260 != 0 {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(2)
																							v324 = int32(1)
																							v329 = v324
																							v330 = v324
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = int32(3)
																							v320 = int32(1)
																							v329 = v320
																							v330 = v320
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
															v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 24, 1))))
															v334 = v331&int32(254) | v330
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 24, 1))) = uint8(v334)
															v340 = v329
														}
													}
												}
												if v340 != int32(1) {
													v358 = v213
													v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
													if v359 != 0 {
														v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
														F_wolfSSL_Free(m, v359)
														mBase = m.M
														v362 = m.ExcPending
														if v362 != 0 {
															return int32(0)
														} else {
															v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
															if v363 != 0 {
																v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
																F_wolfSSL_Free(m, v363)
																mBase = m.M
																v366 = m.ExcPending
																if v366 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v205)
																	mBase = m.M
																	v368 = m.ExcPending
																	if v368 != 0 {
																		return int32(0)
																	} else {
																		v372 = v358
																		m.G0 = v11 + int32(16)
																		return v372
																	}
																}
															} else {
																F_wolfSSL_Free(m, v205)
																mBase = m.M
																v368 = m.ExcPending
																if v368 != 0 {
																	return int32(0)
																} else {
																	v372 = v358
																	m.G0 = v11 + int32(16)
																	return v372
																}
															}
														}
													} else {
														v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
														if v363 != 0 {
															v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
															F_wolfSSL_Free(m, v363)
															mBase = m.M
															v366 = m.ExcPending
															if v366 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v205)
																mBase = m.M
																v368 = m.ExcPending
																if v368 != 0 {
																	return int32(0)
																} else {
																	v372 = v358
																	m.G0 = v11 + int32(16)
																	return v372
																}
															}
														} else {
															F_wolfSSL_Free(m, v205)
															mBase = m.M
															v368 = m.ExcPending
															if v368 != 0 {
																return int32(0)
															} else {
																v372 = v358
																m.G0 = v11 + int32(16)
																return v372
															}
														}
													}
												} else {
													v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 4)))
													v345 = v344
													v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
													v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
													v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
													v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
													v352 = F_wc_ecc_verify_hash_ex(m, v347, v349, l3, l4, v11+int32(12), v345)
													mBase = m.M
													v353 = m.ExcPending
													if v353 != 0 {
														return int32(0)
													} else {
														if v352 != 0 {
															v358 = v213
														} else {
															v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
															v358 = base.B2i32(v354 != int32(0))
														}
														v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
														if v359 != 0 {
															v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
															F_wolfSSL_Free(m, v359)
															mBase = m.M
															v362 = m.ExcPending
															if v362 != 0 {
																return int32(0)
															} else {
																v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
																if v363 != 0 {
																	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
																	F_wolfSSL_Free(m, v363)
																	mBase = m.M
																	v366 = m.ExcPending
																	if v366 != 0 {
																		return int32(0)
																	} else {
																		F_wolfSSL_Free(m, v205)
																		mBase = m.M
																		v368 = m.ExcPending
																		if v368 != 0 {
																			return int32(0)
																		} else {
																			v372 = v358
																			m.G0 = v11 + int32(16)
																			return v372
																		}
																	}
																} else {
																	F_wolfSSL_Free(m, v205)
																	mBase = m.M
																	v368 = m.ExcPending
																	if v368 != 0 {
																		return int32(0)
																	} else {
																		v372 = v358
																		m.G0 = v11 + int32(16)
																		return v372
																	}
																}
															}
														} else {
															v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
															if v363 != 0 {
																v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
																F_wolfSSL_Free(m, v363)
																mBase = m.M
																v366 = m.ExcPending
																if v366 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v205)
																	mBase = m.M
																	v368 = m.ExcPending
																	if v368 != 0 {
																		return int32(0)
																	} else {
																		v372 = v358
																		m.G0 = v11 + int32(16)
																		return v372
																	}
																}
															} else {
																F_wolfSSL_Free(m, v205)
																mBase = m.M
																v368 = m.ExcPending
																if v368 != 0 {
																	return int32(0)
																} else {
																	v372 = v358
																	m.G0 = v11 + int32(16)
																	return v372
																}
															}
														}
													}
												}
											} else {
												v345 = v222
												v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
												v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 4, 4)))
												v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
												v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 4, 4)))
												v352 = F_wc_ecc_verify_hash_ex(m, v347, v349, l3, l4, v11+int32(12), v345)
												mBase = m.M
												v353 = m.ExcPending
												if v353 != 0 {
													return int32(0)
												} else {
													if v352 != 0 {
														v358 = v213
													} else {
														v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
														v358 = base.B2i32(v354 != int32(0))
													}
													v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
													if v359 != 0 {
														v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 4, 4)))
														F_wolfSSL_Free(m, v359)
														mBase = m.M
														v362 = m.ExcPending
														if v362 != 0 {
															return int32(0)
														} else {
															v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
															if v363 != 0 {
																v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
																F_wolfSSL_Free(m, v363)
																mBase = m.M
																v366 = m.ExcPending
																if v366 != 0 {
																	return int32(0)
																} else {
																	F_wolfSSL_Free(m, v205)
																	mBase = m.M
																	v368 = m.ExcPending
																	if v368 != 0 {
																		return int32(0)
																	} else {
																		v372 = v358
																		m.G0 = v11 + int32(16)
																		return v372
																	}
																}
															} else {
																F_wolfSSL_Free(m, v205)
																mBase = m.M
																v368 = m.ExcPending
																if v368 != 0 {
																	return int32(0)
																} else {
																	v372 = v358
																	m.G0 = v11 + int32(16)
																	return v372
																}
															}
														}
													} else {
														v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
														if v363 != 0 {
															v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 4, 4)))
															F_wolfSSL_Free(m, v363)
															mBase = m.M
															v366 = m.ExcPending
															if v366 != 0 {
																return int32(0)
															} else {
																F_wolfSSL_Free(m, v205)
																mBase = m.M
																v368 = m.ExcPending
																if v368 != 0 {
																	return int32(0)
																} else {
																	v372 = v358
																	m.G0 = v11 + int32(16)
																	return v372
																}
															}
														} else {
															F_wolfSSL_Free(m, v205)
															mBase = m.M
															v368 = m.ExcPending
															if v368 != 0 {
																return int32(0)
															} else {
																v372 = v358
																m.G0 = v11 + int32(16)
																return v372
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
}
func F_wolfSSL_EVP_PKEY_verify_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	v2 = int32(0)
	if l0 == v2 {
		v16 = v2
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			v16 = v2
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
			switch v10 - int32(16) {
			case 0, 2:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(32)
				v16 = int32(1)
			default:
				v16 = int32(-2)
			}
		}
	}
	return v16
}
func F_wolfSSL_EVP_aes_128_ctr(m *base.Module) int32 {
	return int32(15919801)
}
func F_wolfSSL_EVP_aes_256_gcm(m *base.Module) int32 {
	return int32(15919789)
}
func F_wolfSSL_EVP_enc_null(m *base.Module) int32 {
	return int32(15919920)
}
func F_wolfssl_evp_digest_pk_final(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(576)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	if v10 != 0 {
		v11 = int32(0)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
		v15 = F_wc_HmacInit(m, v8, v13, v11)
		mBase = m.M
		if v15 != 0 {
			v60 = v11
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
			switch v16 - int32(3) {
			case 0:
				v19 = F_wc_Md5Copy(m, l0, v8)
				mBase = m.M
				v25 = v19
				if v25 != 0 {
					v60 = v11
				} else {
					v26 = int32(224)
					v30 = int32(128)
					base.MemoryCopy(m, v8+v26, l0+v26, v30)
					v32 = int32(352)
					base.MemoryCopy(m, v8+v32, l0+v32, v30)
					v38 = int32(528)
					v42 = int32(512)
					v46 = int32(496)
					v50 = int32(480)
					v39, v39__h, v43, v43__h, v47, v47__h, v51, v51__h = base.Simd_p_fx19(m, l0, v38, v8, v42, v46, v50)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v13
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v57)
					v60 = int32(1)
				}
			case 1:
				v20 = F_wc_ShaCopy(m, l0, v8)
				mBase = m.M
				v25 = v20
				if v25 != 0 {
					v60 = v11
				} else {
					v26 = int32(224)
					v30 = int32(128)
					base.MemoryCopy(m, v8+v26, l0+v26, v30)
					v32 = int32(352)
					base.MemoryCopy(m, v8+v32, l0+v32, v30)
					v38 = int32(528)
					v42 = int32(512)
					v46 = int32(496)
					v50 = int32(480)
					v39, v39__h, v43, v43__h, v47, v47__h, v51, v51__h = base.Simd_p_fx19(m, l0, v38, v8, v42, v46, v50)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v13
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v57)
					v60 = int32(1)
				}
			case 2:
				v21 = F_wc_Sha224Copy(m, l0, v8)
				mBase = m.M
				v25 = v21
				if v25 != 0 {
					v60 = v11
				} else {
					v26 = int32(224)
					v30 = int32(128)
					base.MemoryCopy(m, v8+v26, l0+v26, v30)
					v32 = int32(352)
					base.MemoryCopy(m, v8+v32, l0+v32, v30)
					v38 = int32(528)
					v42 = int32(512)
					v46 = int32(496)
					v50 = int32(480)
					v39, v39__h, v43, v43__h, v47, v47__h, v51, v51__h = base.Simd_p_fx19(m, l0, v38, v8, v42, v46, v50)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v13
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v57)
					v60 = int32(1)
				}
			case 3:
				v22 = F_wc_Sha224Copy(m, l0, v8)
				mBase = m.M
				v25 = v22
				if v25 != 0 {
					v60 = v11
				} else {
					v26 = int32(224)
					v30 = int32(128)
					base.MemoryCopy(m, v8+v26, l0+v26, v30)
					v32 = int32(352)
					base.MemoryCopy(m, v8+v32, l0+v32, v30)
					v38 = int32(528)
					v42 = int32(512)
					v46 = int32(496)
					v50 = int32(480)
					v39, v39__h, v43, v43__h, v47, v47__h, v51, v51__h = base.Simd_p_fx19(m, l0, v38, v8, v42, v46, v50)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v13
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v57)
					v60 = int32(1)
				}
			case 4:
				v23 = F_wc_Sha512Copy(m, l0, v8)
				mBase = m.M
				v25 = v23
				if v25 != 0 {
					v60 = v11
				} else {
					v26 = int32(224)
					v30 = int32(128)
					base.MemoryCopy(m, v8+v26, l0+v26, v30)
					v32 = int32(352)
					base.MemoryCopy(m, v8+v32, l0+v32, v30)
					v38 = int32(528)
					v42 = int32(512)
					v46 = int32(496)
					v50 = int32(480)
					v39, v39__h, v43, v43__h, v47, v47__h, v51, v51__h = base.Simd_p_fx19(m, l0, v38, v8, v42, v46, v50)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v13
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v57)
					v60 = int32(1)
				}
			case 5:
				v24 = F_wc_Sha512Copy(m, l0, v8)
				mBase = m.M
				v25 = v24
				if v25 != 0 {
					v60 = v11
				} else {
					v26 = int32(224)
					v30 = int32(128)
					base.MemoryCopy(m, v8+v26, l0+v26, v30)
					v32 = int32(352)
					base.MemoryCopy(m, v8+v32, l0+v32, v30)
					v38 = int32(528)
					v42 = int32(512)
					v46 = int32(496)
					v50 = int32(480)
					v39, v39__h, v43, v43__h, v47, v47__h, v51, v51__h = base.Simd_p_fx19(m, l0, v38, v8, v42, v46, v50)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 544, 4))) = v13
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))) = uint8(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v57)
					v60 = int32(1)
				}
			default:
				v60 = v11
			}
		}
		if v60 == int32(0) {
			if v8 != 0 {
				v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))))
				switch v63 - int32(5) {
				case 0:
					F_wc_Sha224Free(m, v8)
					mBase = m.M
				case 1:
					F_wc_Sha224Free(m, v8)
					mBase = m.M
				case 2:
					F_wc_Sha512Free(m, v8)
					mBase = m.M
				case 3:
					F_wc_Sha512Free(m, v8)
					mBase = m.M
				default:
				}
				v70 = base.AtomicFence(m)
				base.MemoryFill(m, v8, int32(0), int32(552))
				v74 = base.AtomicFence(m)
			} else {
			}
			v366 = v4
		} else {
			v77 = int32(-173)
			if v8 == int32(0) {
				v162 = v77
			} else {
				if l1 == int32(0) {
					v162 = v77
				} else {
					v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))))
					if v82 == int32(0) {
						v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))))
						v88 = F_HmacKeyHashUpdate(m, v85, v8, v8+int32(224))
						mBase = m.M
						if v88 != 0 {
							v162 = v88
						} else {
							v89 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v89)
							v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))))
							switch v93 - int32(3) {
							case 0:
								v97 = v8 + int32(480)
								v98 = F_wc_Md5Final(m, v8, v97)
								mBase = m.M
								if v98 != 0 {
									v162 = v98
								} else {
									v102 = F_wc_Md5Update(m, v8, v8+int32(352), int32(64))
									mBase = m.M
									if v102 != 0 {
										v162 = v102
									} else {
										v104 = F_wc_Md5Update(m, v8, v97, int32(16))
										mBase = m.M
										if v104 != 0 {
											v162 = v104
										} else {
											v105 = F_wc_Md5Final(m, v8, l1)
											mBase = m.M
											v158 = v105
											if v158 != 0 {
												v162 = v158
											} else {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
												v162 = v159
											}
										}
									}
								}
							case 1:
								v107 = v8 + int32(480)
								v108 = F_wc_ShaFinal(m, v8, v107)
								mBase = m.M
								if v108 != 0 {
									v162 = v108
								} else {
									v112 = F_wc_ShaUpdate(m, v8, v8+int32(352), int32(64))
									mBase = m.M
									if v112 != 0 {
										v162 = v112
									} else {
										v114 = F_wc_ShaUpdate(m, v8, v107, int32(20))
										mBase = m.M
										if v114 != 0 {
											v162 = v114
										} else {
											v115 = F_wc_ShaFinal(m, v8, l1)
											mBase = m.M
											v158 = v115
											if v158 != 0 {
												v162 = v158
											} else {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
												v162 = v159
											}
										}
									}
								}
							case 2:
								v117 = v8 + int32(480)
								v118 = F_wc_Sha224Final(m, v8, v117)
								mBase = m.M
								if v118 != 0 {
									v162 = v118
								} else {
									v122 = F_wc_Sha256Update(m, v8, v8+int32(352), int32(64))
									mBase = m.M
									if v122 != 0 {
										v162 = v122
									} else {
										v124 = F_wc_Sha256Update(m, v8, v117, int32(28))
										mBase = m.M
										if v124 != 0 {
											v162 = v124
										} else {
											v125 = F_wc_Sha224Final(m, v8, l1)
											mBase = m.M
											v158 = v125
											if v158 != 0 {
												v162 = v158
											} else {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
												v162 = v159
											}
										}
									}
								}
							case 3:
								v127 = v8 + int32(480)
								v128 = F_wc_Sha256Final(m, v8, v127)
								mBase = m.M
								if v128 != 0 {
									v162 = v128
								} else {
									v132 = F_wc_Sha256Update(m, v8, v8+int32(352), int32(64))
									mBase = m.M
									if v132 != 0 {
										v162 = v132
									} else {
										v134 = F_wc_Sha256Update(m, v8, v127, int32(32))
										mBase = m.M
										if v134 != 0 {
											v162 = v134
										} else {
											v135 = F_wc_Sha256Final(m, v8, l1)
											mBase = m.M
											v158 = v135
											if v158 != 0 {
												v162 = v158
											} else {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
												v162 = v159
											}
										}
									}
								}
							case 4:
								v137 = v8 + int32(480)
								v138 = F_wc_Sha384Final(m, v8, v137)
								mBase = m.M
								if v138 != 0 {
									v162 = v138
								} else {
									v142 = F_wc_Sha512Update(m, v8, v8+int32(352), int32(128))
									mBase = m.M
									if v142 != 0 {
										v162 = v142
									} else {
										v144 = F_wc_Sha512Update(m, v8, v137, int32(48))
										mBase = m.M
										if v144 != 0 {
											v162 = v144
										} else {
											v145 = F_wc_Sha384Final(m, v8, l1)
											mBase = m.M
											v158 = v145
											if v158 != 0 {
												v162 = v158
											} else {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
												v162 = v159
											}
										}
									}
								}
							case 5:
								v147 = v8 + int32(480)
								v148 = F_wc_Sha512Final(m, v8, v147)
								mBase = m.M
								if v148 != 0 {
									v162 = v148
								} else {
									v152 = F_wc_Sha512Update(m, v8, v8+int32(352), int32(128))
									mBase = m.M
									if v152 != 0 {
										v162 = v152
									} else {
										v154 = F_wc_Sha512Update(m, v8, v147, int32(64))
										mBase = m.M
										if v154 != 0 {
											v162 = v154
										} else {
											v155 = F_wc_Sha512Final(m, v8, l1)
											mBase = m.M
											v158 = v155
											if v158 != 0 {
												v162 = v158
											} else {
												v159 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
												v162 = v159
											}
										}
									}
								}
							default:
								v162 = int32(-173)
							}
						}
					} else {
						v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))))
						switch v93 - int32(3) {
						case 0:
							v97 = v8 + int32(480)
							v98 = F_wc_Md5Final(m, v8, v97)
							mBase = m.M
							if v98 != 0 {
								v162 = v98
							} else {
								v102 = F_wc_Md5Update(m, v8, v8+int32(352), int32(64))
								mBase = m.M
								if v102 != 0 {
									v162 = v102
								} else {
									v104 = F_wc_Md5Update(m, v8, v97, int32(16))
									mBase = m.M
									if v104 != 0 {
										v162 = v104
									} else {
										v105 = F_wc_Md5Final(m, v8, l1)
										mBase = m.M
										v158 = v105
										if v158 != 0 {
											v162 = v158
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
											v162 = v159
										}
									}
								}
							}
						case 1:
							v107 = v8 + int32(480)
							v108 = F_wc_ShaFinal(m, v8, v107)
							mBase = m.M
							if v108 != 0 {
								v162 = v108
							} else {
								v112 = F_wc_ShaUpdate(m, v8, v8+int32(352), int32(64))
								mBase = m.M
								if v112 != 0 {
									v162 = v112
								} else {
									v114 = F_wc_ShaUpdate(m, v8, v107, int32(20))
									mBase = m.M
									if v114 != 0 {
										v162 = v114
									} else {
										v115 = F_wc_ShaFinal(m, v8, l1)
										mBase = m.M
										v158 = v115
										if v158 != 0 {
											v162 = v158
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
											v162 = v159
										}
									}
								}
							}
						case 2:
							v117 = v8 + int32(480)
							v118 = F_wc_Sha224Final(m, v8, v117)
							mBase = m.M
							if v118 != 0 {
								v162 = v118
							} else {
								v122 = F_wc_Sha256Update(m, v8, v8+int32(352), int32(64))
								mBase = m.M
								if v122 != 0 {
									v162 = v122
								} else {
									v124 = F_wc_Sha256Update(m, v8, v117, int32(28))
									mBase = m.M
									if v124 != 0 {
										v162 = v124
									} else {
										v125 = F_wc_Sha224Final(m, v8, l1)
										mBase = m.M
										v158 = v125
										if v158 != 0 {
											v162 = v158
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
											v162 = v159
										}
									}
								}
							}
						case 3:
							v127 = v8 + int32(480)
							v128 = F_wc_Sha256Final(m, v8, v127)
							mBase = m.M
							if v128 != 0 {
								v162 = v128
							} else {
								v132 = F_wc_Sha256Update(m, v8, v8+int32(352), int32(64))
								mBase = m.M
								if v132 != 0 {
									v162 = v132
								} else {
									v134 = F_wc_Sha256Update(m, v8, v127, int32(32))
									mBase = m.M
									if v134 != 0 {
										v162 = v134
									} else {
										v135 = F_wc_Sha256Final(m, v8, l1)
										mBase = m.M
										v158 = v135
										if v158 != 0 {
											v162 = v158
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
											v162 = v159
										}
									}
								}
							}
						case 4:
							v137 = v8 + int32(480)
							v138 = F_wc_Sha384Final(m, v8, v137)
							mBase = m.M
							if v138 != 0 {
								v162 = v138
							} else {
								v142 = F_wc_Sha512Update(m, v8, v8+int32(352), int32(128))
								mBase = m.M
								if v142 != 0 {
									v162 = v142
								} else {
									v144 = F_wc_Sha512Update(m, v8, v137, int32(48))
									mBase = m.M
									if v144 != 0 {
										v162 = v144
									} else {
										v145 = F_wc_Sha384Final(m, v8, l1)
										mBase = m.M
										v158 = v145
										if v158 != 0 {
											v162 = v158
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
											v162 = v159
										}
									}
								}
							}
						case 5:
							v147 = v8 + int32(480)
							v148 = F_wc_Sha512Final(m, v8, v147)
							mBase = m.M
							if v148 != 0 {
								v162 = v148
							} else {
								v152 = F_wc_Sha512Update(m, v8, v8+int32(352), int32(128))
								mBase = m.M
								if v152 != 0 {
									v162 = v152
								} else {
									v154 = F_wc_Sha512Update(m, v8, v147, int32(64))
									mBase = m.M
									if v154 != 0 {
										v162 = v154
									} else {
										v155 = F_wc_Sha512Final(m, v8, l1)
										mBase = m.M
										v158 = v155
										if v158 != 0 {
											v162 = v158
										} else {
											v159 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 549, 1))) = uint8(v159)
											v162 = v159
										}
									}
								}
							}
						default:
							v162 = int32(-173)
						}
					}
				}
			}
			if v8 != 0 {
				v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 548, 1))))
				switch v166 - int32(5) {
				case 0:
					F_wc_Sha224Free(m, v8)
					mBase = m.M
				case 1:
					F_wc_Sha224Free(m, v8)
					mBase = m.M
				case 2:
					F_wc_Sha512Free(m, v8)
					mBase = m.M
				case 3:
					F_wc_Sha512Free(m, v8)
					mBase = m.M
				default:
				}
				v173 = base.AtomicFence(m)
				base.MemoryFill(m, v8, int32(0), int32(552))
				v177 = base.AtomicFence(m)
			} else {
			}
			v366 = base.B2i32(v162 == int32(0))
		}
		m.G0 = v8 + int32(576)
		return v366
	} else {
		base.MemoryFill(m, v8, int32(0), int32(568))
		v181 = F_wolfSSL_EVP_MD_CTX_copy_ex(m, v8, l0)
		mBase = m.M
		v184 = m.ExcPending
		if v184 != 0 {
			return int32(0)
		} else {
			if v181 == int32(0) {
				v362 = v4
			} else {
				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 560, 4)))
				if v190 != 0 {
					v203 = int32(8796163)
				} else {
					v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
					v194 = v192 - int32(3)
					if base.Ui32(int32(14)) < base.Ui32(v194) {
						v203 = int32(0)
					} else {
						v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
						v203 = v201
					}
				}
				v204 = int32(0)
				if v203 == v204 {
					v286 = v204
				} else {
					v211 = F_strcmp(m, v203, int32(8811604))
					mBase = m.M
					if v211 == int32(0) {
						v284 = int32(18524560)
						v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
						v286 = v285
					} else {
						v217 = F_strcmp(m, v203, int32(8817347))
						mBase = m.M
						if v217 == int32(0) {
							v284 = int32(18524572)
							v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
							v286 = v285
						} else {
							v223 = F_strcmp(m, v203, int32(8799805))
							mBase = m.M
							if v223 == int32(0) {
								v284 = int32(18524584)
								v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
								v286 = v285
							} else {
								v229 = F_strcmp(m, v203, int32(8813221))
								mBase = m.M
								if v229 == int32(0) {
									v284 = int32(18524596)
									v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
									v286 = v285
								} else {
									v235 = F_strcmp(m, v203, int32(8810609))
									mBase = m.M
									if v235 == int32(0) {
										v284 = int32(18524608)
										v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
										v286 = v285
									} else {
										v241 = F_strcmp(m, v203, int32(8812810))
										mBase = m.M
										if v241 == int32(0) {
											v284 = int32(18524620)
											v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
											v286 = v285
										} else {
											v247 = F_strcmp(m, v203, int32(8816124))
											mBase = m.M
											if v247 == int32(0) {
												v284 = int32(18524632)
												v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
												v286 = v285
											} else {
												v253 = F_strcmp(m, v203, int32(8813249))
												mBase = m.M
												if v253 == int32(0) {
													v284 = int32(18524644)
													v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
													v286 = v285
												} else {
													v259 = F_strcmp(m, v203, int32(8810708))
													mBase = m.M
													if v259 == int32(0) {
														v284 = int32(18524656)
														v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
														v286 = v285
													} else {
														v265 = F_strcmp(m, v203, int32(8813240))
														mBase = m.M
														if v265 == int32(0) {
															v284 = int32(18524668)
															v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
															v286 = v285
														} else {
															v271 = F_strcmp(m, v203, int32(8810699))
															mBase = m.M
															if v271 == int32(0) {
																v284 = int32(18524680)
																v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
																v286 = v285
															} else {
																v277 = F_strcmp(m, v203, int32(8812829))
																mBase = m.M
																if v277 == int32(0) {
																	v284 = int32(18524692)
																	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
																	v286 = v285
																} else {
																	v281 = F_strcmp(m, v203, int32(8816145))
																	mBase = m.M
																	if v281 != 0 {
																		v286 = v204
																	} else {
																		v284 = int32(18524704)
																		v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
																		v286 = v285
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
				if base.B2i32(base.Ui32(int32(18)) <= base.Ui32(v286))&base.B2i32(v286 != int32(20)) != 0 {
					v362 = v4
				} else {
					switch v286 - int32(3) {
					case 0:
						v295 = F_wc_Md5Final(m, v8, l1)
						mBase = m.M
						v296 = int32(0)
						v297 = base.B2i32(v295 == v296)
						if l2 == v296 {
							v358 = v297
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(16)
							v360 = v297
						}
					case 1:
						v302 = F_wc_ShaFinal(m, v8, l1)
						mBase = m.M
						v303 = int32(0)
						v304 = base.B2i32(v302 == v303)
						if l2 == v303 {
							v358 = v304
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(20)
							v360 = v304
						}
					case 2:
						v309 = F_wc_Sha224Final(m, v8, l1)
						mBase = m.M
						F_wc_Sha224Free(m, v8)
						mBase = m.M
						v311 = int32(0)
						v312 = base.B2i32(v309 == v311)
						if l2 == v311 {
							v358 = v312
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(28)
							v360 = v312
						}
					case 3:
						v317 = F_wc_Sha256Final(m, v8, l1)
						mBase = m.M
						F_wc_Sha224Free(m, v8)
						mBase = m.M
						v319 = int32(0)
						v320 = base.B2i32(v317 == v319)
						if l2 == v319 {
							v358 = v320
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
							v360 = v320
						}
					case 4:
						v325 = F_wc_Sha384Final(m, v8, l1)
						mBase = m.M
						F_wc_Sha512Free(m, v8)
						mBase = m.M
						v327 = int32(0)
						v328 = base.B2i32(v325 == v327)
						if l2 == v327 {
							v358 = v328
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(48)
							v360 = v328
						}
					case 5:
						v333 = F_wc_Sha512Final(m, v8, l1)
						mBase = m.M
						F_wc_Sha512Free(m, v8)
						mBase = m.M
						v335 = int32(0)
						v336 = base.B2i32(v333 == v335)
						if l2 == v335 {
							v358 = v336
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(64)
							v360 = v336
						}
					default:
						v358 = int32(0)
						v360 = v358
					case 11, 12, 15, 16, 17:
						v358 = int32(-174)
						v360 = v358
					case 13:
						v341 = F_wc_Sha512_224Final(m, v8, l1)
						mBase = m.M
						F_wc_Sha512_224Free(m, v8)
						mBase = m.M
						v343 = int32(0)
						v344 = base.B2i32(v341 == v343)
						if l2 == v343 {
							v358 = v344
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(28)
							v360 = v344
						}
					case 14:
						v349 = F_wc_Sha512_256Final(m, v8, l1)
						mBase = m.M
						F_wc_Sha512_224Free(m, v8)
						mBase = m.M
						v351 = int32(0)
						v352 = base.B2i32(v349 == v351)
						if l2 == v351 {
							v358 = v352
							v360 = v358
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(32)
							v360 = v352
						}
					}
					v362 = v360
				}
			}
			v363 = F_wolfSSL_EVP_MD_CTX_cleanup(m, v8)
			mBase = m.M
			v364 = m.ExcPending
			if v364 != 0 {
				return int32(0)
			} else {
				v366 = v362
				m.G0 = v8 + int32(576)
				return v366
			}
		}
	}
}
