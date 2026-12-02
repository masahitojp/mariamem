package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_REDO_LOGREC_FILE_ID(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999208, 0, 8)))
	if v11 < v13 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
		F_tprint(m, v16, int32(8931636), int32(0))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v118 = int32(0)
			m.G0 = v9 + int32(16)
			return v118
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
		if base.Ui32(v27) < base.Ui32(v25) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v25
			v31 = int32(27394352)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
			v35 = F_my_realloc(m, v33, v25, int32(80))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v35
				v40 = v35
				if v40 != 0 {
					v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v45 = l0 + int32(16)
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					v47 = F_translog_read_record(m, v42, int32(0), v46, v40)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
						if v47 == v49 {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
							v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v63<<(uint(int32(2))%32))), 0, 4)))
							if v67 != 0 {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1180, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v69
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v72, int32(8950648), v9)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									F_prepare_table_for_close(m, v67, v76)
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 332, 4)))
										if v80 == int32(0) {
										} else {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1444, 4)))
											if v83 != int32(1) {
											} else {
												v86 = int32(1)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 332, 4))) = v86
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1535, 1))) = uint8(v86)
												v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1534, 1))) = uint8(v86)
											}
										}
										v94 = F_maria_close(m, v67)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											if v94 != 0 {
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
												F_eprint(m, v97, int32(8645422), int32(0))
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													v118 = int32(1)
													m.G0 = v9 + int32(16)
													return v118
												}
											} else {
												v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v63<<(uint(int32(2))%32))), 0, 4))) = int32(0)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
												v112 = v111
												v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v116 = F_new_table(m, v63, v112+int32(2), v115)
												mBase = m.M
												v117 = m.ExcPending
												if v117 != 0 {
													return int32(0)
												} else {
													v118 = v116
													m.G0 = v9 + int32(16)
													return v118
												}
											}
										}
									}
								}
							} else {
								v112 = v62
								v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v116 = F_new_table(m, v63, v112+int32(2), v115)
								mBase = m.M
								v117 = m.ExcPending
								if v117 != 0 {
									return int32(0)
								} else {
									v118 = v116
									m.G0 = v9 + int32(16)
									return v118
								}
							}
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_eprint(m, v53, int32(8661284), int32(0))
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								v118 = int32(1)
								m.G0 = v9 + int32(16)
								return v118
							}
						}
					}
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
					F_eprint(m, v53, int32(8661284), int32(0))
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						v118 = int32(1)
						m.G0 = v9 + int32(16)
						return v118
					}
				}
			}
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
			v40 = v39
			if v40 != 0 {
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v45 = l0 + int32(16)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v47 = F_translog_read_record(m, v42, int32(0), v46, v40)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
					if v47 == v49 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
						v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v63<<(uint(int32(2))%32))), 0, 4)))
						if v67 != 0 {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1180, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v69
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_tprint(m, v72, int32(8950648), v9)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								F_prepare_table_for_close(m, v67, v76)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									return int32(0)
								} else {
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 332, 4)))
									if v80 == int32(0) {
									} else {
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 1444, 4)))
										if v83 != int32(1) {
										} else {
											v86 = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 332, 4))) = v86
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1535, 1))) = uint8(v86)
											v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1534, 1))) = uint8(v86)
										}
									}
									v94 = F_maria_close(m, v67)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										return int32(0)
									} else {
										if v94 != 0 {
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_eprint(m, v97, int32(8645422), int32(0))
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
												return int32(0)
											} else {
												v118 = int32(1)
												m.G0 = v9 + int32(16)
												return v118
											}
										} else {
											v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v63<<(uint(int32(2))%32))), 0, 4))) = int32(0)
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
											v112 = v111
											v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v116 = F_new_table(m, v63, v112+int32(2), v115)
											mBase = m.M
											v117 = m.ExcPending
											if v117 != 0 {
												return int32(0)
											} else {
												v118 = v116
												m.G0 = v9 + int32(16)
												return v118
											}
										}
									}
								}
							}
						} else {
							v112 = v62
							v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v116 = F_new_table(m, v63, v112+int32(2), v115)
							mBase = m.M
							v117 = m.ExcPending
							if v117 != 0 {
								return int32(0)
							} else {
								v118 = v116
								m.G0 = v9 + int32(16)
								return v118
							}
						}
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
						F_eprint(m, v53, int32(8661284), int32(0))
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							v118 = int32(1)
							m.G0 = v9 + int32(16)
							return v118
						}
					}
				}
			} else {
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_eprint(m, v53, int32(8661284), int32(0))
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					v118 = int32(1)
					m.G0 = v9 + int32(16)
					return v118
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_REDO_INDEX(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int64
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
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
	var v84 int64
	_ = v84
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v111 int64
	_ = v111
	var v114 int64
	_ = v114
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int64
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251, v251__h uint64
	_, _ = v251, v251__h
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397, v397__h uint64
	_, _ = v397, v397__h
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v566 int64
	_ = v566
	var v569 int64
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v598 int32
	_ = v598
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v636 int32
	_ = v636
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v651 int64
	_ = v651
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v682 int32
	_ = v682
	v2 = int32(0)
	v19 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v682
L2:
	;
	return int32(0)
L3:
	;
	if v19 == int32(0) {
		v682 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 336, 1))))
	if v26&int32(2) != 0 {
		v682 = v2
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v33) < base.Ui32(v31) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v31
	v37 = int32(27394352)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v41 = F_my_realloc(m, v39, v31, int32(80))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v46 = v45
	goto L6
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v41
	v46 = v41
	goto L6
