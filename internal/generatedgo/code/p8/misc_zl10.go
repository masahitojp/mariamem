package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL10free_shareP13st_tina_share(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v34 int32
	_ = v34
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v11 = F___pthread_mutex_lock(m, int32(27748200))
	mBase = m.M
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4)))
	v14 = v12 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 520, 4))) = v14
	if v14 == v2 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
		if v18 == int32(-1) {
			v57 = int32(0)
			v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))))
			if v58 == int32(1) {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
				v63 = F_my_close(m, v61, int32(0))
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v65 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))) = uint8(v65)
					if v63 != 0 {
						v68 = int32(1)
					} else {
						v68 = v57
					}
					v69 = v68
					v72 = F_my_hash_delete(m, int32(27748228), l0)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v76 = int32(18966456)
						v77 = F___pthread_mutex_lock(m, v76)
						mBase = m.M
						v78 = int32(18997688)
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
						v81 = F_list_delete(m, v80, l0+int32(564))
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v81
						v84 = F___pthread_mutex_unlock(m, v76)
						mBase = m.M
						v87 = F_pthread_mutex_destroy(m, l0+int32(576))
						mBase = m.M
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(536))), 0, 4)))
						F_my_free(m, l0)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							v98 = v69
							v102 = F___pthread_mutex_unlock(m, int32(27748200))
							mBase = m.M
							m.G0 = v8 + int32(48)
							return v98
						}
					}
				}
			} else {
				v69 = v57
				v72 = F_my_hash_delete(m, int32(27748228), l0)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v76 = int32(18966456)
					v77 = F___pthread_mutex_lock(m, v76)
					mBase = m.M
					v78 = int32(18997688)
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
					v81 = F_list_delete(m, v80, l0+int32(564))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v81
					v84 = F___pthread_mutex_unlock(m, v76)
					mBase = m.M
					v87 = F_pthread_mutex_destroy(m, l0+int32(576))
					mBase = m.M
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(536))), 0, 4)))
					F_my_free(m, l0)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
						return int32(0)
					} else {
						v98 = v69
						v102 = F___pthread_mutex_unlock(m, int32(27748200))
						mBase = m.M
						m.G0 = v8 + int32(48)
						return v98
					}
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 1))))
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10, 8))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 2, 8))) = v23
			v27 = int32(510)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v27)
			v29, v29__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(18), v29, v29__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 34, 1))) = uint8(v22)
			v34 = int32(0)
			v36 = F_my_seek(m, v18, v24, v34, v34)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				v42 = F_my_write(m, v18, v8, int32(35), int32(0))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v42 == int32(35) {
						v47 = F_my_sync(m, v18, int32(16))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
							v51 = F_my_close(m, v49, int32(0))
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								return int32(0)
							} else {
								v57 = base.B2i32(v51 != int32(0))
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))))
								if v58 == int32(1) {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
									v63 = F_my_close(m, v61, int32(0))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										v65 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))) = uint8(v65)
										if v63 != 0 {
											v68 = int32(1)
										} else {
											v68 = v57
										}
										v69 = v68
										v72 = F_my_hash_delete(m, int32(27748228), l0)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											return int32(0)
										} else {
											v76 = int32(18966456)
											v77 = F___pthread_mutex_lock(m, v76)
											mBase = m.M
											v78 = int32(18997688)
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
											v81 = F_list_delete(m, v80, l0+int32(564))
											mBase = m.M
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v81
											v84 = F___pthread_mutex_unlock(m, v76)
											mBase = m.M
											v87 = F_pthread_mutex_destroy(m, l0+int32(576))
											mBase = m.M
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(536))), 0, 4)))
											F_my_free(m, l0)
											mBase = m.M
											v97 = m.ExcPending
											if v97 != 0 {
												return int32(0)
											} else {
												v98 = v69
												v102 = F___pthread_mutex_unlock(m, int32(27748200))
												mBase = m.M
												m.G0 = v8 + int32(48)
												return v98
											}
										}
									}
								} else {
									v69 = v57
									v72 = F_my_hash_delete(m, int32(27748228), l0)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v76 = int32(18966456)
										v77 = F___pthread_mutex_lock(m, v76)
										mBase = m.M
										v78 = int32(18997688)
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
										v81 = F_list_delete(m, v80, l0+int32(564))
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v81
										v84 = F___pthread_mutex_unlock(m, v76)
										mBase = m.M
										v87 = F_pthread_mutex_destroy(m, l0+int32(576))
										mBase = m.M
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(536))), 0, 4)))
										F_my_free(m, l0)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v98 = v69
											v102 = F___pthread_mutex_unlock(m, int32(27748200))
											mBase = m.M
											m.G0 = v8 + int32(48)
											return v98
										}
									}
								}
							}
						}
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
						v51 = F_my_close(m, v49, int32(0))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v57 = base.B2i32(v51 != int32(0))
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))))
							if v58 == int32(1) {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
								v63 = F_my_close(m, v61, int32(0))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v65 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 681, 1))) = uint8(v65)
									if v63 != 0 {
										v68 = int32(1)
									} else {
										v68 = v57
									}
									v69 = v68
									v72 = F_my_hash_delete(m, int32(27748228), l0)
									mBase = m.M
									v73 = m.ExcPending
									if v73 != 0 {
										return int32(0)
									} else {
										v76 = int32(18966456)
										v77 = F___pthread_mutex_lock(m, v76)
										mBase = m.M
										v78 = int32(18997688)
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
										v81 = F_list_delete(m, v80, l0+int32(564))
										mBase = m.M
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v81
										v84 = F___pthread_mutex_unlock(m, v76)
										mBase = m.M
										v87 = F_pthread_mutex_destroy(m, l0+int32(576))
										mBase = m.M
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(536))), 0, 4)))
										F_my_free(m, l0)
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											v98 = v69
											v102 = F___pthread_mutex_unlock(m, int32(27748200))
											mBase = m.M
											m.G0 = v8 + int32(48)
											return v98
										}
									}
								}
							} else {
								v69 = v57
								v72 = F_my_hash_delete(m, int32(27748228), l0)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									v76 = int32(18966456)
									v77 = F___pthread_mutex_lock(m, v76)
									mBase = m.M
									v78 = int32(18997688)
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4)))
									v81 = F_list_delete(m, v80, l0+int32(564))
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997688, 0, 4))) = v81
									v84 = F___pthread_mutex_unlock(m, v76)
									mBase = m.M
									v87 = F_pthread_mutex_destroy(m, l0+int32(576))
									mBase = m.M
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(536))), 0, 4)))
									F_my_free(m, l0)
									mBase = m.M
									v97 = m.ExcPending
									if v97 != 0 {
										return int32(0)
									} else {
										v98 = v69
										v102 = F___pthread_mutex_unlock(m, int32(27748200))
										mBase = m.M
										m.G0 = v8 + int32(48)
										return v98
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v98 = v2
		v102 = F___pthread_mutex_unlock(m, int32(27748200))
		mBase = m.M
		m.G0 = v8 + int32(48)
		return v98
	}
}
func F__ZL10print_joinP3THDyP6StringP4ListI10TABLE_LISTE15enum_query_type(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v325 int32
	_ = v325
	var v347 int32
	_ = v347
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int64
	_ = v380
	var v384 int32
	_ = v384
	var v387 int64
	_ = v387
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int64
	_ = v406
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return
L2:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v161 = v135 << (uint(int32(2)) % 32)
	v162 = F_alloc_root(m, v159, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L48
	} else {
		goto L50
	}
L3:
	;
	v22 = l4 & int32(512)
	if l1 == int64(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	v157 = F__ZN6String6appendEPKcm(m, l2, int32(8578322), int32(4))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L48
	} else {
		goto L49
	}
L6:
	;
	if v135 != 0 {
		goto L2
	} else {
		goto L47
	}
L7:
	;
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v64 = l1 ^ int64(-1)
	if v22 != 0 {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	v31 = v19
	v33 = v6
	goto L13
L11:
	;
	goto L12
L12:
	;
	v48 = v20
	v49 = v19
	v51 = v6
	goto L16
L13:
	;
	v40 = v33 + int32(1)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v42 != 0 {
		v31 = v41
		v33 = v40
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v135 = v40
	goto L6
L15:
	;
	goto L14
L16:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 734, 1))))
	v60 = v51 + (v57 ^ int32(1))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v62 != 0 {
		v48 = v62
		v49 = v61
		v51 = v60
		goto L16
	} else {
		goto L18
	}
