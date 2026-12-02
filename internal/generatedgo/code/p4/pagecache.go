package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_pagecache_delete_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v431 int32
	_ = v431
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
	if v14&int32(16) != 0 {
		v311 = int32(0)
		v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
		if v315 != int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v315 - int32(1)
		} else {
			v321 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v321
			v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v321
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v323
			v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			if v327 == v321 {
			} else {
				v331 = l1 + int32(48)
				v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
				v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4)))
				v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4)))
				if v338 != int32(1) {
					v343 = v337
					v344 = int32(0)
					for {
						v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4)))
						v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 140, 4)))
						if v347 == int32(1) {
							if v344 != 0 {
								v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v350
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4))) = v343
								v359 = v343
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v343
								v359 = v343
							}
						} else {
							v356 = F_pthread_cond_signal(m, v343+int32(4))
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = int32(0)
							v359 = v344
						}
						if v343 != v336 {
							v343 = v346
							v344 = v359
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v359
				} else {
					v364 = F_pthread_cond_signal(m, v337+int32(4))
					mBase = m.M
					if v337 == v336 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(0)
					} else {
						v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4))) = v368
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4))) = int32(0)
				}
			}
		}
		v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v379 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v378 - v379
		v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v382 - v379
		F_unreg_request_2(m, l0, l1, v379)
		mBase = m.M
		v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v390 = v388 - v379
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v390
		if v390 != 0 {
			v431 = v311
		} else {
			v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			if v392 == int32(0) {
				v431 = v311
			} else {
				v395 = v392
				v397 = v311
				v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
				v403 = v401 + int32(4)
				v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
				if v405 == int32(0) {
					v409 = F___private_cond_signal(m, v403, int32(1))
					mBase = m.M
				} else {
					v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
					if v410 != 0 {
						v412 = v401 + int32(12)
						for {
							v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
							v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
							if v415 != v419 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v412, int32(1))
						mBase = m.M
					} else {
					}
				}
				v431 = v397
			}
		}
		m.G0 = v12 + int32(32)
		return base.I32_extend8_s(v431)
	} else {
		if v14&int32(32) != 0 {
			if l3|v14&int32(128) != 0 {
				v24 = l0 + int32(108)
				v25 = F___pthread_mutex_unlock(m, v24)
				mBase = m.M
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v29
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v27
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v32
				v34 = int32(1)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v12+int32(8))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v38 != 0 {
						v65 = v34
						v66 = F___pthread_mutex_lock(m, v24)
						mBase = m.M
						v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v67 + int64(1)
						if v65&int32(255) == int32(0) {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
							v106 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v105 - v106
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v109 - v106
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
							if v118 != int32(1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v118 - int32(1)
							} else {
								v124 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v124
								v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v124
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v126
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
								if v130 == v124 {
								} else {
									v134 = l1 + int32(48)
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
									v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4)))
									v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 140, 4)))
									if v141 != int32(1) {
										v146 = v140
										v147 = int32(0)
										for {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4)))
											v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 140, 4)))
											if v150 == int32(1) {
												if v147 != 0 {
													v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v153
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4))) = v146
													v162 = v146
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v146
													v162 = v146
												}
											} else {
												v159 = F_pthread_cond_signal(m, v146+int32(4))
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = int32(0)
												v162 = v147
											}
											if v146 != v139 {
												v146 = v149
												v147 = v162
												continue
											} else {
												break
											}
											break
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v162
									} else {
										v167 = F_pthread_cond_signal(m, v140+int32(4))
										mBase = m.M
										if v140 == v139 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = int32(0)
										} else {
											v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4))) = v171
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4))) = int32(0)
									}
								}
							}
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							v182 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v181 - v182
							v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v185 - v182
							v189 = int32(0)
							v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							if v195 != 0 {
								v197 = v194 | int32(8)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v197)
								v199 = F__my_thread_var(m)
								mBase = m.M
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 64, 4)))
								if v201 != 0 {
									v203 = v199 + int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v203
									v207 = F_pthread_cond_wait(m, v203, l0+int32(108))
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
								} else {
								}
								v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								F_unlink_hash_2(m, l0, v228)
								mBase = m.M
							} else {
							}
							v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
							v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							if v233 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v232
								v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v236 = v235
							} else {
								v236 = int32(0)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v236
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = int64(72057594037927935)
							v240 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v240)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
							if v244 == int32(1) {
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v247 - int32(1)
							} else {
							}
							v251 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v251
							F_unreg_request_2(m, l0, l1, v251)
							mBase = m.M
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
							if v255 == v251 {
								v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if l1 == v258 {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
								} else {
									v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v262
									v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v264
									v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
									if l1 == v266 {
										v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v268
									} else {
									}
									v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
									if v270 != l1 {
									} else {
										v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v272
									}
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
								v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v277
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
								v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v280 + int32(1)
							} else {
								v285 = v194 & int32(8)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v285)
							}
							v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
							if v290 == int32(0) {
							} else {
								F_wqueue_release_queue(m, l1+int32(44))
								mBase = m.M
							}
							v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
							v307 = v305 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v307
							if v307 != 0 {
								v431 = v189
							} else {
								v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if v309 != 0 {
									v395 = v309
									v397 = v189
									v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
									v403 = v401 + int32(4)
									v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
									if v405 == int32(0) {
										v409 = F___private_cond_signal(m, v403, int32(1))
										mBase = m.M
									} else {
										v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
										if v410 != 0 {
											v412 = v401 + int32(12)
											for {
												v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
												v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
												if v415 != v419 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v412, int32(1))
											mBase = m.M
										} else {
										}
									}
									v431 = v397
								} else {
									v431 = v189
								}
							}
						} else {
							v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
							v77 = v75 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v77)
							v79 = m.G1
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 2))) = uint16(v83)
							v311 = v65
							v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
							if v315 != int32(1) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v315 - int32(1)
							} else {
								v321 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v321
								v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v321
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v323
								v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
								if v327 == v321 {
								} else {
									v331 = l1 + int32(48)
									v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
									v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4)))
									v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4)))
									if v338 != int32(1) {
										v343 = v337
										v344 = int32(0)
										for {
											v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4)))
											v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 140, 4)))
											if v347 == int32(1) {
												if v344 != 0 {
													v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v350
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4))) = v343
													v359 = v343
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v343
													v359 = v343
												}
											} else {
												v356 = F_pthread_cond_signal(m, v343+int32(4))
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = int32(0)
												v359 = v344
											}
											if v343 != v336 {
												v343 = v346
												v344 = v359
												continue
											} else {
												break
											}
											break
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v359
									} else {
										v364 = F_pthread_cond_signal(m, v337+int32(4))
										mBase = m.M
										if v337 == v336 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(0)
										} else {
											v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4))) = v368
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4))) = int32(0)
									}
								}
							}
							v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							v379 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v378 - v379
							v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v382 - v379
							F_unreg_request_2(m, l0, l1, v379)
							mBase = m.M
							v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
							v390 = v388 - v379
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v390
							if v390 != 0 {
								v431 = v311
							} else {
								v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								if v392 == int32(0) {
									v431 = v311
								} else {
									v395 = v392
									v397 = v311
									v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
									v403 = v401 + int32(4)
									v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
									if v405 == int32(0) {
										v409 = F___private_cond_signal(m, v403, int32(1))
										mBase = m.M
									} else {
										v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
										if v410 != 0 {
											v412 = v401 + int32(12)
											for {
												v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
												v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
												if v415 != v419 {
													continue
												} else {
													break
												}
												break
											}
											F___wasilibc_futex_wake_wasix(m, v412, int32(1))
											mBase = m.M
										} else {
										}
									}
									v431 = v397
								}
							}
						}
						m.G0 = v12 + int32(32)
						return base.I32_extend8_s(v431)
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
						v45 = m.T0[v44].(func(*base.Module, int32) int32)(m, v12+int32(8))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							if v45 != 0 {
								v65 = v34
								v66 = F___pthread_mutex_lock(m, v24)
								mBase = m.M
								v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v67 + int64(1)
								if v65&int32(255) == int32(0) {
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
									v106 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v105 - v106
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v109 - v106
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
									if v118 != int32(1) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v118 - int32(1)
									} else {
										v124 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v124
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v124
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v126
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										if v130 == v124 {
										} else {
											v134 = l1 + int32(48)
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
											v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4)))
											v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 140, 4)))
											if v141 != int32(1) {
												v146 = v140
												v147 = int32(0)
												for {
													v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4)))
													v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 140, 4)))
													if v150 == int32(1) {
														if v147 != 0 {
															v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v153
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4))) = v146
															v162 = v146
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v146
															v162 = v146
														}
													} else {
														v159 = F_pthread_cond_signal(m, v146+int32(4))
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = int32(0)
														v162 = v147
													}
													if v146 != v139 {
														v146 = v149
														v147 = v162
														continue
													} else {
														break
													}
													break
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v162
											} else {
												v167 = F_pthread_cond_signal(m, v140+int32(4))
												mBase = m.M
												if v140 == v139 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = int32(0)
												} else {
													v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4))) = v171
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4))) = int32(0)
											}
										}
									}
									v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
									v182 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v181 - v182
									v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v185 - v182
									v189 = int32(0)
									v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
									v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									if v195 != 0 {
										v197 = v194 | int32(8)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v197)
										v199 = F__my_thread_var(m)
										mBase = m.M
										v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 64, 4)))
										if v201 != 0 {
											v203 = v199 + int32(4)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v203
											v207 = F_pthread_cond_wait(m, v203, l0+int32(108))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
										} else {
										}
										v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										F_unlink_hash_2(m, l0, v228)
										mBase = m.M
									} else {
									}
									v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
									v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									if v233 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v232
										v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										v236 = v235
									} else {
										v236 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v236
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = int64(72057594037927935)
									v240 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v240)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
									v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
									if v244 == int32(1) {
										v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v247 - int32(1)
									} else {
									}
									v251 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v251
									F_unreg_request_2(m, l0, l1, v251)
									mBase = m.M
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
									if v255 == v251 {
										v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										if l1 == v258 {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
										} else {
											v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v262
											v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v264
											v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											if l1 == v266 {
												v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v268
											} else {
											}
											v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
											if v270 != l1 {
											} else {
												v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v272
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
										v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v277
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
										v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v280 + int32(1)
									} else {
										v285 = v194 & int32(8)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v285)
									}
									v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
									if v290 == int32(0) {
									} else {
										F_wqueue_release_queue(m, l1+int32(44))
										mBase = m.M
									}
									v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
									v307 = v305 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v307
									if v307 != 0 {
										v431 = v189
									} else {
										v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										if v309 != 0 {
											v395 = v309
											v397 = v189
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
											v403 = v401 + int32(4)
											v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
											if v405 == int32(0) {
												v409 = F___private_cond_signal(m, v403, int32(1))
												mBase = m.M
											} else {
												v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
												if v410 != 0 {
													v412 = v401 + int32(12)
													for {
														v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
														v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
														if v415 != v419 {
															continue
														} else {
															break
														}
														break
													}
													F___wasilibc_futex_wake_wasix(m, v412, int32(1))
													mBase = m.M
												} else {
												}
											}
											v431 = v397
										} else {
											v431 = v189
										}
									}
								} else {
									v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
									v77 = v75 | int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v77)
									v79 = m.G1
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 2))) = uint16(v83)
									v311 = v65
									v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
									if v315 != int32(1) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v315 - int32(1)
									} else {
										v321 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v321
										v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v321
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v323
										v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
										if v327 == v321 {
										} else {
											v331 = l1 + int32(48)
											v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
											v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4)))
											v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4)))
											if v338 != int32(1) {
												v343 = v337
												v344 = int32(0)
												for {
													v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4)))
													v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 140, 4)))
													if v347 == int32(1) {
														if v344 != 0 {
															v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v350
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4))) = v343
															v359 = v343
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v343
															v359 = v343
														}
													} else {
														v356 = F_pthread_cond_signal(m, v343+int32(4))
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = int32(0)
														v359 = v344
													}
													if v343 != v336 {
														v343 = v346
														v344 = v359
														continue
													} else {
														break
													}
													break
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v359
											} else {
												v364 = F_pthread_cond_signal(m, v337+int32(4))
												mBase = m.M
												if v337 == v336 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(0)
												} else {
													v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4))) = v368
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4))) = int32(0)
											}
										}
									}
									v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
									v379 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v378 - v379
									v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v382 - v379
									F_unreg_request_2(m, l0, l1, v379)
									mBase = m.M
									v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
									v390 = v388 - v379
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v390
									if v390 != 0 {
										v431 = v311
									} else {
										v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
										if v392 == int32(0) {
											v431 = v311
										} else {
											v395 = v392
											v397 = v311
											v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
											v403 = v401 + int32(4)
											v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
											if v405 == int32(0) {
												v409 = F___private_cond_signal(m, v403, int32(1))
												mBase = m.M
											} else {
												v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
												if v410 != 0 {
													v412 = v401 + int32(12)
													for {
														v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
														v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
														if v415 != v419 {
															continue
														} else {
															break
														}
														break
													}
													F___wasilibc_futex_wake_wasix(m, v412, int32(1))
													mBase = m.M
												} else {
												}
											}
											v431 = v397
										}
									}
								}
								m.G0 = v12 + int32(32)
								return base.I32_extend8_s(v431)
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 4)))
								if v47 != 0 {
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1476, 4)))
									v52 = (v48 | int32(-33)) & v26
								} else {
									v52 = v26
								}
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
								v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))))
								v58 = F_my_pwrite(m, v53, v54, v55, v29<<(uint(v56)%64), v52)
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
									m.T0[v62].(func(*base.Module, int32, int32))(m, v58, v12+int32(8))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										v65 = v58
										v66 = F___pthread_mutex_lock(m, v24)
										mBase = m.M
										v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = v67 + int64(1)
										if v65&int32(255) == int32(0) {
											v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
											v106 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v105 - v106
											v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v109 - v106
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
											if v118 != int32(1) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v118 - int32(1)
											} else {
												v124 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v124
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v124
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v126
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												if v130 == v124 {
												} else {
													v134 = l1 + int32(48)
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4)))
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 140, 4)))
													if v141 != int32(1) {
														v146 = v140
														v147 = int32(0)
														for {
															v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4)))
															v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 140, 4)))
															if v150 == int32(1) {
																if v147 != 0 {
																	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v153
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4))) = v146
																	v162 = v146
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v146
																	v162 = v146
																}
															} else {
																v159 = F_pthread_cond_signal(m, v146+int32(4))
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = int32(0)
																v162 = v147
															}
															if v146 != v139 {
																v146 = v149
																v147 = v162
																continue
															} else {
																break
															}
															break
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v162
													} else {
														v167 = F_pthread_cond_signal(m, v140+int32(4))
														mBase = m.M
														if v140 == v139 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = int32(0)
														} else {
															v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4))) = v171
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4))) = int32(0)
													}
												}
											}
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
											v182 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v181 - v182
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v185 - v182
											v189 = int32(0)
											v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
											v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											if v195 != 0 {
												v197 = v194 | int32(8)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v197)
												v199 = F__my_thread_var(m)
												mBase = m.M
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 64, 4)))
												if v201 != 0 {
													v203 = v199 + int32(4)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v203
													v207 = F_pthread_cond_wait(m, v203, l0+int32(108))
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
												} else {
												}
												v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												F_unlink_hash_2(m, l0, v228)
												mBase = m.M
											} else {
											}
											v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
											v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											if v233 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v232
												v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												v236 = v235
											} else {
												v236 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v236
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = int64(72057594037927935)
											v240 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v240)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
											v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
											if v244 == int32(1) {
												v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v247 - int32(1)
											} else {
											}
											v251 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v251
											F_unreg_request_2(m, l0, l1, v251)
											mBase = m.M
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
											if v255 == v251 {
												v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												if l1 == v258 {
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
												} else {
													v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v262
													v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v264
													v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
													if l1 == v266 {
														v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v268
													} else {
													}
													v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
													if v270 != l1 {
													} else {
														v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v272
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
												v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v277
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
												v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v280 + int32(1)
											} else {
												v285 = v194 & int32(8)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v285)
											}
											v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
											if v290 == int32(0) {
											} else {
												F_wqueue_release_queue(m, l1+int32(44))
												mBase = m.M
											}
											v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
											v307 = v305 - int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v307
											if v307 != 0 {
												v431 = v189
											} else {
												v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if v309 != 0 {
													v395 = v309
													v397 = v189
													v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
													v403 = v401 + int32(4)
													v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
													if v405 == int32(0) {
														v409 = F___private_cond_signal(m, v403, int32(1))
														mBase = m.M
													} else {
														v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
														if v410 != 0 {
															v412 = v401 + int32(12)
															for {
																v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
																v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
																if v415 != v419 {
																	continue
																} else {
																	break
																}
																break
															}
															F___wasilibc_futex_wake_wasix(m, v412, int32(1))
															mBase = m.M
														} else {
														}
													}
													v431 = v397
												} else {
													v431 = v189
												}
											}
										} else {
											v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
											v77 = v75 | int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v77)
											v79 = m.G1
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 2))) = uint16(v83)
											v311 = v65
											v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
											if v315 != int32(1) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v315 - int32(1)
											} else {
												v321 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v321
												v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v321
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v323
												v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
												if v327 == v321 {
												} else {
													v331 = l1 + int32(48)
													v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
													v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4)))
													v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4)))
													if v338 != int32(1) {
														v343 = v337
														v344 = int32(0)
														for {
															v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4)))
															v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 140, 4)))
															if v347 == int32(1) {
																if v344 != 0 {
																	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v350
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4))) = v343
																	v359 = v343
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v343
																	v359 = v343
																}
															} else {
																v356 = F_pthread_cond_signal(m, v343+int32(4))
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = int32(0)
																v359 = v344
															}
															if v343 != v336 {
																v343 = v346
																v344 = v359
																continue
															} else {
																break
															}
															break
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v359
													} else {
														v364 = F_pthread_cond_signal(m, v337+int32(4))
														mBase = m.M
														if v337 == v336 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(0)
														} else {
															v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4))) = v368
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4))) = int32(0)
													}
												}
											}
											v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
											v379 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v378 - v379
											v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v382 - v379
											F_unreg_request_2(m, l0, l1, v379)
											mBase = m.M
											v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
											v390 = v388 - v379
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v390
											if v390 != 0 {
												v431 = v311
											} else {
												v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
												if v392 == int32(0) {
													v431 = v311
												} else {
													v395 = v392
													v397 = v311
													v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
													v403 = v401 + int32(4)
													v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
													if v405 == int32(0) {
														v409 = F___private_cond_signal(m, v403, int32(1))
														mBase = m.M
													} else {
														v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
														if v410 != 0 {
															v412 = v401 + int32(12)
															for {
																v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
																v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
																if v415 != v419 {
																	continue
																} else {
																	break
																}
																break
															}
															F___wasilibc_futex_wake_wasix(m, v412, int32(1))
															mBase = m.M
														} else {
														}
													}
													v431 = v397
												}
											}
										}
										m.G0 = v12 + int32(32)
										return base.I32_extend8_s(v431)
									}
								}
							}
						}
					}
				}
			} else {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v85
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 56, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v88
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v90
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 40, 4)))
				v95 = m.T0[v94].(func(*base.Module, int32) int32)(m, v12+int32(8))
				mBase = m.M
				v96 = m.ExcPending
				if v96 != 0 {
					return int32(0)
				} else {
					if v95 == int32(0) {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v106 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v105 - v106
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v109 - v106
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
						if v118 != int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v118 - int32(1)
						} else {
							v124 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v124
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v126
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							if v130 == v124 {
							} else {
								v134 = l1 + int32(48)
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4)))
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 140, 4)))
								if v141 != int32(1) {
									v146 = v140
									v147 = int32(0)
									for {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 140, 4)))
										if v150 == int32(1) {
											if v147 != 0 {
												v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v153
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4))) = v146
												v162 = v146
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v146
												v162 = v146
											}
										} else {
											v159 = F_pthread_cond_signal(m, v146+int32(4))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = int32(0)
											v162 = v147
										}
										if v146 != v139 {
											v146 = v149
											v147 = v162
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v162
								} else {
									v167 = F_pthread_cond_signal(m, v140+int32(4))
									mBase = m.M
									if v140 == v139 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = int32(0)
									} else {
										v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4))) = v171
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4))) = int32(0)
								}
							}
						}
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v182 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v181 - v182
						v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v185 - v182
						v189 = int32(0)
						v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
						v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v195 != 0 {
							v197 = v194 | int32(8)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v197)
							v199 = F__my_thread_var(m)
							mBase = m.M
							v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 64, 4)))
							if v201 != 0 {
								v203 = v199 + int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v203
								v207 = F_pthread_cond_wait(m, v203, l0+int32(108))
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
							} else {
							}
							v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							F_unlink_hash_2(m, l0, v228)
							mBase = m.M
						} else {
						}
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						if v233 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v232
							v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v236 = v235
						} else {
							v236 = int32(0)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v236
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = int64(72057594037927935)
						v240 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v240)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
						v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
						if v244 == int32(1) {
							v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v247 - int32(1)
						} else {
						}
						v251 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v251
						F_unreg_request_2(m, l0, l1, v251)
						mBase = m.M
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
						if v255 == v251 {
							v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if l1 == v258 {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
							} else {
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v262
								v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v264
								v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
								if l1 == v266 {
									v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v268
								} else {
								}
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								if v270 != l1 {
								} else {
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v272
								}
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
							v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v277
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
							v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v280 + int32(1)
						} else {
							v285 = v194 & int32(8)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v285)
						}
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
						if v290 == int32(0) {
						} else {
							F_wqueue_release_queue(m, l1+int32(44))
							mBase = m.M
						}
						v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						v307 = v305 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v307
						if v307 != 0 {
							v431 = v189
						} else {
							v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							if v309 != 0 {
								v395 = v309
								v397 = v189
								v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
								v403 = v401 + int32(4)
								v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
								if v405 == int32(0) {
									v409 = F___private_cond_signal(m, v403, int32(1))
									mBase = m.M
								} else {
									v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
									if v410 != 0 {
										v412 = v401 + int32(12)
										for {
											v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
											v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
											if v415 != v419 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v412, int32(1))
										mBase = m.M
									} else {
									}
								}
								v431 = v397
							} else {
								v431 = v189
							}
						}
					} else {
						v311 = int32(1)
						v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
						if v315 != int32(1) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v315 - int32(1)
						} else {
							v321 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v321
							v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v321
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v323
							v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							if v327 == v321 {
							} else {
								v331 = l1 + int32(48)
								v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
								v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4)))
								v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 140, 4)))
								if v338 != int32(1) {
									v343 = v337
									v344 = int32(0)
									for {
										v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4)))
										v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 140, 4)))
										if v347 == int32(1) {
											if v344 != 0 {
												v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v350
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 84, 4))) = v343
												v359 = v343
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = v343
												v359 = v343
											}
										} else {
											v356 = F_pthread_cond_signal(m, v343+int32(4))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 84, 4))) = int32(0)
											v359 = v344
										}
										if v343 != v336 {
											v343 = v346
											v344 = v359
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = v359
								} else {
									v364 = F_pthread_cond_signal(m, v337+int32(4))
									mBase = m.M
									if v337 == v336 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4))) = int32(0)
									} else {
										v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 84, 4))) = v368
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 84, 4))) = int32(0)
								}
							}
						}
						v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v379 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v378 - v379
						v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v382 - v379
						F_unreg_request_2(m, l0, l1, v379)
						mBase = m.M
						v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
						v390 = v388 - v379
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v390
						if v390 != 0 {
							v431 = v311
						} else {
							v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
							if v392 == int32(0) {
								v431 = v311
							} else {
								v395 = v392
								v397 = v311
								v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
								v403 = v401 + int32(4)
								v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
								if v405 == int32(0) {
									v409 = F___private_cond_signal(m, v403, int32(1))
									mBase = m.M
								} else {
									v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
									if v410 != 0 {
										v412 = v401 + int32(12)
										for {
											v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
											v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
											if v415 != v419 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v412, int32(1))
										mBase = m.M
									} else {
									}
								}
								v431 = v397
							}
						}
					}
					m.G0 = v12 + int32(32)
					return base.I32_extend8_s(v431)
				}
			}
		} else {
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			if v118 != int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v118 - int32(1)
			} else {
				v124 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v124
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v124
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v126
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				if v130 == v124 {
				} else {
					v134 = l1 + int32(48)
					v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
					v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4)))
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 140, 4)))
					if v141 != int32(1) {
						v146 = v140
						v147 = int32(0)
						for {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4)))
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 140, 4)))
							if v150 == int32(1) {
								if v147 != 0 {
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v153
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 84, 4))) = v146
									v162 = v146
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = v146
									v162 = v146
								}
							} else {
								v159 = F_pthread_cond_signal(m, v146+int32(4))
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 4))) = int32(0)
								v162 = v147
							}
							if v146 != v139 {
								v146 = v149
								v147 = v162
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v162
					} else {
						v167 = F_pthread_cond_signal(m, v140+int32(4))
						mBase = m.M
						if v140 == v139 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = int32(0)
						} else {
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 84, 4))) = v171
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 84, 4))) = int32(0)
					}
				}
			}
			v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v182 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v181 - v182
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4))) = v185 - v182
			v189 = int32(0)
			v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))))
			v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			if v195 != 0 {
				v197 = v194 | int32(8)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v197)
				v199 = F__my_thread_var(m)
				mBase = m.M
				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 64, 4)))
				if v201 != 0 {
					v203 = v199 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v203
					v207 = F_pthread_cond_wait(m, v203, l0+int32(108))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(0)
				} else {
				}
				v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				F_unlink_hash_2(m, l0, v228)
				mBase = m.M
			} else {
			}
			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			if v233 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 12, 4))) = v232
				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v236 = v235
			} else {
				v236 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4))) = v236
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = int64(72057594037927935)
			v240 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v240)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v240
			v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
			if v244 == int32(1) {
				v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v247 - int32(1)
			} else {
			}
			v251 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4))) = v251
			F_unreg_request_2(m, l0, l1, v251)
			mBase = m.M
			v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
			if v255 == v251 {
				v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if l1 == v258 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
				} else {
					v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v262
					v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4))) = v264
					v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
					if l1 == v266 {
						v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v268
					} else {
					}
					v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					if v270 != l1 {
					} else {
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v272
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
				v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v277
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
				v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v280 + int32(1)
			} else {
				v285 = v194 & int32(8)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 2))) = uint16(v285)
			}
			v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
			if v290 == int32(0) {
			} else {
				F_wqueue_release_queue(m, l1+int32(44))
				mBase = m.M
			}
			v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v307 = v305 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v307
			if v307 != 0 {
				v431 = v189
			} else {
				v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				if v309 != 0 {
					v395 = v309
					v397 = v189
					v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 84, 4)))
					v403 = v401 + int32(4)
					v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 4)))
					if v405 == int32(0) {
						v409 = F___private_cond_signal(m, v403, int32(1))
						mBase = m.M
					} else {
						v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
						if v410 != 0 {
							v412 = v401 + int32(12)
							for {
								v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
								v419 = base.AtomicRmwCmpxchg32(m, v412, int32(0), v415, v415+int32(1))
								if v415 != v419 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v412, int32(1))
							mBase = m.M
						} else {
						}
					}
					v431 = v397
				} else {
					v431 = v189
				}
			}
			m.G0 = v12 + int32(32)
			return base.I32_extend8_s(v431)
		}
	}
}