L11:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v70 = int32(2)
	v71 = v69 + v70
	v74 = m.G0
	v76 = v74 + int32(-64)
	m.G0 = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1468, 4)))
	v80 = int32(1)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1196, 4)))
	v84 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))))
	v87 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(6))), 0, 1))))
	v90 = v84 | v87<<(uint(int64(32))%64)
	v91 = int32(0)
	v97 = F_pagecache_read(m, v81, v78+int32(1388), v90, v91, v91, v80, int32(4), v74+int32(-16))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L2
	} else {
		goto L21
	}
L12:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v50 = l0 + int32(16)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v52 = F_translog_read_record(m, v47, int32(0), v51, v46)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L2
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v59, int32(8661284), int32(0))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L17
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v52 == v54 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	return int32(1)
L18:
	;
	m.G0 = v76 - int32(-64)
	v682 = base.B2i32(v660 != int32(0))
	goto L1
L19:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1120, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1380, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v138-int32(4))), 0, 1))))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 8))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v137 + v142*int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v19
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1380, 4)))
	v153 = v97 + v152
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(2))), 0, 1))))
	v159 = int32(1)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-v159)), 0, 1))))
	v162 = v156<<(uint(int32(8))%32) | v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4))) = v162
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1380, 4)))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v165-int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 4))) = v169
	if v169&v159 != 0 {
		goto L30
	} else {
		goto L31
	}
L20:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1196, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 4)))
	v130 = int64(0)
	F_pagecache_unlock_by_link(m, v126, v127, int32(6), int32(3), v130, v130, int32(0))
	mBase = m.M
	v660 = v124
	goto L18
L21:
	;
	if v97 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v101 = m.G1
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(368))), 0, 4)))
	goto L25
L23:
	;
	goto L24
L24:
	;
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 3, 4))))
	v111 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(2))), 0, 1))))
	v114 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 2))))
	v118 = v108 | (v111<<(uint(int64(48))%64) | v114<<(uint(int64(32))%64))
	if v118 < v67 {
		goto L19
	} else {
		goto L27
	}
L25:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	F__ma_set_fatal_error(m, v19, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v124 = v80
	goto L20
L27:
	;
	v120 = int32(0)
	F_check_skipped_lsn(m, v19, v118, v120, v90)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v124 = v120
	goto L20
L29:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1380, 4)))
	v178 = v97 + v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4)))
	v181 = v179
	v182 = v69 + int32(7)
	v187 = v2
	goto L34
L30:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 888, 4)))
	v175 = v174
	goto L32
L31:
	;
	v175 = int32(0)
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 32, 4))) = v175
	goto L29
L33:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1196, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 48, 4)))
	v651 = int64(0)
	F_pagecache_unlock_by_link(m, v647, v648, int32(6), int32(3), v651, v651, int32(0))
	mBase = m.M
	F__ma_mark_file_crashed(m, v78)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L2
	} else {
		goto L132
	}
L34:
	;
	v198 = int32(1)
	v199 = v182 + v198
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	switch v200 - v198 {
	case 0:
		goto L49
	case 1:
		goto L48
	case 2:
		goto L47
	case 3:
		goto L46
	case 4:
		goto L45
	case 5:
		goto L44
	case 6:
		goto L43
	case 7:
		v598 = v181
		goto L36
	case 8:
		goto L41
	case 9:
		goto L40
	case 10:
		goto L38
	case 11:
		v578 = v79
		v581 = v199
		v585 = v187
		goto L37
	case 12:
		goto L39
	case 13:
		goto L42
	default:
		goto L33
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4))) = v598
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v616-int32(1))), 0, 1))) = uint8(v598)
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1380, 4)))
	v626 = int32(base.Ui32(v598) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v621-int32(2))), 0, 1))) = uint8(v626)
	if base.Ui32(v179) <= base.Ui32(v598) {
		goto L128
	} else {
		goto L129
	}
L36:
	;
	goto L35
L37:
	;
	if base.Ui32(v581) < base.Ui32(v52-v70+v71) {
		v181 = v578
		v182 = v581
		v187 = v585
		goto L34
	} else {
		goto L127
	}
L38:
	;
	v566 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 4))))
	v569 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+int32(5))), 0, 2))))
	v573 = F__ma_compact_keypage(m, v76, v566|v569<<(uint(int64(32))%64))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L2
	} else {
		goto L125
	}
L39:
	;
	v578 = v181
	v581 = v182 + int32(2)
	v585 = v187
	goto L37
L40:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 1380, 4)))
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+v558-int32(3))), 0, 1))) = uint8(v562)
	goto L39
L41:
	;
	v524 = v182 + int32(5)
	v525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 3, 2))))
	if v525 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L42:
	;
	v578 = v181
	v581 = v182 + int32(5)
	v585 = v187
	goto L37
L43:
	;
	v519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	v578 = v181 - v519
	v581 = v182 + int32(3)
	v585 = v187
	goto L37
L44:
	;
	v508 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	if v508 != 0 {
		goto L113
	} else {
		goto L114
	}
L45:
	;
	v500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	v502 = v181 - (v177 + v500)
	if v502 != 0 {
		goto L110
	} else {
		goto L111
	}