L17:
	;
	v135 = v60
	goto L6
L18:
	;
	goto L17
L19:
	;
	v70 = v20
	v71 = v19
	v73 = v6
	goto L22
L20:
	;
	goto L21
L21:
	;
	v100 = v20
	v101 = v19
	v103 = v6
	goto L34
L22:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 148, 4)))
	if v79 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v135 = v92
	goto L6
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	if v94 != 0 {
		v70 = v94
		v71 = v93
		v73 = v92
		goto L22
	} else {
		goto L33
	}
L25:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 440, 8)))
	if v80&l1 != int64(0) {
		v92 = v73
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 600, 4)))
	if v84 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L27
L29:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 8)))
	if v85&v64 == int64(0) {
		v92 = v73
		goto L24
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v92 = v73 + int32(1)
	goto L24
L32:
	;
	goto L31
L33:
	;
	goto L23
L34:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 734, 1))))
	if v109 != 0 {
		v124 = v103
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v135 = v124
	goto L6
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	if v126 != 0 {
		v100 = v126
		v101 = v125
		v103 = v124
		goto L34
	} else {
		goto L46
	}
L37:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 148, 4)))
	if v110 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 440, 8)))
	if v111&l1 != int64(0) {
		v124 = v103
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 600, 4)))
	if v115 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 8)))
	if v116&v64 == int64(0) {
		v124 = v103
		goto L36
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v124 = v103 + int32(1)
	goto L36
L45:
	;
	goto L44
L46:
	;
	goto L35
L47:
	;
	goto L5
L48:
	;
	return
L49:
	;
	goto L1
L50:
	;
	if v162 == int32(0) {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v166 = v162 + v161
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v168 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 72, 8)))
	if v297 == int64(0) {
		goto L98
	} else {
		goto L99
	}