L46:
	;
	v361 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 3, 2))))
	v362 = v181 + v97
	v363 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	v364 = v362 + v363
	v365 = v181 - v177
	if v365 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L47:
	;
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	if v352 != 0 {
		goto L80
	} else {
		goto L81
	}
L48:
	;
	v206 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	if v206 < int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	v578 = v181
	v581 = v182 + int32(3)
	v585 = v205
	goto L37
L50:
	;
	v578 = v206 + v181
	v581 = v182 + int32(3)
	v585 = v187
	goto L37
L51:
	;
	v210 = v181 - v187 + v206
	if v210 == int32(0) {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	if v181 == v187 {
		goto L50
	} else {
		goto L55
	}
L54:
	;
	v213 = v97 + v187
	base.MemoryCopy(m, v213, v213-v206, v210)
	goto L50
L55:
	;
	v217 = v181 + v97
	v218 = v217 + v206
	v219 = v181 - v187
	if v219 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L50
L57:
	;
	goto L56
L58:
	;
	if base.Ui32(v219) < base.Ui32(int32(16)) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v272 = v266 & int32(3)
	if v272 != 0 {
		goto L70
	} else {
		goto L71
	}
L60:
	;
	v261 = v218
	v262 = v217
	v266 = v219
	goto L59
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v218-v217) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v261 = v218
	v262 = v217
	v266 = v219
	goto L59
L64:
	;
	goto L65
L65:
	;
	v232 = int32(16)
	v239 = v219 & int32(-16)
	v245 = v217 - v232
	v246 = v218 - v232
	v249 = v239
	goto L66
L66:
	;
	v250 = int32(0)
	base.Simd_p_fx0(m, v245, v246)
	v254 = int32(16)
	v259 = v249 - v254
	if v259 != 0 {
		v245 = v245 - v254
		v246 = v246 - v254
		v249 = v259
		goto L66
	} else {
		goto L68
	}
L67:
	;
	if v219 == v239 {
		goto L57
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v261 = v218 - v239
	v262 = v217 - v239
	v266 = v219 & int32(15)
	goto L59
L70:
	;
	v275 = v261
	v276 = v262
	v278 = v272
	goto L73
L71:
	;
	v291 = v261
	v292 = v262
	v296 = v266
	goto L72
L72:
	;
	if base.Ui32(v266-int32(1)) < base.Ui32(int32(3)) {
		goto L57
	} else {
		goto L76
	}
L73:
	;
	v283 = int32(1)
	v284 = v275 - v283
	v286 = v276 - v283
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))) = uint8(v287)
	v290 = v278 - v283
	if v290 != 0 {
		v275 = v284
		v276 = v286
		v278 = v290
		goto L73
	} else {
		goto L75
	}
L74:
	;
	v291 = v284
	v292 = v286
	v296 = v266 & int32(-4)
	goto L72
L75:
	;
	goto L74
L76:
	;
	v301 = int32(4)
	v308 = v291 - v301
	v309 = v292 - v301
	v310 = v296
	goto L77
L77:
	;
	v313 = int32(3)
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v313)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v313)), 0, 1))) = uint8(v317)
	v319 = int32(2)
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v319)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v319)), 0, 1))) = uint8(v323)
	v325 = int32(1)
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v325)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+v325)), 0, 1))) = uint8(v329)
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v331)
	v333 = int32(4)
	v338 = v310 - v333
	if v338 != 0 {
		v308 = v308 - v333
		v309 = v309 - v333
		v310 = v338
		goto L77
	} else {
		goto L79
	}
L78:
	;
	goto L57
L79:
	;
	goto L78
L80:
	;
	base.MemoryCopy(m, v97+v187, v182+int32(3), v352)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v578 = v181
	v581 = v352 + v199 + int32(2)
	v585 = v352 + v187
	goto L37
L83:
	;
	if v361 != 0 {
		goto L107
	} else {
		goto L108
	}
L84:
	;
	goto L83
L85:
	;
	if base.Ui32(v365) < base.Ui32(int32(16)) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v418 = v412 & int32(3)
	if v418 != 0 {
		goto L97
	} else {
		goto L98
	}
L87:
	;
	v407 = v364
	v408 = v362
	v412 = v365
	goto L86
L88:
	;
	goto L89
L89:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v364-v362) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v407 = v364
	v408 = v362
	v412 = v365
	goto L86
L91:
	;
	goto L92
L92:
	;
	v378 = int32(16)
	v385 = v365 & int32(-16)
	v391 = v362 - v378
	v392 = v364 - v378
	v395 = v385
	goto L93
L93:
	;
	v396 = int32(0)
	base.Simd_p_fx0(m, v391, v392)
	v400 = int32(16)
	v405 = v395 - v400
	if v405 != 0 {
		v391 = v391 - v400
		v392 = v392 - v400
		v395 = v405
		goto L93
	} else {
		goto L95
	}
L94:
	;
	if v365 == v385 {
		goto L84
	} else {
		goto L96
	}
L95:
	;
	goto L94
L96:
	;
	v407 = v364 - v385
	v408 = v362 - v385
	v412 = v365 & int32(15)
	goto L86
L97:
	;
	v421 = v407
	v422 = v408
	v424 = v418
	goto L100
L98:
	;
	v437 = v407
	v438 = v408
	v442 = v412
	goto L99