L53:
	;
	v172 = v166 - int32(4)
	if l1 == int64(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if v22 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	v218 = l1 ^ int64(-1)
	if v22 != 0 {
		goto L69
	} else {
		goto L70
	}
L57:
	;
	v180 = v168
	v181 = v167
	v182 = v172
	goto L60
L58:
	;
	goto L59
L59:
	;
	v199 = v168
	v200 = v167
	v201 = v172
	goto L63
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v180
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	if v193 != 0 {
		v180 = v193
		v181 = v192
		v182 = v182 - int32(4)
		goto L60
	} else {
		goto L62
	}
L62:
	;
	goto L52
L63:
	;
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 734, 1))))
	if v208 != int32(1) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L52
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v199
	v214 = v201 - int32(4)
	goto L67
L66:
	;
	v214 = v201
	goto L67
L67:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if v216 != 0 {
		v199 = v216
		v200 = v215
		v201 = v214
		goto L63
	} else {
		goto L68
	}
L68:
	;
	goto L64
L69:
	;
	v224 = v168
	v225 = v167
	v226 = v172
	goto L72
L70:
	;
	goto L71
L71:
	;
	v255 = v168
	v256 = v167
	v257 = v172
	goto L84
L72:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 148, 4)))
	if v233 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if v249 != 0 {
		v224 = v249
		v225 = v248
		v226 = v247
		goto L72
	} else {
		goto L83
	}
L75:
	;
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 440, 8)))
	if v234&l1 != int64(0) {
		v247 = v226
		goto L74
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 600, 4)))
	if v238 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L77
L79:
	;
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 16, 8)))
	if v239&v218 == int64(0) {
		v247 = v226
		goto L74
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4))) = v224
	v247 = v226 - int32(4)
	goto L74
L82:
	;
	goto L81
L83:
	;
	goto L52
L84:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 734, 1))))
	if v264 != 0 {
		v279 = v257
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L52
L86:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
	if v281 != 0 {
		v255 = v281
		v256 = v280
		v257 = v279
		goto L84
	} else {
		goto L96
	}
L87:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 148, 4)))
	if v265 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 440, 8)))
	if v266&l1 != int64(0) {
		v279 = v257
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 600, 4)))
	if v270 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L90
L92:
	;
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 8)))
	if v271&v218 == int64(0) {
		v279 = v257
		goto L86
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = v255
	v279 = v257 - int32(4)
	goto L86
L95:
	;
	goto L94
L96:
	;
	goto L85
L97:
	;
	F__ZN10TABLE_LIST5printEP3THDyP6String15enum_query_type(m, v347, l0, l1, l2, l4)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L48
	} else {
		goto L107
	}
L98:
	;
	v347 = v296
	goto L97
L99:
	;
	if v161 == int32(0) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v308 = int32(0)
	goto L101
L101:
	;
	v317 = v308 + v162
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 72, 8)))
	if v319 == int64(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L98
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v318
	v347 = v318
	goto L97
L104:
	;
	goto L105
L105:
	;
	v325 = v308 + int32(4)
	if v161 != v325 {
		v308 = v325
		goto L101
	} else {
		goto L106
	}
L106:
	;
	goto L102
L107:
	;
	v358 = v162 + int32(4)
	if base.Ui32(v166) <= base.Ui32(v358) {
		goto L1
	} else {
		goto L108
	}
L108:
	;
	v368 = v358
	goto L109
L109:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if l1 == int64(0) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	goto L1
L111:
	;
	v441 = v368 + int32(4)
	if base.Ui32(v441) < base.Ui32(v166) {
		v368 = v441
		goto L109
	} else {
		goto L139
	}
L112:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 568, 1))))
	if v392&int32(3) != 0 {
		goto L121
	} else {
		goto L122
	}
L113:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 148, 4)))
	if v379 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 440, 8)))
	if v380&l1 != int64(0) {
		goto L111
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 600, 4)))
	if v384 == int32(0) {
		goto L112
	} else {
		goto L118
	}
L117:
	;
	goto L116
L118:
	;
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 16, 8)))
	if v387&(l1^int64(-1)) == int64(0) {
		goto L111
	} else {
		goto L119
	}
L119:
	;
	goto L112
L120:
	;
	F__ZN10TABLE_LIST5printEP3THDyP6String15enum_query_type(m, v376, l0, l1, l2, l4)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L48
	} else {
		goto L134
	}
L121:
	;
	v397 = F__ZN6String6appendEPKcm(m, l2, int32(8920141), int32(11))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L48
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 577, 1))))
	if v399 == int32(1) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L120
L125:
	;
	v404 = F__ZN6String6appendEPKcm(m, l2, int32(8920125), int32(15))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L48
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 72, 8)))
	if v406 != int64(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L120
L129:
	;
	v411 = F__ZN6String6appendEPKcm(m, l2, int32(8920153), int32(11))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L48
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v415 = F__ZN6String6appendEPKcm(m, l2, int32(8920158), int32(6))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L48
	} else {
		goto L133
	}
L132:
	;
	goto L120
L133:
	;
	goto L120
L134:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 56, 4)))
	if v419 == int32(0) {
		goto L111
	} else {
		goto L135
	}
L135:
	;
	v424 = F__ZN6String6appendEPKcm(m, l2, int32(8895592), int32(4))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L48
	} else {
		goto L136
	}
L136:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 56, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 296, 4)))
	m.T0[v428].(func(*base.Module, int32, int32, int32))(m, v426, l2, l4)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L48
	} else {
		goto L137
	}
L137:
	;
	v431 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))) = uint8(v431)
	v436 = F__ZN6String6appendEPKcm(m, l2, v17+int32(15), int32(1))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L48
	} else {
		goto L138
	}
L138:
	;
	goto L111
L139:
	;
	goto L110
}
func F__ZL10spike_peerP6st_vioPcPtm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v7 = F_snprintf(m, l1, l3, int32(8818319), int32(0))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v11)
		return v11
	}
}