L99:
	;
	if base.Ui32(v412-int32(1)) < base.Ui32(int32(3)) {
		goto L84
	} else {
		goto L103
	}
L100:
	;
	v429 = int32(1)
	v430 = v421 - v429
	v432 = v422 - v429
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 1))) = uint8(v433)
	v436 = v424 - v429
	if v436 != 0 {
		v421 = v430
		v422 = v432
		v424 = v436
		goto L100
	} else {
		goto L102
	}
L101:
	;
	v437 = v430
	v438 = v432
	v442 = v412 & int32(-4)
	goto L99
L102:
	;
	goto L101
L103:
	;
	v447 = int32(4)
	v454 = v437 - v447
	v455 = v438 - v447
	v456 = v442
	goto L104
L104:
	;
	v459 = int32(3)
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+v459)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v459)), 0, 1))) = uint8(v463)
	v465 = int32(2)
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+v465)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v465)), 0, 1))) = uint8(v469)
	v471 = int32(1)
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+v471)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v471)), 0, 1))) = uint8(v475)
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v477)
	v479 = int32(4)
	v484 = v456 - v479
	if v484 != 0 {
		v454 = v454 - v479
		v455 = v455 - v479
		v456 = v484
		goto L104
	} else {
		goto L106
	}
L105:
	;
	goto L84
L106:
	;
	goto L105
L107:
	;
	base.MemoryCopy(m, v178, v182+int32(5), v361)
	goto L109
L108:
	;
	goto L109
L109:
	;
	v578 = v181 + v363
	v581 = v199 + v361 + int32(4)
	v585 = v187
	goto L37
L110:
	;
	base.MemoryCopy(m, v178, v500+v178, v502)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v578 = v181 - v500
	v581 = v182 + int32(3)
	v585 = v177
	goto L37
L113:
	;
	base.MemoryCopy(m, v181+v97, v182+int32(3), v508)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v578 = v181 + v508
	v581 = v199 + v508 + int32(2)
	v585 = v187
	goto L37
L116:
	;
	v578 = v181
	v581 = v524
	v585 = v187
	goto L37
L117:
	;
	goto L118
L118:
	;
	v529 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 1, 2))))
	v533 = v524
	goto L119
L119:
	;
	if v529 != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v578 = v181
	v581 = v556
	v585 = v187
	goto L37
L121:
	;
	v548 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 2))))
	v552 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533+int32(2))), 0, 2))))
	base.MemoryCopy(m, v97+v548, v97+v552, v529)
	goto L123
L122:
	;
	goto L123
L123:
	;
	v556 = v533 + int32(4)
	if base.Ui32(v556) < base.Ui32(v525+v524) {
		v533 = v556
		goto L119
	} else {
		goto L124
	}
L124:
	;
	goto L120
L125:
	;
	if v573 != 0 {
		goto L33
	} else {
		goto L126
	}
L126:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 4)))
	v578 = v577
	v581 = v182 + int32(7)
	v585 = v187
	goto L37
L127:
	;
	v598 = v578
	goto L36
L128:
	;
	v636 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 60, 1))) = uint8(v636)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 52, 4))) = int32(6)
	v644 = F_insert_dynamic(m, v19+int32(512), v74+int32(-16))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L2
	} else {
		goto L131
	}
L129:
	;
	v629 = v179 - v598
	if v629 == int32(0) {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	base.MemoryFill(m, v598+v97, int32(0), v629)
	goto L128
L131:
	;
	v660 = int32(0)
	goto L18
L132:
	;
	v660 = int32(1)
	goto L18
}
func F_exec_REDO_LOGREC_REDO_INDEX_NEW_PAGE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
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
	var v76 int32
	_ = v76
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v104 int64
	_ = v104
	var v111 int64
	_ = v111
	var v117 int32
	_ = v117
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v179 int64
	_ = v179
	var v183 int64
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	v2 = int32(0)
	v18 = F_get_MARIA_HA_from_REDO_record(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 == int32(0) {
			v269 = v2
			return v269
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 336, 1))))
			if v25&int32(2) != 0 {
				v269 = v2
				return v269
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
				if base.Ui32(v32) < base.Ui32(v30) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v30
					v36 = int32(27394352)
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
					v40 = F_my_realloc(m, v38, v30, int32(80))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v40
						v45 = v40
						if v45 != 0 {
							v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v49 = l0 + int32(16)
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v51 = F_translog_read_record(m, v46, int32(0), v50, v45)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								if v51 == v53 {
									v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
									v69 = int32(2)
									v70 = v68 + v69
									v72 = v51 - v69
									v73 = int32(0)
									v74 = m.G0
									v76 = v74 - int32(16)
									m.G0 = v76
									v80 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(6))), 0, 1))))
									v83 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(11))), 0, 1))))
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 11, 1))))
									v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10, 1))))
									v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))))
									v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 5, 4))))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 336, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 336, 4))) = v89 | int32(433)
									v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4))))
									v96 = v86 | v80<<(uint(int64(32))%64)
									v99 = v93 * (v96 + int64(1))
									v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 352, 8)))
									if v66 < v100 {
									} else {
										v104 = v83<<(uint(int64(32))%64) | v87
										if v104 != int64(0) {
											if v104 == int64(1099511627775) {
												v111 = int64(-1)
											} else {
												v111 = v104 * v93
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 264, 8))) = v111
										} else {
										}
										if v84&int32(255) == int32(0) {
										} else {
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 260, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v85<<(uint(int32(3))%32))), 0, 8))) = v96 * v93
										}
									}
									v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 8)))
									v125 = base.B2i32(base.Ui64(v99) <= base.Ui64(v124))
									if v125 == int32(0) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 8))) = v99
										v129 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1117, 1))) = uint8(v129)
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 600, 4)))
										v201 = int32(2)
										v202 = v131
										v204 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
										v210 = v202 + int32(7)
										v212 = v72 - int32(12)
										if v212 != 0 {
											base.MemoryCopy(m, v210, v68+int32(14), v212)
										} else {
										}
										v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
										v219 = v216 - v72 + int32(5)
										if v219 != 0 {
											base.MemoryFill(m, v210+v212, int32(0), v219)
										} else {
										}
										v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
										if v125 == int32(0) {
											v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
											v234 = int32(0)
											v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
											v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
											mBase = m.M
											v242 = m.ExcPending
											if v242 != 0 {
												return int32(0)
											} else {
												v246 = base.B2i32(v241 != int32(0))
												v247 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
												v253 = F_insert_dynamic(m, v18+int32(512), v76)
												mBase = m.M
												v254 = m.ExcPending
												if v254 != 0 {
													return int32(0)
												} else {
													v258 = v246
													m.G0 = v76 + int32(16)
													v269 = base.B2i32(v258 != int32(0))
													return v269
												}
											}
										} else {
											v246 = v204
											v247 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
											v253 = F_insert_dynamic(m, v18+int32(512), v76)
											mBase = m.M
											v254 = m.ExcPending
											if v254 != 0 {
												return int32(0)
											} else {
												v258 = v246
												m.G0 = v76 + int32(16)
												v269 = base.B2i32(v258 != int32(0))
												return v269
											}
										}
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
										v136 = int32(0)
										v140 = F_pagecache_read(m, v133, v88+int32(1388), v96, v136, v136, int32(1), int32(4), v76)
										mBase = m.M
										v141 = m.ExcPending
										if v141 != 0 {
											return int32(0)
										} else {
											if v140 == int32(0) {
												v144 = m.G1
												v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
												v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
												if v148 == int32(175) {
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
													v201 = v73
													v202 = v200
													v204 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
													v210 = v202 + int32(7)
													v212 = v72 - int32(12)
													if v212 != 0 {
														base.MemoryCopy(m, v210, v68+int32(14), v212)
													} else {
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
													v219 = v216 - v72 + int32(5)
													if v219 != 0 {
														base.MemoryFill(m, v210+v212, int32(0), v219)
													} else {
													}
													v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
													if v125 == int32(0) {
														v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
														v234 = int32(0)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
														v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
														mBase = m.M
														v242 = m.ExcPending
														if v242 != 0 {
															return int32(0)
														} else {
															v246 = base.B2i32(v241 != int32(0))
															v247 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
															v253 = F_insert_dynamic(m, v18+int32(512), v76)
															mBase = m.M
															v254 = m.ExcPending
															if v254 != 0 {
																return int32(0)
															} else {
																v258 = v246
																m.G0 = v76 + int32(16)
																v269 = base.B2i32(v258 != int32(0))
																return v269
															}
														}
													} else {
														v246 = v204
														v247 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
														v253 = F_insert_dynamic(m, v18+int32(512), v76)
														mBase = m.M
														v254 = m.ExcPending
														if v254 != 0 {
															return int32(0)
														} else {
															v258 = v246
															m.G0 = v76 + int32(16)
															v269 = base.B2i32(v258 != int32(0))
															return v269
														}
													}
												} else {
													v151 = m.G1
													v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(368))), 0, 4)))
													v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
													if v155 == int32(176) {
														v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
														v201 = v73
														v202 = v200
														v204 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
														v210 = v202 + int32(7)
														v212 = v72 - int32(12)
														if v212 != 0 {
															base.MemoryCopy(m, v210, v68+int32(14), v212)
														} else {
														}
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
														v219 = v216 - v72 + int32(5)
														if v219 != 0 {
															base.MemoryFill(m, v210+v212, int32(0), v219)
														} else {
														}
														v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
														if v125 == int32(0) {
															v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
															v234 = int32(0)
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
															v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
															mBase = m.M
															v242 = m.ExcPending
															if v242 != 0 {
																return int32(0)
															} else {
																v246 = base.B2i32(v241 != int32(0))
																v247 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
																v253 = F_insert_dynamic(m, v18+int32(512), v76)
																mBase = m.M
																v254 = m.ExcPending
																if v254 != 0 {
																	return int32(0)
																} else {
																	v258 = v246
																	m.G0 = v76 + int32(16)
																	v269 = base.B2i32(v258 != int32(0))
																	return v269
																}
															}
														} else {
															v246 = v204
															v247 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
															v253 = F_insert_dynamic(m, v18+int32(512), v76)
															mBase = m.M
															v254 = m.ExcPending
															if v254 != 0 {
																return int32(0)
															} else {
																v258 = v246
																m.G0 = v76 + int32(16)
																v269 = base.B2i32(v258 != int32(0))
																return v269
															}
														}
													} else {
														v158 = m.G1
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(368))), 0, 4)))
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
														if v162 == int32(192) {
															v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
															v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
															v201 = v73
															v202 = v200
															v204 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
															v210 = v202 + int32(7)
															v212 = v72 - int32(12)
															if v212 != 0 {
																base.MemoryCopy(m, v210, v68+int32(14), v212)
															} else {
															}
															v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
															v219 = v216 - v72 + int32(5)
															if v219 != 0 {
																base.MemoryFill(m, v210+v212, int32(0), v219)
															} else {
															}
															v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
															if v125 == int32(0) {
																v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
																v234 = int32(0)
																v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
																v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
																mBase = m.M
																v242 = m.ExcPending
																if v242 != 0 {
																	return int32(0)
																} else {
																	v246 = base.B2i32(v241 != int32(0))
																	v247 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
																	v253 = F_insert_dynamic(m, v18+int32(512), v76)
																	mBase = m.M
																	v254 = m.ExcPending
																	if v254 != 0 {
																		return int32(0)
																	} else {
																		v258 = v246
																		m.G0 = v76 + int32(16)
																		v269 = base.B2i32(v258 != int32(0))
																		return v269
																	}
																}
															} else {
																v246 = v204
																v247 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
																v253 = F_insert_dynamic(m, v18+int32(512), v76)
																mBase = m.M
																v254 = m.ExcPending
																if v254 != 0 {
																	return int32(0)
																} else {
																	v258 = v246
																	m.G0 = v76 + int32(16)
																	v269 = base.B2i32(v258 != int32(0))
																	return v269
																}
															}
														} else {
															v165 = m.G1
															v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(368))), 0, 4)))
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
															F__ma_set_fatal_error(m, v18, v169)
															mBase = m.M
															v171 = m.ExcPending
															if v171 != 0 {
																return int32(0)
															} else {
																v189 = int32(1)
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
																v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
																v195 = int64(0)
																F_pagecache_unlock_by_link(m, v191, v192, int32(6), int32(3), v195, v195, int32(0))
																mBase = m.M
																v258 = v189
																m.G0 = v76 + int32(16)
																v269 = base.B2i32(v258 != int32(0))
																return v269
															}
														}
													}
												}
											} else {
												v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 3, 4))))
												v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(2))), 0, 1))))
												v179 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
												v183 = v173 | (v176<<(uint(int64(48))%64) | v179<<(uint(int64(32))%64))
												if v183 < v66 {
													v201 = v73
													v202 = v140
													v204 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
													v210 = v202 + int32(7)
													v212 = v72 - int32(12)
													if v212 != 0 {
														base.MemoryCopy(m, v210, v68+int32(14), v212)
													} else {
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
													v219 = v216 - v72 + int32(5)
													if v219 != 0 {
														base.MemoryFill(m, v210+v212, int32(0), v219)
													} else {
													}
													v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
													if v125 == int32(0) {
														v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
														v234 = int32(0)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
														v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
														mBase = m.M
														v242 = m.ExcPending
														if v242 != 0 {
															return int32(0)
														} else {
															v246 = base.B2i32(v241 != int32(0))
															v247 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
															v253 = F_insert_dynamic(m, v18+int32(512), v76)
															mBase = m.M
															v254 = m.ExcPending
															if v254 != 0 {
																return int32(0)
															} else {
																v258 = v246
																m.G0 = v76 + int32(16)
																v269 = base.B2i32(v258 != int32(0))
																return v269
															}
														}
													} else {
														v246 = v204
														v247 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
														v253 = F_insert_dynamic(m, v18+int32(512), v76)
														mBase = m.M
														v254 = m.ExcPending
														if v254 != 0 {
															return int32(0)
														} else {
															v258 = v246
															m.G0 = v76 + int32(16)
															v269 = base.B2i32(v258 != int32(0))
															return v269
														}
													}
												} else {
													v185 = int32(0)
													F_check_skipped_lsn(m, v18, v183, v185, v96)
													mBase = m.M
													v188 = m.ExcPending
													if v188 != 0 {
														return int32(0)
													} else {
														v189 = v185
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
														v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
														v195 = int64(0)
														F_pagecache_unlock_by_link(m, v191, v192, int32(6), int32(3), v195, v195, int32(0))
														mBase = m.M
														v258 = v189
														m.G0 = v76 + int32(16)
														v269 = base.B2i32(v258 != int32(0))
														return v269
													}
												}
											}
										}
									}
								} else {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_eprint(m, v58, int32(8661284), int32(0))
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return int32(0)
									} else {
										return int32(1)
									}
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_eprint(m, v58, int32(8661284), int32(0))
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								return int32(1)
							}
						}
					}
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
					v45 = v44
					if v45 != 0 {
						v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v49 = l0 + int32(16)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v51 = F_translog_read_record(m, v46, int32(0), v50, v45)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							if v51 == v53 {
								v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394424, 0, 8)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
								v69 = int32(2)
								v70 = v68 + v69
								v72 = v51 - v69
								v73 = int32(0)
								v74 = m.G0
								v76 = v74 - int32(16)
								m.G0 = v76
								v80 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(6))), 0, 1))))
								v83 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(11))), 0, 1))))
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 11, 1))))
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10, 1))))
								v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))))
								v87 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 5, 4))))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 336, 4))) = v89 | int32(433)
								v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4))))
								v96 = v86 | v80<<(uint(int64(32))%64)
								v99 = v93 * (v96 + int64(1))
								v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 352, 8)))
								if v66 < v100 {
								} else {
									v104 = v83<<(uint(int64(32))%64) | v87
									if v104 != int64(0) {
										if v104 == int64(1099511627775) {
											v111 = int64(-1)
										} else {
											v111 = v104 * v93
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 264, 8))) = v111
									} else {
									}
									if v84&int32(255) == int32(0) {
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 260, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v85<<(uint(int32(3))%32))), 0, 8))) = v96 * v93
									}
								}
								v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 8)))
								v125 = base.B2i32(base.Ui64(v99) <= base.Ui64(v124))
								if v125 == int32(0) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 8))) = v99
									v129 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1117, 1))) = uint8(v129)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 600, 4)))
									v201 = int32(2)
									v202 = v131
									v204 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
									v210 = v202 + int32(7)
									v212 = v72 - int32(12)
									if v212 != 0 {
										base.MemoryCopy(m, v210, v68+int32(14), v212)
									} else {
									}
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
									v219 = v216 - v72 + int32(5)
									if v219 != 0 {
										base.MemoryFill(m, v210+v212, int32(0), v219)
									} else {
									}
									v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
									if v125 == int32(0) {
										v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
										v234 = int32(0)
										v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
										v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
										mBase = m.M
										v242 = m.ExcPending
										if v242 != 0 {
											return int32(0)
										} else {
											v246 = base.B2i32(v241 != int32(0))
											v247 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
											v253 = F_insert_dynamic(m, v18+int32(512), v76)
											mBase = m.M
											v254 = m.ExcPending
											if v254 != 0 {
												return int32(0)
											} else {
												v258 = v246
												m.G0 = v76 + int32(16)
												v269 = base.B2i32(v258 != int32(0))
												return v269
											}
										}
									} else {
										v246 = v204
										v247 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
										v253 = F_insert_dynamic(m, v18+int32(512), v76)
										mBase = m.M
										v254 = m.ExcPending
										if v254 != 0 {
											return int32(0)
										} else {
											v258 = v246
											m.G0 = v76 + int32(16)
											v269 = base.B2i32(v258 != int32(0))
											return v269
										}
									}
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
									v136 = int32(0)
									v140 = F_pagecache_read(m, v133, v88+int32(1388), v96, v136, v136, int32(1), int32(4), v76)
									mBase = m.M
									v141 = m.ExcPending
									if v141 != 0 {
										return int32(0)
									} else {
										if v140 == int32(0) {
											v144 = m.G1
											v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(368))), 0, 4)))
											v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
											if v148 == int32(175) {
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
												v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
												v201 = v73
												v202 = v200
												v204 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
												v210 = v202 + int32(7)
												v212 = v72 - int32(12)
												if v212 != 0 {
													base.MemoryCopy(m, v210, v68+int32(14), v212)
												} else {
												}
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
												v219 = v216 - v72 + int32(5)
												if v219 != 0 {
													base.MemoryFill(m, v210+v212, int32(0), v219)
												} else {
												}
												v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
												if v125 == int32(0) {
													v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
													v234 = int32(0)
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
													v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
													mBase = m.M
													v242 = m.ExcPending
													if v242 != 0 {
														return int32(0)
													} else {
														v246 = base.B2i32(v241 != int32(0))
														v247 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
														v253 = F_insert_dynamic(m, v18+int32(512), v76)
														mBase = m.M
														v254 = m.ExcPending
														if v254 != 0 {
															return int32(0)
														} else {
															v258 = v246
															m.G0 = v76 + int32(16)
															v269 = base.B2i32(v258 != int32(0))
															return v269
														}
													}
												} else {
													v246 = v204
													v247 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
													v253 = F_insert_dynamic(m, v18+int32(512), v76)
													mBase = m.M
													v254 = m.ExcPending
													if v254 != 0 {
														return int32(0)
													} else {
														v258 = v246
														m.G0 = v76 + int32(16)
														v269 = base.B2i32(v258 != int32(0))
														return v269
													}
												}
											} else {
												v151 = m.G1
												v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(368))), 0, 4)))
												v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
												if v155 == int32(176) {
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
													v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
													v201 = v73
													v202 = v200
													v204 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
													v210 = v202 + int32(7)
													v212 = v72 - int32(12)
													if v212 != 0 {
														base.MemoryCopy(m, v210, v68+int32(14), v212)
													} else {
													}
													v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
													v219 = v216 - v72 + int32(5)
													if v219 != 0 {
														base.MemoryFill(m, v210+v212, int32(0), v219)
													} else {
													}
													v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
													if v125 == int32(0) {
														v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
														v234 = int32(0)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
														v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
														mBase = m.M
														v242 = m.ExcPending
														if v242 != 0 {
															return int32(0)
														} else {
															v246 = base.B2i32(v241 != int32(0))
															v247 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
															v253 = F_insert_dynamic(m, v18+int32(512), v76)
															mBase = m.M
															v254 = m.ExcPending
															if v254 != 0 {
																return int32(0)
															} else {
																v258 = v246
																m.G0 = v76 + int32(16)
																v269 = base.B2i32(v258 != int32(0))
																return v269
															}
														}
													} else {
														v246 = v204
														v247 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
														v253 = F_insert_dynamic(m, v18+int32(512), v76)
														mBase = m.M
														v254 = m.ExcPending
														if v254 != 0 {
															return int32(0)
														} else {
															v258 = v246
															m.G0 = v76 + int32(16)
															v269 = base.B2i32(v258 != int32(0))
															return v269
														}
													}
												} else {
													v158 = m.G1
													v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(368))), 0, 4)))
													v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
													if v162 == int32(192) {
														v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
														v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 24, 4)))
														v201 = v73
														v202 = v200
														v204 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
														v210 = v202 + int32(7)
														v212 = v72 - int32(12)
														if v212 != 0 {
															base.MemoryCopy(m, v210, v68+int32(14), v212)
														} else {
														}
														v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
														v219 = v216 - v72 + int32(5)
														if v219 != 0 {
															base.MemoryFill(m, v210+v212, int32(0), v219)
														} else {
														}
														v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
														if v125 == int32(0) {
															v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
															v234 = int32(0)
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
															v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
															mBase = m.M
															v242 = m.ExcPending
															if v242 != 0 {
																return int32(0)
															} else {
																v246 = base.B2i32(v241 != int32(0))
																v247 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
																v253 = F_insert_dynamic(m, v18+int32(512), v76)
																mBase = m.M
																v254 = m.ExcPending
																if v254 != 0 {
																	return int32(0)
																} else {
																	v258 = v246
																	m.G0 = v76 + int32(16)
																	v269 = base.B2i32(v258 != int32(0))
																	return v269
																}
															}
														} else {
															v246 = v204
															v247 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
															v253 = F_insert_dynamic(m, v18+int32(512), v76)
															mBase = m.M
															v254 = m.ExcPending
															if v254 != 0 {
																return int32(0)
															} else {
																v258 = v246
																m.G0 = v76 + int32(16)
																v269 = base.B2i32(v258 != int32(0))
																return v269
															}
														}
													} else {
														v165 = m.G1
														v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(368))), 0, 4)))
														v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
														F__ma_set_fatal_error(m, v18, v169)
														mBase = m.M
														v171 = m.ExcPending
														if v171 != 0 {
															return int32(0)
														} else {
															v189 = int32(1)
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
															v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
															v195 = int64(0)
															F_pagecache_unlock_by_link(m, v191, v192, int32(6), int32(3), v195, v195, int32(0))
															mBase = m.M
															v258 = v189
															m.G0 = v76 + int32(16)
															v269 = base.B2i32(v258 != int32(0))
															return v269
														}
													}
												}
											}
										} else {
											v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 3, 4))))
											v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140+int32(2))), 0, 1))))
											v179 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 2))))
											v183 = v173 | (v176<<(uint(int64(48))%64) | v179<<(uint(int64(32))%64))
											if v183 < v66 {
												v201 = v73
												v202 = v140
												v204 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 3, 4))) = v204
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v204
												v210 = v202 + int32(7)
												v212 = v72 - int32(12)
												if v212 != 0 {
													base.MemoryCopy(m, v210, v68+int32(14), v212)
												} else {
												}
												v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1468, 4)))
												v219 = v216 - v72 + int32(5)
												if v219 != 0 {
													base.MemoryFill(m, v210+v212, int32(0), v219)
												} else {
												}
												v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1464, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+v223-int32(4))), 0, 4))) = int32(-1)
												if v125 == int32(0) {
													v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
													v234 = int32(0)
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 72, 4)))
													v241 = F_pagecache_write_part(m, v231, v88+int32(1388), v96, v234, v202, int32(1), int32(4), v201, v234, v76, int64(0), v234, v240)
													mBase = m.M
													v242 = m.ExcPending
													if v242 != 0 {
														return int32(0)
													} else {
														v246 = base.B2i32(v241 != int32(0))
														v247 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
														v253 = F_insert_dynamic(m, v18+int32(512), v76)
														mBase = m.M
														v254 = m.ExcPending
														if v254 != 0 {
															return int32(0)
														} else {
															v258 = v246
															m.G0 = v76 + int32(16)
															v269 = base.B2i32(v258 != int32(0))
															return v269
														}
													}
												} else {
													v246 = v204
													v247 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v247)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = int32(6)
													v253 = F_insert_dynamic(m, v18+int32(512), v76)
													mBase = m.M
													v254 = m.ExcPending
													if v254 != 0 {
														return int32(0)
													} else {
														v258 = v246
														m.G0 = v76 + int32(16)
														v269 = base.B2i32(v258 != int32(0))
														return v269
													}
												}
											} else {
												v185 = int32(0)
												F_check_skipped_lsn(m, v18, v183, v185, v96)
												mBase = m.M
												v188 = m.ExcPending
												if v188 != 0 {
													return int32(0)
												} else {
													v189 = v185
													v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1196, 4)))
													v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
													v195 = int64(0)
													F_pagecache_unlock_by_link(m, v191, v192, int32(6), int32(3), v195, v195, int32(0))
													mBase = m.M
													v258 = v189
													m.G0 = v76 + int32(16)
													v269 = base.B2i32(v258 != int32(0))
													return v269
												}
											}
										}
									}
								}
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_eprint(m, v58, int32(8661284), int32(0))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									return int32(1)
								}
							}
						}
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
						F_eprint(m, v58, int32(8661284), int32(0))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							return int32(1)
						}
					}
				}
			}
		}
	}
}
func F_exec_REDO_LOGREC_UNDO_BULK_INSERT(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394304, 0, 4)))
	v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
	v9 = v5 + v6<<(uint(int32(5))%32)
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
	if v10 == int64(0) {
	} else {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v13
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
		if v15 != int64(0) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = v13
		}
	}
	return int32(0)
}
