package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	if v4 == int32(0) {
		v7 = m.G1
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(368))), 0, 4)))
		v11 = int32(133)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v11
		v19 = v11
		return v19
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v15 = F_mi_delete(m, v14, l1)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = v15
			return v19
		}
	}
}
func F__ZN12ha_myisammrg10store_lockEP3THDPP16st_thr_lock_data13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = F___pthread_mutex_lock(m, v5+int32(124))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 69, 1))))
	if v10 == int32(0) {
		v31 = v9
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
		if v13 == v14 {
			v31 = v9
		} else {
			v19 = v13
			for {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 608, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 608, 4))) = v21 | int32(2)
				v26 = v19 + int32(16)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
				if v26 != v28 {
					v19 = v26
					continue
				} else {
					break
				}
				break
			}
			v31 = v27
		}
	}
	v36 = F___pthread_mutex_unlock(m, v31+int32(124))
	mBase = m.M
	return l2
}
func F__ZN12ha_myisammrg15detach_childrenEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113 int32
	_ = v113
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
	if v7 == v2 {
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
		if v10 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
			v13 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 772, 4))) = v13
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 148, 4))) = v13
			v18 = v10 + int32(4)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
			if v18 != v19 {
				v22 = v18
				for {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v27 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 772, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 148, 4))) = v27
					v32 = v26 + int32(4)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
					if v32 != v33 {
						v22 = v32
						continue
					} else {
						break
					}
					break
				}
				v37 = v33
			} else {
				v37 = v19
			}
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
			if v41 == int32(0) {
				v50 = v37
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				if v44 == int32(0) {
					v50 = v37
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v47
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
					v50 = v49
				}
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
			if v51 != 0 {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v53
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
				v56 = v55
			} else {
				v56 = v50
			}
			v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4)))
			if v56 == v58 {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v61
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
				v65 = v64
				v66 = v63
			} else {
				v65 = v57
				v66 = v56
			}
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
			if v66 == v67 {
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v70
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
				v73 = v72
			} else {
				v73 = v66
			}
			v74 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v74
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v74
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 8))) = int64(0)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v83 = v81
		} else {
			v83 = v6
		}
		v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 69, 1))))
		if v87 == int32(0) {
		} else {
			v91 = v83 + int32(124)
			v92 = F___pthread_mutex_lock(m, v91)
			mBase = m.M
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 48, 4)))
			if v93 == int32(0) {
			} else {
				v96 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 69, 1))) = uint8(v96)
				v99 = v93 << (uint(int32(4)) % 32)
				if v99 == v96 {
				} else {
					v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
					base.MemoryFill(m, v102, int32(0), v99)
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 52, 4))) = int32(0)
			v110, v110__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v83, int32(24), v110, v110__h)
			v113 = F___pthread_mutex_unlock(m, v91)
			mBase = m.M
		}
	}
	return v2
}
func F__ZN12ha_myisammrg15index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v44
L3:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v13 = F_mi_rnext_same(m, v11, int32(0))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v44 = int32(120)
	goto L5
L5:
	;
	if v44 == int32(134) {
		goto L1
	} else {
		goto L18
	}
L6:
	;
	v44 = v41
	goto L5
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v39 = F__myrg_mi_read_record(m, v38, l1)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L8
	} else {
		goto L17
	}
L8:
	;
	return int32(0)
L9:
	;
	if v13 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v13 != int32(137) {
		v41 = v13
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v27
	F__downheap(m, v9+int32(84), int32(1))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L8
	} else {
		goto L16
	}
L13:
	;
	v22 = F_queue_remove(m, v9+int32(84), int32(1))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	if v25 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v41 = int32(137)
	goto L6
L16:
	;
	goto L7
L17:
	;
	v41 = v39
	goto L6
L18:
	;
	goto L2
}
func F__ZN12ha_myisammrg4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int64
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v251 int64
	_ = v251
	var v254 int64
	_ = v254
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int64
	_ = v386
	var v387 int64
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int64
	_ = v396
	var v397 int32
	_ = v397
	var v398 int64
	_ = v398
	var v401 int64
	_ = v401
	var v402 int32
	_ = v402
	var v403 int64
	_ = v403
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v408 int64
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int64
	_ = v461
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v524, v524__h uint64
	_, _ = v524, v524__h
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int64
	_ = v564
	var v567 int32
	_ = v567
	var v572 int64
	_ = v572
	var v576 int64
	_ = v576
	var v580 int64
	_ = v580
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v635 int32
	_ = v635
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v699 int32
	_ = v699
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v769 int32
	_ = v769
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v936 int32
	_ = v936
	var v943 int64
	_ = v943
	var v946 int64
	_ = v946
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int64
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1094 int64
	_ = v1094
	var v1098 int64
	_ = v1098
	var v1102 int64
	_ = v1102
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1213 int32
	_ = v1213
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4))) = l3
	F_free_root(m, l0+int32(1248), int32(2))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 4))) = l0 + int32(1284)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4))) = int32(18584248)
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(368))), 0, 4)))
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = int32(0)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1244, 1))))
	if v42 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 476, 4)))
	v45 = int32(0)
	v46 = m.G0
	v48 = v46 - int32(1712)
	m.G0 = v48
	base.MemoryFill(m, v48+int32(16), v45, int32(160))
	v60 = F_fn_format(m, v48+int32(688), l1, int32(8951523), int32(8766171), int32(260))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v865 = m.G0
	v867 = v865 - int32(1696)
	m.G0 = v867
	base.MemoryFill(m, v867+int32(1536), int32(0), int32(160))
	v879 = F_fn_format(m, v867+int32(512), l1, int32(8951523), int32(8766171), int32(260))
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L1
	} else {
		goto L164
	}
L7:
	;
	m.G0 = v48 + int32(1712)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v769
	if v769 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L8:
	;
	v761 = m.G1
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761+int32(368))), 0, 4)))
	goto L144
L9:
	;
	v64 = F_my_open(m, v60, int32(67108864), int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v64 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v68 = m.G1
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(368))), 0, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	v80 = F_init_io_cache_ext(m, v48+int32(16), v64, int32(16384), int32(1), int64(0), int32(0), int32(20))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	v745 = v72
	goto L8
L15:
	;
	v741 = F_my_close(m, v64, int32(0))
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L1
	} else {
		goto L143
	}
L16:
	;
	if v80 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v82 = m.G1
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
	goto L20
L18:
	;
	goto L19
L19:
	;
	v88 = v48 + int32(688)
	v99 = l1 - int32(1)
	v101 = l1
	goto L23
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v724 = v86
	goto L15
L21:
	;
	v134 = F_my_b_gets(m, v48+int32(16), v48+int32(176), int32(511))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L1
	} else {
		goto L39
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(12))), 0, 4))) = v126 - v88
	goto L21
L23:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	if v102 != int32(47) {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	if v116 == int32(47) {
		goto L36
	} else {
		goto L37
	}
L25:
	;
	goto L24
L26:
	;
	v99 = v117
	v101 = v101 + int32(1)
	goto L23
L27:
	;
	if v102 != 0 {
		v117 = v99
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v117 = v101
	goto L26
L30:
	;
	v105 = int32(510)
	v108 = v99 - l1 + int32(1)
	if v105 <= v108 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v111 = v105
	goto L33
L32:
	;
	v111 = v108
	goto L33
L33:
	;
	v112 = F_strmake(m, v88, l1, v111)
	mBase = m.M
	if v112 == v88 {
		v126 = v88
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(1))), 0, 1))))
	if v116 != 0 {
		goto L25
	} else {
		goto L35
	}
L35:
	;
	v126 = v112
	goto L22
L36:
	;
	v126 = v112
	goto L22
L37:
	;
	goto L38
L38:
	;
	v122 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 2))) = uint16(v122)
	v126 = v112 + int32(1)
	goto L22
L39:
	;
	if v134 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v139 = v134
	v141 = v5
	goto L43
L41:
	;
	v182 = v5
	goto L42
L42:
	;
	F_my_b_seek(m, v48+int32(16), int64(0))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L1
	} else {
		goto L53
	}
L43:
	;
	v156 = v139 + v48 + int32(175)
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	if v157 == int32(10) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v182 = v169
	goto L42
L45:
	;
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))) = uint8(v160)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 176, 1))))
	if v162 == int32(0) {
		v169 = v141
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v175 = F_my_b_gets(m, v48+int32(16), v48+int32(176), int32(511))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L1
	} else {
		goto L51
	}
L49:
	;
	if v162 == int32(35) {
		v169 = v141
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v169 = v141 + int32(1)
	goto L48
L51:
	;
	if v175 != 0 {
		v139 = v175
		v141 = v169
		goto L43
	} else {
		goto L52
	}
L52:
	;
	goto L44
L53:
	;
	v205 = F_my_b_gets(m, v48+int32(16), v48+int32(176), int32(511))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L1
	} else {
		goto L58
	}
L54:
	;
	v642 = m.G1
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642+int32(368))), 0, 4)))
	goto L130
L55:
	;
	v618 = m.G1
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618+int32(368))), 0, 4)))
	goto L129
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 60, 4))) = v512
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 44, 4))) = v517
	v524, v524__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v506, int32(84), v524, v524__h)
	base.Simd_p_v128_store(m, v506, int32(100), v524, v524__h)
	v530 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 116, 4))) = v530
	v532 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 69, 1))) = uint8(v532)
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 12, 4))) = v534
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 52, 4))) = v536 & int32(-65541)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v534 + v509<<(uint(int32(4))%32)
	v545 = F_my_close(m, v64, v530)
	mBase = m.M
	v546 = m.ExcPending
	if v546 != 0 {
		goto L1
	} else {
		goto L116
	}
L57:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748320, 0, 4)))
	v500 = F_my_malloc(m, int32(152), int32(48))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L1
	} else {
		goto L114
	}
L58:
	;
	if v205 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v482 = v182
	v485 = v5
	v488 = int32(2)
	v490 = v5
	goto L57
L60:
	;
	goto L61
L61:
	;
	v211 = int32(1023) - v108
	v214 = v48 + int32(688) + v108
	v218 = v48 + int32(176) | int32(15)
	v222 = v45
	v223 = v205
	v225 = v182
	v227 = v5
	v228 = v5
	v229 = int64(0)
	v231 = int32(2)
	v233 = v5
	goto L62
L62:
	;
	v240 = v223 + v48 + int32(175)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if v241 == int32(10) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v454 != 0 {
		v506 = v454
		v509 = v457
		v512 = v460
		v517 = v465
		goto L56
	} else {
		goto L113
	}
L64:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))) = uint8(v244)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 176, 1))))
	if v246 == int32(0) {
		v454 = v222
		v457 = v225
		v459 = v227
		v460 = v228
		v461 = v229
		v463 = v231
		v465 = v233
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v475 = F_my_b_gets(m, v48+int32(16), v48+int32(176), int32(511))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L1
	} else {
		goto L111
	}
L68:
	;
	if v246 == int32(35) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 177, 8)))
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 183, 8)))
	if v251^int64(5575267576035102281)|(v254^int64(4414740706799996255)) != int64(0) {
		v454 = v222
		v457 = v225
		v459 = v227
		v460 = v228
		v461 = v229
		v463 = v231
		v465 = v233
		goto L67
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v283 = F_strchr(m, v48+int32(176), int32(47))
	mBase = m.M
	goto L78
L72:
	;
	v263 = m.G0
	v264 = int32(16)
	v265 = v263 - v264
	m.G0 = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4))) = v218
	v270 = F_strlen(m, v218)
	mBase = m.M
	v272 = F_find_type_eol(m, v265+int32(12), int32(18760996), int32(0), v270+v218)
	mBase = m.M
	m.G0 = v265 + v264
	goto L73
L73:
	;
	v276 = int32(0)
	if v276 < v272 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v279 = v272
	goto L76
L75:
	;
	v279 = v276
	goto L76
L76:
	;
	v454 = v222
	v457 = v225
	v459 = v227
	v460 = v228
	v461 = v229
	v463 = v231
	v465 = v279
	goto L67
L77:
	;
	v333 = F_mi_open(m, v48+int32(176), v44, int32(2049))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L1
	} else {
		goto L93
	}
L78:
	;
	if base.B2i32(v283 != int32(0)) == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	if v211 != 0 {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	goto L81
L81:
	;
	v322 = v48 + int32(176)
	v325 = int32(8951523)
	v328 = F_fn_format(m, v322, v322, v325, v325, int32(0))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L1
	} else {
		goto L92
	}
L82:
	;
	v319 = F_cleanup_dirname(m, v48+int32(176), v48+int32(688))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L1
	} else {
		goto L91
	}
L83:
	;
	goto L82
L84:
	;
	v291 = v214
	v292 = v48 + int32(176)
	v293 = v211
	goto L87
L85:
	;
	v305 = v214
	goto L86
L86:
	;
	v309 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))) = uint8(v309)
	goto L83
L87:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 1))) = uint8(v295)
	if v295 == int32(0) {
		goto L83
	} else {
		goto L89
	}
L88:
	;
	v305 = v300
	goto L86
L89:
	;
	v299 = int32(1)
	v300 = v291 + v299
	v304 = v293 - v299
	if v304 != 0 {
		v291 = v300
		v292 = v292 + v299
		v293 = v304
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	goto L77
L92:
	;
	goto L77
L93:
	;
	if v333 == int32(0) {
		v610 = v222
		v612 = v225
		v616 = v231
		goto L55
	} else {
		goto L94
	}
L94:
	;
	if v222 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v377 = v371 << (uint(int32(4)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+v377)), 0, 4))) = v333
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+v377)), 8, 8))) = v229
	v384 = v371 + int32(1)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 40, 8)))
	v387 = v386 + v229
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 56, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 268, 4)))
	if v388 != v390 {
		v610 = v369
		v612 = v384
		v616 = v374
		goto L55
	} else {
		goto L101
	}
L96:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	v369 = v222
	v370 = v337
	v371 = v225
	v372 = v227
	v373 = v228
	v374 = v231
	goto L95
L97:
	;
	goto L98
L98:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748320, 0, 4)))
	v342 = v225 << (uint(int32(4)) % 32)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 336, 4)))
	v351 = F_my_malloc(m, v342+v344<<(uint(int32(2))%32)+int32(152), int32(48))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L1
	} else {
		goto L99
	}
L99:
	;
	if v351 == int32(0) {
		v625 = int32(0)
		v629 = v225
		v635 = v231
		goto L54
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 48, 4))) = v225
	v357 = v351 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4))) = v357
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 120, 4))) = v357 + v342
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 268, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 56, 4))) = v362
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 304, 4)))
	v369 = v351
	v370 = v357
	v371 = int32(0)
	v372 = v344
	v373 = v365
	v374 = int32(3)
	goto L95
L101:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 52, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 52, 4))) = v392 | v393
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 16, 8)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 16, 8))) = v396 + v398
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 24, 8)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v403 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 24, 8))) = v401 + v403
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 32, 8)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v408 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 32, 8))) = v406 + v408
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 304, 4)))
	if base.Ui32(v373) < base.Ui32(v412) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v414 = v373
	goto L104
L103:
	;
	v414 = v412
	goto L104
L104:
	;
	if v372 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v454 = v369
	v457 = v384
	v459 = int32(0)
	v460 = v414
	v461 = v387
	v463 = v374
	v465 = v233
	goto L67
L106:
	;
	goto L107
L107:
	;
	v420 = v372
	v422 = int32(0)
	goto L108
L108:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 120, 4)))
	v438 = v437 + v422
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 120, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v422)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 48, 4)))
	v445 = base.I32_div_u_s(v443, v444)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = v439 + v445
	v451 = v420 - int32(1)
	if v451 != 0 {
		v420 = v451
		v422 = v422 + int32(4)
		goto L108
	} else {
		goto L110
	}
L109:
	;
	v454 = v369
	v457 = v384
	v459 = v372
	v460 = v414
	v461 = v387
	v463 = v374
	v465 = v233
	goto L67
L110:
	;
	goto L109
L111:
	;
	if v475 != 0 {
		v222 = v454
		v223 = v475
		v225 = v457
		v227 = v459
		v228 = v460
		v229 = v461
		v231 = v463
		v233 = v465
		goto L62
	} else {
		goto L112
	}
L112:
	;
	goto L63
L113:
	;
	v482 = v457
	v485 = v460
	v488 = v463
	v490 = v465
	goto L57
L114:
	;
	if v500 == int32(0) {
		v625 = int32(0)
		v629 = v482
		v635 = v488
		goto L54
	} else {
		goto L115
	}
L115:
	;
	v506 = v500
	v509 = v482
	v512 = v485
	v517 = v490
	goto L56
L116:
	;
	v549 = F_end_io_cache(m, v48+int32(16))
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L1
	} else {
		goto L117
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 148, 4))) = int32(0)
	v559 = m.G0
	v561 = v559 - int32(32)
	v563 = v561 + int32(16)
	v564 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 8))) = v564
	v567 = v561 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 8))) = v564
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 8, 8))) = v564
	v572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(124))), 0, 8))) = v572
	v576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(132))), 0, 8))) = v576
	v580 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506+int32(140))), 0, 8))) = v580
	goto L120
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 80, 4))) = v506
	v587 = F___pthread_mutex_lock(m, int32(18966428))
	mBase = m.M
	v588 = int32(27748316)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748316, 0, 4)))
	v592 = v506 + int32(72)
	if v590 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	goto L121
L121:
	;
	goto L118
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748316, 0, 4))) = v592
	v608 = F___pthread_mutex_unlock(m, int32(18966428))
	mBase = m.M
	v769 = v506
	goto L7
L123:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	if v594 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 4, 4))) = v590
	goto L122
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 4, 4))) = v592
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v598 = v596
	goto L128
L127:
	;
	v598 = int32(0)
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4))) = v598
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4))) = v592
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 4, 4))) = v590
	goto L122
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 4))) = int32(143)
	v625 = v610
	v629 = v612
	v635 = v616
	goto L54
L130:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	if v635 == int32(3) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	if v629 != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	v720 = F_end_io_cache(m, v48+int32(16))
	mBase = m.M
	v721 = m.ExcPending
	if v721 != 0 {
		goto L1
	} else {
		goto L142
	}
L134:
	;
	v656 = v629<<(uint(int32(4))%32) - int32(16)
	v658 = v629
	goto L137
L135:
	;
	goto L136
L136:
	;
	F_my_free(m, v625)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L1
	} else {
		goto L141
	}
L137:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671+v656)), 0, 4)))
	v674 = F_mi_close(m, v673)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L1
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	v679 = v658 - int32(1)
	if v679 != 0 {
		v656 = v656 - int32(16)
		v658 = v679
		goto L137
	} else {
		goto L140
	}
L140:
	;
	goto L138
L141:
	;
	goto L133
L142:
	;
	v724 = v646
	goto L15
L143:
	;
	v745 = v724
	goto L8
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 4))) = v745
	v769 = int32(0)
	goto L7
L145:
	;
	v791 = m.G1
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791+int32(368))), 0, 4)))
	goto L148
L146:
	;
	goto L147
L147:
	;
	v806 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 69, 1))) = uint8(v806)
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 48, 4)))
	if int32(0) < v809 {
		goto L153
	} else {
		goto L154
	}
L148:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	if v795 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	return int32(-1)
L150:
	;
	goto L151
L151:
	;
	v800 = m.G1
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+int32(368))), 0, 4)))
	goto L152
L152:
	;
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 0, 4)))
	return v804
L153:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v813 = int32(0)
	v817 = v813
	v818 = v813
	goto L156
L154:
	;
	goto L155
L155:
	;
	v862 = F__ZN12ha_myisammrg4infoEj(m, l0, int32(26))
	mBase = m.M
	return int32(0)
L156:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 0, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+v818)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 144, 4))) = v812
	v840 = v817 + int32(1)
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v808)), 48, 4)))
	if v840 < v841 {
		v817 = v840
		v818 = v818 + int32(16)
		goto L156
	} else {
		goto L158
	}
L157:
	;
	goto L155
L158:
	;
	goto L157
L159:
	;
	m.G0 = v867 + int32(1696)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = v1213
	if v1213 != 0 {
		goto L237
	} else {
		goto L238
	}
L160:
	;
	v1204 = m.G1
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1204+int32(368))), 0, 4)))
	goto L236
L161:
	;
	v1184 = F_my_close(m, v883, int32(0))
	mBase = m.M
	v1185 = m.ExcPending
	if v1185 != 0 {
		goto L1
	} else {
		goto L235
	}
L162:
	;
	v1163 = F_end_io_cache(m, v867+int32(1536))
	mBase = m.M
	v1164 = m.ExcPending
	if v1164 != 0 {
		goto L1
	} else {
		goto L234
	}
L163:
	;
	v1136 = m.G1
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136+int32(368))), 0, 4)))
	goto L232
L164:
	;
	v883 = F_my_open(m, v879, int32(67108864), int32(0))
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L1
	} else {
		goto L165
	}
L165:
	;
	if int32(0) <= v883 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v894 = F_init_io_cache_ext(m, v867+int32(1536), v883, int32(16384), int32(1), int64(0), int32(0), int32(20))
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L1
	} else {
		goto L170
	}
L167:
	;
	goto L168
L168:
	;
	v1131 = m.G1
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1131+int32(368))), 0, 4)))
	goto L231
L169:
	;
	v910 = v5
	v912 = v5
	goto L175
L170:
	;
	if v894 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v899 = v867 | int32(15)
	goto L169
L172:
	;
	goto L173
L173:
	;
	v900 = m.G1
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900+int32(368))), 0, 4)))
	goto L174
L174:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4)))
	v1166 = v904
	goto L161
L175:
	;
	v926 = F_my_b_gets(m, v867+int32(1536), v867, int32(511))
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L1
	} else {
		goto L177
	}
L176:
	;
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748320, 0, 4)))
	v971 = v912 << (uint(int32(4)) % 32)
	v975 = F_my_malloc(m, v971+int32(152), int32(48))
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L1
	} else {
		goto L190
	}
L177:
	;
	if v926 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	v930 = v926 + v867 - int32(1)
	v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 1))))
	if v931 == int32(10) {
		goto L181
	} else {
		goto L182
	}
L179:
	;
	goto L180
L180:
	;
	goto L176
L181:
	;
	v934 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v930)), 0, 1))) = uint8(v934)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 1))))
	if v936 == int32(0) {
		goto L175
	} else {
		goto L184
	}
L184:
	;
	if v936 != int32(35) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v912 = v912 + int32(1)
	goto L175
L186:
	;
	goto L187
L187:
	;
	v943 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 1, 8)))
	v946 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 7, 8)))
	if v943^int64(5575267576035102281)|(v946^int64(4414740706799996255)) != int64(0) {
		goto L175
	} else {
		goto L188
	}
L188:
	;
	v955 = m.G0
	v956 = int32(16)
	v957 = v955 - v956
	m.G0 = v957
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 12, 4))) = v899
	v962 = F_strlen(m, v899)
	mBase = m.M
	v964 = F_find_type_eol(m, v957+int32(12), int32(18760996), int32(0), v962+v899)
	mBase = m.M
	m.G0 = v957 + v956
	goto L189
L189:
	;
	v910 = v964
	goto L175
L190:
	;
	if v975 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v979 = m.G1
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979+int32(368))), 0, 4)))
	goto L194
L192:
	;
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 48, 4))) = v912
	v986 = v975 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 0, 4))) = v986
	v988 = int32(0)
	if v988 < v910 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v982)), 0, 4)))
	v1144 = v983
	goto L162
L195:
	;
	v991 = v910
	goto L197
L196:
	;
	v991 = v988
	goto L197
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 44, 4))) = v991
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 8, 4))) = v971 + v986
	if v912 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v997 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 69, 1))) = uint8(v997)
	goto L200
L199:
	;
	goto L200
L200:
	;
	F_my_b_seek(m, v867+int32(1536), int64(0))
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L1
	} else {
		goto L201
	}
L201:
	;
	v1007 = F_my_b_gets(m, v867+int32(1536), v867, int32(511))
	mBase = m.M
	v1008 = m.ExcPending
	if v1008 != 0 {
		goto L1
	} else {
		goto L202
	}
L202:
	;
	if v1007 != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v1010 = v1007
	goto L206
L204:
	;
	goto L205
L205:
	;
	v1068 = F_end_io_cache(m, v867+int32(1536))
	mBase = m.M
	v1069 = m.ExcPending
	if v1069 != 0 {
		goto L1
	} else {
		goto L218
	}
L206:
	;
	v1029 = v1010 + v867 - int32(1)
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 1))))
	if v1030 == int32(10) {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	goto L205
L208:
	;
	v1033 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 1))) = uint8(v1033)
	goto L210
L209:
	;
	goto L210
L210:
	;
	v1035 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 1))))
	if v1035 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1046 = F_my_b_gets(m, v867+int32(1536), v867, int32(511))
	mBase = m.M
	v1047 = m.ExcPending
	if v1047 != 0 {
		goto L1
	} else {
		goto L216
	}
L212:
	;
	if v1035 == int32(35) {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v1041 = m.T0[int32(13016)].(func(*base.Module, int32, int32) int32)(m, l0, v867)
	mBase = m.M
	v1042 = m.ExcPending
	if v1042 != 0 {
		goto L1
	} else {
		goto L214
	}
L214:
	;
	if v1041 != 0 {
		goto L163
	} else {
		goto L215
	}
L215:
	;
	goto L211
L216:
	;
	if v1046 != 0 {
		v1010 = v1046
		goto L206
	} else {
		goto L217
	}
L217:
	;
	goto L207
L218:
	;
	v1071 = F_my_close(m, v883, int32(0))
	mBase = m.M
	v1072 = m.ExcPending
	if v1072 != 0 {
		goto L1
	} else {
		goto L219
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 148, 4))) = int32(0)
	v1081 = m.G0
	v1083 = v1081 - int32(32)
	v1085 = v1083 + int32(16)
	v1086 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 8))) = v1086
	v1089 = v1083 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 0, 8))) = v1086
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 8, 8))) = v1086
	v1094 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+int32(124))), 0, 8))) = v1094
	v1098 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1085)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+int32(132))), 0, 8))) = v1098
	v1102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975+int32(140))), 0, 8))) = v1102
	goto L222
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v975)), 80, 4))) = v975
	v1109 = F___pthread_mutex_lock(m, int32(18966428))
	mBase = m.M
	v1110 = int32(27748316)
	v1112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748316, 0, 4)))
	v1114 = v975 + int32(72)
	if v1112 != 0 {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	goto L223
L223:
	;
	goto L220
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748316, 0, 4))) = v1114
	v1130 = F___pthread_mutex_unlock(m, int32(18966428))
	mBase = m.M
	v1213 = v975
	goto L159
L225:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4)))
	if v1116 != 0 {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 4))) = v1112
	goto L224
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 4, 4))) = v1114
	v1118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4)))
	v1120 = v1118
	goto L230
L229:
	;
	v1120 = int32(0)
	goto L230
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 4))) = v1120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1112)), 0, 4))) = v1114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 4, 4))) = v1112
	goto L224
L231:
	;
	v1135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1134)), 0, 4)))
	v1187 = v1135
	goto L160
L232:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 4)))
	F_my_free(m, v975)
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L1
	} else {
		goto L233
	}
L233:
	;
	v1144 = v1140
	goto L162
L234:
	;
	v1166 = v1144
	goto L161
L235:
	;
	v1187 = v1166
	goto L160
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 0, 4))) = v1187
	v1213 = int32(0)
	goto L159
L237:
	;
	v1247 = int32(0)
	goto L239
L238:
	;
	v1233 = m.G1
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1233+int32(368))), 0, 4)))
	goto L240
L239:
	;
	return v1247
L240:
	;
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 0, 4)))
	if v1237 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	return int32(-1)
L242:
	;
	goto L243
L243:
	;
	v1242 = m.G1
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242+int32(368))), 0, 4)))
	goto L244
L244:
	;
	v1246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 4)))
	v1247 = v1246
	goto L239
}
func F__ZN12ha_myisammrg5checkEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 69, 1))))
	if v7 != 0 {
		v8 = int32(0)
	} else {
		v8 = int32(-3)
	}
	return v8
}
func F__ZN12ha_myisammrg9write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v5 = int32(165)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4)))
	if v7 == int32(0) {
		v51 = v5
		return v51
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 4)))
		if v10 == int32(0) {
			v51 = v5
			return v51
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 128, 4)))
			if v14 == int32(0) {
				v24 = v6
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
				switch v26 - int32(1) {
				case 0:
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v29
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
					v32 = F_mi_write(m, v31, l1)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v49 = v32
						v51 = v49
						return v51
					}
				case 1:
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					v36 = v34 - int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v36
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v39 = F_mi_write(m, v38, l1)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v49 = v39
						v51 = v49
						return v51
					}
				default:
					v41 = m.G1
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
					v45 = int32(131)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v45
					v49 = v45
					v51 = v49
					return v51
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
				if l1 != v17 {
					v24 = v6
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
					switch v26 - int32(1) {
					case 0:
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v29
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v32 = F_mi_write(m, v31, l1)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							v49 = v32
							v51 = v49
							return v51
						}
					case 1:
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
						v36 = v34 - int32(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v36
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v39 = F_mi_write(m, v38, l1)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v49 = v39
							v51 = v49
							return v51
						}
					default:
						v41 = m.G1
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
						v45 = int32(131)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v45
						v49 = v45
						v51 = v49
						return v51
					}
				} else {
					v19 = F__ZN7handler21update_auto_incrementEv(m, l0)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						return int32(0)
					} else {
						if v19 != 0 {
							v51 = v19
							return v51
						} else {
							v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
							v24 = v23
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4)))
							switch v26 - int32(1) {
							case 0:
								v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v29
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
								v32 = F_mi_write(m, v31, l1)
								mBase = m.M
								v33 = m.ExcPending
								if v33 != 0 {
									return int32(0)
								} else {
									v49 = v32
									v51 = v49
									return v51
								}
							case 1:
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
								v36 = v34 - int32(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v36
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v39 = F_mi_write(m, v38, l1)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									v49 = v39
									v51 = v49
									return v51
								}
							default:
								v41 = m.G1
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
								v45 = int32(131)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v45
								v49 = v45
								v51 = v49
								return v51
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN12ha_partition10index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int64
	_ = v154
	var v163 int32
	_ = v163
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int64
	_ = v280
	var v284 int64
	_ = v284
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v324 int32
	_ = v324
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int64
	_ = v376
	var v385 int32
	_ = v385
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v531 int32
	_ = v531
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v534, v534__h uint64
	_, _ = v534, v534__h
	var v535, v535__h uint64
	_, _ = v535, v535__h
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v567 int64
	_ = v567
	var v568 int64
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v586 int64
	_ = v586
	var v587 int64
	_ = v587
	var v590 int32
	_ = v590
	var v593 int64
	_ = v593
	var v598 int64
	_ = v598
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v656 int32
	_ = v656
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v685 int64
	_ = v685
	var v694 int32
	_ = v694
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v713 int32
	_ = v713
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v746 int32
	_ = v746
	var v747 int64
	_ = v747
	var v751 int64
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v765 int32
	_ = v765
	var v766 int64
	_ = v766
	var v791 int32
	_ = v791
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v816 int64
	_ = v816
	var v825 int32
	_ = v825
	var v836 int32
	_ = v836
	var v843 int32
	_ = v843
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v885 int64
	_ = v885
	var v889 int64
	_ = v889
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v903 int32
	_ = v903
	var v904 int64
	_ = v904
	var v929 int32
	_ = v929
	var v938 int32
	_ = v938
	var v953 int32
	_ = v953
	var v960 int32
	_ = v960
	v3 = l2
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1471, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1468, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1436, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = l1
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1336, 4))) = v22 + l1*int32(120)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 684, 4)))
	if v28 == int32(64) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 1))) = uint8(v48)
	v51 = int32(0)
	v52 = m.G0
	v54 = v52 - int32(48)
	m.G0 = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v58 = v56 + int32(168)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if base.Ui32(v62) <= base.Ui32(v63) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 4))) = int32(0)
	v48 = v4
	goto L1
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 4)))
	v34 = v31 + v28*int32(120)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 9, 1))))
	if v35&int32(2) == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1344, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 4))) = v34
	v48 = int32(1)
	goto L1
L5:
	;
	m.G0 = v54 + int32(48)
	if v437 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L6:
	;
	if v82 == int32(0) {
		v437 = v51
		goto L5
	} else {
		goto L13
	}
L7:
	;
	v66 = v51
	v67 = v62
	goto L10
L8:
	;
	v82 = v51
	goto L9
L9:
	;
	goto L6
L10:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	v77 = base.I32_popcnt(base.I32_wrap_i64(v69)) + v66 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v69)>>(uint(int64(32))%64))))
	v79 = v67 + int32(8)
	if base.Ui32(v79) <= base.Ui32(v63) {
		v66 = v77
		v67 = v79
		goto L10
	} else {
		goto L12
	}
L11:
	;
	v82 = v77
	goto L9
L12:
	;
	goto L11
L13:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v89 = v87 + int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4))) = v89
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 1))))
	if v91 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 396, 4)))
	v96 = v95 + v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4))) = v96
	v98 = v96
	goto L16
L15:
	;
	v98 = v89
	goto L16
L16:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 660, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(24))), 0, 4))) = int32(0)
	v110 = v103 * v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(20))), 0, 4))) = v110 * int32(28)
	v114 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v114)), 0, 4))) = v54 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v100 + v98*v82
	v123 = l0 + int32(1324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v123
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v110 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4))) = v54 + int32(44)
	v133 = F_my_multi_malloc(m, v114, v54)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	if v133 == int32(0) {
		v437 = int32(1)
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v142 = v140 + int32(168)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if base.Ui32(v146) <= base.Ui32(v147) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v174) < base.Ui32(v175) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v150 = int32(0)
	v151 = v146
	goto L24
L22:
	;
	goto L23
L23:
	;
	v174 = int32(-1)
	goto L20
L24:
	;
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
	if v154 != int64(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v174 = base.I32_wrap_i64(base.I64_ctz(v154)) + v150
	goto L20
L27:
	;
	goto L28
L28:
	;
	v163 = v151 + int32(8)
	if base.Ui32(v163) <= base.Ui32(v147) {
		v150 = v150 - int32(-64)
		v151 = v163
		goto L24
	} else {
		goto L29
	}
L29:
	;
	goto L25
L30:
	;
	v185 = v139
	v187 = v174
	goto L33
L31:
	;
	v344 = v139
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4))) = v344
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 1))))
	if v349 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L33:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 608, 4)))
	if v191 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v344 = v261
	goto L32
L35:
	;
	v192 = int32(0)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 4)))
	v198 = v193
	v200 = v192
	v202 = v192
	goto L38
L36:
	;
	goto L37
L37:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 2))) = uint16(v187)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	if v253 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4))) = int32(18519724)
	v209, v209__h = 0x0, 0x0
	v210 = int32(4)
	base.Simd_p_v128_store(m, v198, v210, v209, v209__h)
	v212 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 20, 2))) = uint16(v212)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 24, 1))) = uint8(v212)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v200)), 0, 4))) = v198
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 4)))
	v221 = v219 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 4))) = v221
	v226 = v202 + int32(1)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 608, 4)))
	if base.Ui32(v226) < base.Ui32(v229) {
		v198 = v221
		v200 = v200 + v210
		v202 = v226
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 4))) = v231 + v235<<(uint(int32(2))%32)
	goto L37
L40:
	;
	goto L39
L41:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 288, 4)))
	base.MemoryCopy(m, v185+int32(6), v258, v253)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1388, 4)))
	v261 = v185 + v260
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v264 = v262 + int32(168)
	v269 = int32(-1)
	v271 = v187 + int32(1)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 4)))
	if base.Ui32(v272) <= base.Ui32(v271) {
		v324 = v269
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v333) < base.Ui32(v334) {
		v185 = v261
		v187 = v333
		goto L33
	} else {
		goto L57
	}
L45:
	;
	v333 = v324
	goto L44
L46:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v279 = v274 + int32(base.Ui32(v271)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 8)))
	v284 = v280 & (int64(-1) << (uint(base.I64_extend_i32_u(v271)) % 64))
	if v284 == int64(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 4, 4)))
	v290 = v279 + int32(8)
	v291 = v271
	goto L50
L48:
	;
	goto L49
L49:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v284)>>(uint(base.I64_extend_i32_u(v271&int32(63)))%64)))&int32(1) != 0 {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	if base.Ui32(v287) < base.Ui32(v290) {
		v324 = v269
		goto L45
	} else {
		goto L52
	}
L51:
	;
	v333 = base.I32_wrap_i64(base.I64_ctz(v299)) | v298&int32(-64)
	goto L44
L52:
	;
	v298 = v291 - int32(-64)
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 8)))
	if v299 == int64(0) {
		v290 = v290 + int32(8)
		v291 = v298
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v333 = v271
	goto L44
L55:
	;
	goto L56
L56:
	;
	v324 = base.I32_wrap_i64(base.I64_ctz(v284)) | v271&int32(-64)
	goto L45
L57:
	;
	goto L34
L58:
	;
	v417 = int32(0)
	v424 = F_init_queue(m, l0+int32(1352), v82, int32(4), v417, v416, l0, v417, v417)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L17
	} else {
		goto L80
	}
L59:
	;
	v352 = int32(3017)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	if base.Ui32(v353-int32(3)) < base.Ui32(int32(-2)) {
		v416 = v352
		goto L58
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v416 = int32(3018)
	goto L58
L62:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v359 != int32(2) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v364 = v362 + int32(192)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4)))
	if base.Ui32(v368) <= base.Ui32(v369) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v401 = int32(0)
	goto L65
L65:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+v401<<(uint(int32(2))%32))), 0, 4)))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 22, 1))))
	if v407&int32(64) == int32(0) {
		v416 = v352
		goto L58
	} else {
		goto L79
	}
L66:
	;
	if v396 != int32(-1) {
		goto L76
	} else {
		goto L77
	}
L67:
	;
	v372 = int32(0)
	v373 = v368
	goto L70
L68:
	;
	goto L69
L69:
	;
	v396 = int32(-1)
	goto L66
L70:
	;
	v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 8)))
	if v376 != int64(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L69
L72:
	;
	v396 = base.I32_wrap_i64(base.I64_ctz(v376)) + v372
	goto L66
L73:
	;
	goto L74
L74:
	;
	v385 = v373 + int32(8)
	if base.Ui32(v385) <= base.Ui32(v369) {
		v372 = v372 - int32(-64)
		v373 = v385
		goto L70
	} else {
		goto L75
	}
L75:
	;
	goto L71
L76:
	;
	v400 = v396
	goto L78
L77:
	;
	v400 = int32(0)
	goto L78
L78:
	;
	v401 = v400
	goto L65
L79:
	;
	goto L61
L80:
	;
	if v424 == int32(0) {
		v437 = v417
		goto L5
	} else {
		goto L81
	}
L81:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	F_my_free(m, v428)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L17
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = int32(0)
	v437 = int32(1)
	goto L5
L83:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v451 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v960 = int32(128)
	goto L85
L85:
	;
	return v960
L86:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 336, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v458 = v456 + int32(112)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 16, 4)))
	v470 = int32(63)
	v472 = int32(6)
	v473 = int32(base.Ui32(v469+v470) >> (uint(v472) % 32))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 16, 4)))
	v478 = int32(base.Ui32(v474+v470) >> (uint(v472) % 32))
	if base.Ui32(v473) < base.Ui32(v478) {
		goto L91
	} else {
		goto L92
	}
L87:
	;
	goto L88
L88:
	;
	if v3 != 0 {
		goto L120
	} else {
		goto L121
	}
L89:
	;
	goto L88
L90:
	;
	v586 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 8)))
	v587 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 8)))
	if base.Ui32(v469) < base.Ui32(v474) {
		goto L114
	} else {
		goto L115
	}
L91:
	;
	v480 = v473
	goto L93
L92:
	;
	v480 = v478
	goto L93
L93:
	;
	if base.Ui32(v480) < base.Ui32(int32(2)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v576 = v468
	v577 = v467
	goto L90
L95:
	;
	goto L96
L96:
	;
	v484 = v467 ^ int32(-1)
	v487 = v467 + v480<<(uint(int32(3))%32)
	v488 = int32(8)
	v489 = v487 - v488
	v491 = v467 + v488
	if base.Ui32(v491) < base.Ui32(v489) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	v557 = v547
	v558 = v548
	goto L111
L98:
	;
	v547 = v468
	v548 = v467
	goto L97
L99:
	;
	v493 = v489
	goto L101
L100:
	;
	v493 = v491
	goto L101
L101:
	;
	v494 = v484 + v493
	if base.Ui32(v494) < base.Ui32(int32(152)) {
		goto L98
	} else {
		goto L102
	}
L102:
	;
	v498 = v487 - int32(8)
	if base.Ui32(v491) < base.Ui32(v498) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v500 = v498
	goto L105
L104:
	;
	v500 = v491
	goto L105
L105:
	;
	v505 = (v500+v484)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v467) < base.Ui32(v468+v505))&base.B2i32(base.Ui32(v468) < base.Ui32(v505+v467)) != 0 {
		goto L98
	} else {
		goto L106
	}
L106:
	;
	v511 = int32(3)
	v514 = int32(base.Ui32(v494)>>(uint(v511)%32)) + int32(1)
	v516 = v514 & int32(1073741822)
	v518 = v516 << (uint(v511) % 32)
	v519 = v468 + v518
	v520 = v518 + v467
	v523 = v467
	v524 = v468
	v525 = v516
	goto L107
L107:
	;
	v531 = int32(0)
	base.Simd_p_fx108(m, v523, v524)
	v538 = int32(16)
	v543 = v525 - int32(2)
	if v543 != 0 {
		v523 = v523 + v538
		v524 = v524 + v538
		v525 = v543
		goto L107
	} else {
		goto L109
	}
L108:
	;
	if v516 == v514 {
		v576 = v519
		v577 = v520
		goto L90
	} else {
		goto L110
	}
L109:
	;
	goto L108
L110:
	;
	v547 = v519
	v548 = v520
	goto L97
L111:
	;
	v567 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 8)))
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 8))) = v567 | v568
	v571 = int32(8)
	v572 = v557 + v571
	v574 = v558 + v571
	if base.Ui32(v574) < base.Ui32(v489) {
		v557 = v572
		v558 = v574
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v576 = v572
	v577 = v574
	goto L90
L113:
	;
	goto L112
L114:
	;
	v590 = v469
	goto L116
L115:
	;
	v590 = v474
	goto L116
L116:
	;
	v593 = int64(-1)
	if v590&int32(63) != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v598 = int64(-1)<<(uint(base.I64_extend_i32_u(v590))%64) ^ v593
	goto L119
L118:
	;
	v598 = v593
	goto L119
L119:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 8))) = v586 | v587&v598
	goto L89
L120:
	;
	v603 = l0 + int32(1336)
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	v610 = v603
	v611 = v604
	goto L123
L121:
	;
	goto L122
L122:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v673 = v671 + int32(168)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4)))
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 4, 4)))
	if base.Ui32(v677) <= base.Ui32(v678) {
		goto L134
	} else {
		goto L135
	}
L123:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 16, 4)))
	if v617 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L122
L125:
	;
	v618 = int32(0)
	v623 = v618
	v624 = v618
	v626 = v611
	goto L128
L126:
	;
	goto L127
L127:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 4, 4)))
	if v656 != 0 {
		v610 = v610 + int32(4)
		v611 = v656
		goto L123
	} else {
		goto L132
	}
L128:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 72, 4)))
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+v623)), 0, 4)))
	F__ZN5Field26register_field_in_read_mapEv(m, v634)
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L17
	} else {
		goto L130
	}
L129:
	;
	goto L127
L130:
	;
	v640 = v624 + int32(1)
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 16, 4)))
	if base.Ui32(v640) < base.Ui32(v642) {
		v623 = v623 + int32(28)
		v624 = v640
		v626 = v641
		goto L128
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	goto L124
L133:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v706) <= base.Ui32(v705) {
		goto L143
	} else {
		goto L144
	}
L134:
	;
	v681 = int32(0)
	v682 = v677
	goto L137
L135:
	;
	goto L136
L136:
	;
	v705 = int32(-1)
	goto L133
L137:
	;
	v685 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 0, 8)))
	if v685 != int64(0) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	goto L136
L139:
	;
	v705 = base.I32_wrap_i64(base.I64_ctz(v685)) + v681
	goto L133
L140:
	;
	goto L141
L141:
	;
	v694 = v682 + int32(8)
	if base.Ui32(v694) <= base.Ui32(v678) {
		v681 = v681 - int32(-64)
		v682 = v694
		goto L137
	} else {
		goto L142
	}
L142:
	;
	goto L138
L143:
	;
	return int32(0)
L144:
	;
	goto L145
L145:
	;
	v713 = v705
	goto L147
L146:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 4, 4)))
	if base.Ui32(v808) <= base.Ui32(v809) {
		goto L166
	} else {
		goto L167
	}
L147:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722+v713<<(uint(int32(2))%32))), 0, 4)))
	v727 = F__ZN7handler13ha_index_initEjb(m, v726, l1, v3)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L17
	} else {
		goto L149
	}
L148:
	;
	return int32(0)
L149:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v731 = v729 + int32(168)
	if v727 != 0 {
		goto L146
	} else {
		goto L150
	}
L150:
	;
	v736 = int32(-1)
	v738 = v713 + int32(1)
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 16, 4)))
	if base.Ui32(v739) <= base.Ui32(v738) {
		v791 = v736
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v800) < base.Ui32(v801) {
		v713 = v800
		goto L147
	} else {
		goto L164
	}
L152:
	;
	v800 = v791
	goto L151
L153:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	v746 = v741 + int32(base.Ui32(v738)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v747 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 8)))
	v751 = v747 & (int64(-1) << (uint(base.I64_extend_i32_u(v738)) % 64))
	if v751 == int64(0) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 4, 4)))
	v757 = v746 + int32(8)
	v758 = v738
	goto L157
L155:
	;
	goto L156
L156:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v751)>>(uint(base.I64_extend_i32_u(v738&int32(63)))%64)))&int32(1) != 0 {
		goto L161
	} else {
		goto L162
	}
L157:
	;
	if base.Ui32(v754) < base.Ui32(v757) {
		v791 = v736
		goto L152
	} else {
		goto L159
	}
L158:
	;
	v800 = base.I32_wrap_i64(base.I64_ctz(v766)) | v765&int32(-64)
	goto L151
L159:
	;
	v765 = v758 - int32(-64)
	v766 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 8)))
	if v766 == int64(0) {
		v757 = v757 + int32(8)
		v758 = v765
		goto L157
	} else {
		goto L160
	}
L160:
	;
	goto L158
L161:
	;
	v800 = v738
	goto L151
L162:
	;
	goto L163
L163:
	;
	v791 = base.I32_wrap_i64(base.I64_ctz(v751)) | v738&int32(-64)
	goto L152
L164:
	;
	goto L148
L165:
	;
	if base.Ui32(v836) < base.Ui32(v713) {
		goto L175
	} else {
		goto L176
	}
L166:
	;
	v812 = int32(0)
	v813 = v808
	goto L169
L167:
	;
	goto L168
L168:
	;
	v836 = int32(-1)
	goto L165
L169:
	;
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 8)))
	if v816 != int64(0) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L168
L171:
	;
	v836 = base.I32_wrap_i64(base.I64_ctz(v816)) + v812
	goto L165
L172:
	;
	goto L173
L173:
	;
	v825 = v813 + int32(8)
	if base.Ui32(v825) <= base.Ui32(v809) {
		v812 = v812 - int32(-64)
		v813 = v825
		goto L169
	} else {
		goto L174
	}
L174:
	;
	goto L170
L175:
	;
	v843 = v836
	goto L178
L176:
	;
	goto L177
L177:
	;
	F__ZN12ha_partition29destroy_record_priority_queueEv(m, l0)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L17
	} else {
		goto L195
	}
L178:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850+v843<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 388, 4))) = int32(64)
	v857 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 404, 4))) = v857
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 352, 4))) = v857
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 332, 4))) = v857
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 0, 4)))
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 636, 4)))
	v865 = m.T0[v864].(func(*base.Module, int32) int32)(m, v854)
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L17
	} else {
		goto L180
	}
L179:
	;
	goto L177
L180:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v869 = v867 + int32(168)
	v874 = int32(-1)
	v876 = v843 + int32(1)
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 16, 4)))
	if base.Ui32(v877) <= base.Ui32(v876) {
		v929 = v874
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if base.Ui32(v938) < base.Ui32(v713) {
		v843 = v938
		goto L178
	} else {
		goto L194
	}
L182:
	;
	v938 = v929
	goto L181
L183:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4)))
	v884 = v879 + int32(base.Ui32(v876)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 8)))
	v889 = v885 & (int64(-1) << (uint(base.I64_extend_i32_u(v876)) % 64))
	if v889 == int64(0) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 4, 4)))
	v895 = v884 + int32(8)
	v896 = v876
	goto L187
L185:
	;
	goto L186
L186:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v889)>>(uint(base.I64_extend_i32_u(v876&int32(63)))%64)))&int32(1) != 0 {
		goto L191
	} else {
		goto L192
	}
L187:
	;
	if base.Ui32(v892) < base.Ui32(v895) {
		v929 = v874
		goto L182
	} else {
		goto L189
	}
L188:
	;
	v938 = base.I32_wrap_i64(base.I64_ctz(v904)) | v903&int32(-64)
	goto L181
L189:
	;
	v903 = v896 - int32(-64)
	v904 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 8)))
	if v904 == int64(0) {
		v895 = v895 + int32(8)
		v896 = v903
		goto L187
	} else {
		goto L190
	}
L190:
	;
	goto L188
L191:
	;
	v938 = v876
	goto L181
L192:
	;
	goto L193
L193:
	;
	v929 = base.I32_wrap_i64(base.I64_ctz(v889)) | v876&int32(-64)
	goto L182
L194:
	;
	goto L179
L195:
	;
	v960 = v727
	goto L85
}
func F__ZN12ha_partition12get_no_partsEPKcPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v4
	return int32(0)
}
func F__ZN12ha_partition12index_blocksEjjy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v70 int32
	_ = v70
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int64
	_ = v137
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int64
	_ = v177
	v5 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v10 = v8 + int32(168)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if base.Ui32(v14) <= base.Ui32(v15) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v37 = base.I64_extend_i32_u(v34)
	v39 = int64(1)
	if base.Ui32(v34) <= base.Ui32(int32(1)) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v18 = v5
	v19 = v14
	goto L5
L3:
	;
	v34 = v5
	goto L4
L4:
	;
	goto L1
L5:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 8)))
	v29 = base.I32_popcnt(base.I32_wrap_i64(v21)) + v18 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v21)>>(uint(int64(32))%64))))
	v31 = v19 + int32(8)
	if base.Ui32(v31) <= base.Ui32(v15) {
		v18 = v29
		v19 = v31
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v34 = v29
	goto L4
L7:
	;
	goto L6
L8:
	;
	v44 = v39
	goto L10
L9:
	;
	v44 = v37
	goto L10
L10:
	;
	v45 = base.I64_div_u_s(l3+v37-v39, v44)
	v46 = int64(0)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v49 = v47 + int32(168)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if base.Ui32(v53) <= base.Ui32(v54) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v81) < base.Ui32(v82) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v57 = int32(0)
	v58 = v53
	goto L15
L13:
	;
	goto L14
L14:
	;
	v81 = int32(-1)
	goto L11
L15:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 8)))
	if v61 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v81 = base.I32_wrap_i64(base.I64_ctz(v61)) + v57
	goto L11
L18:
	;
	goto L19
L19:
	;
	v70 = v58 + int32(8)
	if base.Ui32(v70) <= base.Ui32(v54) {
		v57 = v57 - int32(-64)
		v58 = v70
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v87 = v46
	v88 = v81
	goto L24
L22:
	;
	v177 = v46
	goto L23
L23:
	;
	return v177
L24:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v88<<(uint(int32(2))%32))), 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 64, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int32, int32, int64) int64)(m, v95, l1, l2, v45)
	mBase = m.M
	v99 = v98 + v87
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v102 = v100 + int32(168)
	v107 = int32(-1)
	v109 = v88 + int32(1)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
	if base.Ui32(v110) <= base.Ui32(v109) {
		v162 = v107
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v177 = v99
	goto L23
L26:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v171) < base.Ui32(v172) {
		v87 = v99
		v88 = v171
		goto L24
	} else {
		goto L39
	}
L27:
	;
	v171 = v162
	goto L26
L28:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v117 = v112 + int32(base.Ui32(v109)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 8)))
	v122 = v118 & (int64(-1) << (uint(base.I64_extend_i32_u(v109)) % 64))
	if v122 == int64(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v128 = v117 + int32(8)
	v129 = v109
	goto L32
L30:
	;
	goto L31
L31:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v122)>>(uint(base.I64_extend_i32_u(v109&int32(63)))%64)))&int32(1) != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if base.Ui32(v125) < base.Ui32(v128) {
		v162 = v107
		goto L27
	} else {
		goto L34
	}
L33:
	;
	v171 = base.I32_wrap_i64(base.I64_ctz(v137)) | v136&int32(-64)
	goto L26
L34:
	;
	v136 = v129 - int32(-64)
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8)))
	if v137 == int64(0) {
		v128 = v128 + int32(8)
		v129 = v136
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v171 = v109
	goto L26
L37:
	;
	goto L38
L38:
	;
	v162 = base.I32_wrap_i64(base.I64_ctz(v122)) | v109&int32(-64)
	goto L27
L39:
	;
	goto L25
}
func F__ZN12ha_partition17alter_table_flagsEy(m *base.Module, l0 int32, l1 int64) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 140, 4)))
	v5 = m.T0[v4].(func(*base.Module, int64) int64)(m, l1)
	mBase = m.M
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 608, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int64) int64)(m, v7, l1)
	mBase = m.M
	return v5 | v10
}
func F__ZN12ha_partition18re_create_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	v7, v7__h = 0x0, 0x0
	v11 = m.G0
	v13 = v11 - int32(768)
	m.G0 = v13
	v15 = m.G1
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(372))), 0, 4)))
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 220, 4))) = int32(18519724)
	v21, v21__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(224), v21, v21__h)
	v24 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 2))) = uint16(v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 600, 4))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 672, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 596, 4))) = v13 + int32(592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 592, 4))) = int32(18584248)
	base.Simd_p_v128_store(m, v13, int32(680), v7, v7__h)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9964, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = int32(16780264)
	if v37 == v24 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	m.G0 = v13 + int32(768)
	return v198
L3:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 1))))
	if v183 != int32(1) {
		v198 = v144
		goto L2
	} else {
		goto L40
	}
L4:
	;
	v198 = int32(1)
	goto L2
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 420, 4)))
	if base.Ui32(int32(199)) < base.Ui32(v43-int32(50600)) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4162, 1))))
	base.MemoryFill(m, v13-int32(-64), int32(0), int32(704))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4))) = v18
	goto L7
L7:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412564, 0, 4)))
	v61 = v13 + int32(616)
	v63 = int32(0)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v59, v61, int32(4096), v63, v63)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v161 = int32(m.ExcTag)
	v162 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 1))))
	if v165 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L10:
	;
	v67 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(16780264)
	v77 = v13 + int32(12)
	v79 = v13 + int32(36)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v86
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v90
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9964, 4))) = v13 + int32(12)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 760, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 764, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 772, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(36))), 0, 4)))
	v107 = F__Z22mysql_unpack_partitionP3THDPcjP5TABLEbP10handlertonPb(m, v18, v96, v97, v13+int32(56), int32(0), v104, v13+int32(35))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9964, 4))) = v38
	v124 = v13 + int32(12)
	v126 = v13 + int32(36)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4))) = v127
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v135
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v137
	goto L17
L13:
	;
	if v107 != 0 {
		v121 = int32(1)
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4)))
	if v111 != 0 {
		v121 = int32(0)
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v113 = F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj(m, v110, v18, l0, int32(0))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 24, 4)))
	v121 = v113 | base.B2i32(v116 == int32(0))
	goto L12
L17:
	;
	if v121 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v142 = F__ZN12ha_partition19create_handler_fileEPKc(m, l0, l1)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L9
	} else {
		goto L21
	}
L19:
	;
	v144 = int32(1)
	goto L20
L20:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 716, 4)))
	if v145 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v144 = v142
	goto L20
L22:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 160, 4)))
	F__Z10free_itemsP4Item(m, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L9
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4162, 1))) = uint8(v49)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 712, 4)))
	if v151 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L24
L26:
	;
	F__ZN11Query_arena10free_itemsEv(m, v151)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L9
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	F_free_root(m, v61, int32(0))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L9
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	goto L3
L31:
	;
	v168 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 1))) = uint8(v168)
	goto L34
L32:
	;
	goto L33
L33:
	;
	{
		m.ExcTag = uint32(v161)
		m.ExcVals[0] = uint64(v162)
		m.ExcPending = 1
	}
	goto L38
L34:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 224, 4)))
	F_my_free(m, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	return int32(0)
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v186 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 240, 1))) = uint8(v186)
	goto L41
L41:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 224, 4)))
	F_my_free(m, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v198 = v144
	goto L2
L43:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L38
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN12ha_partition20initialize_partitionEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v202 int64
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	v3 = int32(0)
	v12 = int32(1)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1469, 1))))
	if v13 == v12 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v222
L2:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 16, 8)))
	v192 = v186 + int32(4)
	v194 = v189
	goto L51
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 332, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 320, 4)))
	if v19 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v145 = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v146 == v145 {
		v222 = v145
		goto L1
	} else {
		goto L35
	}
L6:
	;
	v20 = v17
	goto L8
L7:
	;
	v20 = int32(1)
	goto L8
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4))) = v20 * v21
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v29 = v25<<(uint(int32(2))%32) + int32(4)
	v30 = F_alloc_root(m, l1, v29)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v144 != 0 {
		v222 = v12
		goto L1
	} else {
		goto L34
	}
L10:
	;
	return int32(0)
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4))) = v30
	if v30 == int32(0) {
		v144 = int32(1)
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4))) = v38
	if v29 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	base.MemoryFill(m, v30, int32(0), v29)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v48 = v3
	v52 = v3
	v53 = v24 + int32(16)
	goto L16
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v57 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395720, 0, 4)))
	if v126 == v128 {
		goto L31
	} else {
		goto L32
	}
L18:
	;
	v123 = v52 + int32(1)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 328, 4)))
	if base.Ui32(v123) < base.Ui32(v124) {
		v48 = v115
		v52 = v123
		v53 = v55
		goto L16
	} else {
		goto L30
	}
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 332, 4)))
	if v61 == int32(0) {
		v113 = v60
		v115 = v48
		goto L18
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4)))
	v98 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v96, l1, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L10
	} else {
		goto L28
	}
L22:
	;
	v72 = v48 << (uint(int32(2)) % 32)
	v73 = int32(0)
	goto L23
L23:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4)))
	v80 = F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m, v78, l1, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L10
	} else {
		goto L25
	}
L24:
	;
	v113 = v92
	v115 = v48 + v91
	goto L18
L25:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+v72)), 0, 4))) = v80
	if v80 == int32(0) {
		v144 = int32(1)
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v91 = v73 + int32(1)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 332, 4)))
	if base.Ui32(v91) < base.Ui32(v93) {
		v72 = v72 + int32(4)
		v73 = v91
		goto L23
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v48<<(uint(int32(2))%32))), 0, 4))) = v98
	if v98 == int32(0) {
		v144 = int32(1)
		goto L9
	} else {
		goto L29
	}
L29:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v113 = v110
	v115 = v48 + int32(1)
	goto L18
L30:
	;
	goto L17
L31:
	;
	v130 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1484, 1))) = uint8(v130)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v144 = int32(0)
	goto L9
L34:
	;
	goto L2
L35:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 368, 4)))
	if v149 == int32(0) {
		v222 = v145
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v152 != 0 {
		goto L2
	} else {
		goto L37
	}
L37:
	;
	v153 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, v149)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L10
	} else {
		goto L41
	}
L38:
	;
	v169 = int32(0)
	F_my_error(m, int32(1696), v169, v169)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L10
	} else {
		goto L50
	}
L39:
	;
	v159 = F__ZN12ha_partition19get_def_part_engineEPKc(m, l0, v149)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L10
	} else {
		goto L46
	}
L40:
	;
	v155 = F__ZN12ha_partition18re_create_par_fileEPKc(m, l0, v149)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L10
	} else {
		goto L42
	}
L41:
	;
	switch v153 {
	case 0:
		goto L39
	case 1:
		goto L40
	default:
		goto L38
	}
L42:
	;
	if v155 != 0 {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v157 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, v149)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L10
	} else {
		goto L44
	}
L44:
	;
	if v157 != 0 {
		goto L38
	} else {
		goto L45
	}
L45:
	;
	goto L39
L46:
	;
	if v159 == int32(0) {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v163 = F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m, l0, l1, v159)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L10
	} else {
		goto L48
	}
L48:
	;
	if v163 == int32(0) {
		goto L2
	} else {
		goto L49
	}
L49:
	;
	goto L38
L50:
	;
	return int32(1)
L51:
	;
	v202 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 8)))
	if v202 != v190 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4))) = int32(1)
	v222 = int32(0)
	goto L1
L53:
	;
	v205 = int32(0)
	F_my_error(m, int32(1497), v205, v205)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L10
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 256, 4))) = v211
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v213 != 0 {
		v192 = v192 + int32(4)
		v194 = v213
		goto L51
	} else {
		goto L57
	}
L56:
	;
	return int32(1)
L57:
	;
	goto L52
}
func F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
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
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	v26 = int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 328, 4)))
	if base.Ui32(v28) <= base.Ui32(v26) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = v26
	goto L3
L2:
	;
	v31 = v28
	goto L3
L3:
	;
	v32 = int32(1)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 332, 4)))
	if base.Ui32(v33) <= base.Ui32(v32) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v36 = v32
	goto L6
L5:
	;
	v36 = v33
	goto L6
L6:
	;
	v51 = v27 + int32(16)
	v53 = v5
	v56 = v5
	v57 = v5
	goto L8
L7:
	;
	m.G0 = v24 + int32(32)
	return v367
L8:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4280, 1))))
	if v67&int32(64) != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v367 = int32(0)
	goto L7
L10:
	;
	v359 = v53 + int32(1)
	if v359 != v31 {
		v51 = v64
		v53 = v359
		v56 = v56 + v33<<(uint(int32(2))%32)
		v57 = v33 + v57
		goto L8
	} else {
		goto L88
	}
L11:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 84, 4)))
	if v70 != int32(9) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v73 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L13
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 84, 4))) = int32(0)
	goto L10
L16:
	;
	v82 = v56
	v84 = v57
	v90 = v65 + int32(4)
	v93 = v36
	goto L19
L17:
	;
	goto L18
L18:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v53<<(uint(int32(2))%32))), 0, 4)))
	switch l3 - int32(1) {
	case 0:
		goto L64
	case 1:
		goto L63
	case 2:
		goto L62
	case 3:
		goto L61
	case 4:
		goto L60
	case 5:
		goto L59
	default:
		goto L57
	}
L19:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v82)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	switch l3 - int32(1) {
	case 0:
		goto L29
	case 1:
		goto L28
	case 2:
		goto L27
	case 3:
		goto L26
	case 4:
		goto L25
	case 5:
		goto L24
	default:
		goto L21
	}
L20:
	;
	goto L15
L21:
	;
	v203 = int32(1)
	v206 = v93 - v203
	if v206 != 0 {
		v82 = v82 + int32(4)
		v84 = v84 + v203
		v90 = v102
		v93 = v206
		goto L19
	} else {
		goto L55
	}
L22:
	;
	switch v149 + int32(7) {
	case 0, 6:
		goto L44
	case 1, 2, 3, 4, 5:
		goto L45
	default:
		goto L46
	}
L23:
	;
	if base.Ui32(v146) < base.Ui32(int32(2)) {
		goto L21
	} else {
		goto L43
	}
L24:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 392, 4)))
	v144 = m.T0[v143].(func(*base.Module, int32, int32, int32) int32)(m, v101, l1, l2)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L30
	} else {
		goto L42
	}
L25:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 388, 4)))
	v140 = m.T0[v139].(func(*base.Module, int32, int32, int32) int32)(m, v101, l1, l2)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L30
	} else {
		goto L41
	}
L26:
	;
	v124 = F__ZN7handler9ha_repairEP3THDP15st_ha_check_opt(m, v101, l1, l2)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L30
	} else {
		goto L37
	}
L27:
	;
	v110 = F__ZN7handler8ha_checkEP3THDP15st_ha_check_opt(m, v101, l1, l2)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L30
	} else {
		goto L33
	}
L28:
	;
	v108 = F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt(m, v101, l1, l2)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L30
	} else {
		goto L32
	}
L29:
	;
	v104 = F__ZN7handler11ha_optimizeEP3THDP15st_ha_check_opt(m, v101, l1, l2)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	v146 = v104
	goto L23
L32:
	;
	v146 = v108
	goto L23
L33:
	;
	if base.Ui32(int32(2)) < base.Ui32(v110+int32(1)) {
		v149 = v110
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v116&int32(66) == int32(0) {
		v146 = v110
		goto L23
	} else {
		goto L35
	}
L35:
	;
	v122 = F__ZN12ha_partition20check_misplaced_rowsEjb(m, l0, v84, int32(0))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L30
	} else {
		goto L36
	}
L36:
	;
	v146 = v122
	goto L23
L37:
	;
	if base.Ui32(int32(2)) < base.Ui32(v124+int32(1)) {
		v149 = v124
		goto L22
	} else {
		goto L38
	}
L38:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v130&int32(66) == int32(0) {
		v146 = v124
		goto L23
	} else {
		goto L39
	}
L39:
	;
	v136 = F__ZN12ha_partition20check_misplaced_rowsEjb(m, l0, v84, int32(1))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L30
	} else {
		goto L40
	}
L40:
	;
	v146 = v136
	goto L23
L41:
	;
	v146 = v140
	goto L23
L42:
	;
	v146 = v144
	goto L23
L43:
	;
	v149 = v146
	goto L22
L44:
	;
	v179 = v65
	v180 = v64
	goto L49
L45:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 344, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v157
	v168 = F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m, l1, int32(512), int32(1), v155, v156+int32(164), l3<<(uint(int32(3))%32)+int32(16069552), int32(8523391), v24)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L30
	} else {
		goto L48
	}
L46:
	;
	if v149 == int32(165) {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	goto L44
L49:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 84, 4)))
	if v193 == int32(9) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v367 = v149
	goto L7
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 84, 4))) = int32(0)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	if v199 != 0 {
		v179 = v199
		v180 = v198
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L50
L55:
	;
	goto L20
L56:
	;
	if v259 == int32(0) {
		goto L15
	} else {
		goto L78
	}
L57:
	;
	v259 = int32(0)
	goto L56
L58:
	;
	if v254 != int32(1) {
		v259 = v254
		goto L56
	} else {
		goto L77
	}
L59:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 392, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32, int32) int32)(m, v211, l1, l2)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L30
	} else {
		goto L76
	}
L60:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 388, 4)))
	v248 = m.T0[v247].(func(*base.Module, int32, int32, int32) int32)(m, v211, l1, l2)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L30
	} else {
		goto L75
	}
L61:
	;
	v232 = F__ZN7handler9ha_repairEP3THDP15st_ha_check_opt(m, v211, l1, l2)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L30
	} else {
		goto L71
	}
L62:
	;
	v218 = F__ZN7handler8ha_checkEP3THDP15st_ha_check_opt(m, v211, l1, l2)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L30
	} else {
		goto L67
	}
L63:
	;
	v216 = F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt(m, v211, l1, l2)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L30
	} else {
		goto L66
	}
L64:
	;
	v214 = F__ZN7handler11ha_optimizeEP3THDP15st_ha_check_opt(m, v211, l1, l2)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L30
	} else {
		goto L65
	}
L65:
	;
	v254 = v214
	goto L58
L66:
	;
	v254 = v216
	goto L58
L67:
	;
	if base.Ui32(int32(2)) < base.Ui32(v218+int32(1)) {
		v259 = v218
		goto L56
	} else {
		goto L68
	}
L68:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v224&int32(66) == int32(0) {
		v254 = v218
		goto L58
	} else {
		goto L69
	}
L69:
	;
	v230 = F__ZN12ha_partition20check_misplaced_rowsEjb(m, l0, v53, int32(0))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L30
	} else {
		goto L70
	}
L70:
	;
	v254 = v230
	goto L58
L71:
	;
	if base.Ui32(int32(2)) < base.Ui32(v232+int32(1)) {
		v259 = v232
		goto L56
	} else {
		goto L72
	}
L72:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	if v238&int32(66) == int32(0) {
		v254 = v232
		goto L58
	} else {
		goto L73
	}
L73:
	;
	v244 = F__ZN12ha_partition20check_misplaced_rowsEjb(m, l0, v53, int32(1))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L30
	} else {
		goto L74
	}
L74:
	;
	v254 = v244
	goto L58
L75:
	;
	v254 = v248
	goto L58
L76:
	;
	v254 = v252
	goto L58
L77:
	;
	goto L57
L78:
	;
	switch v259 + int32(7) {
	case 0, 6:
		goto L79
	default:
		goto L80
	}
L79:
	;
	v291 = v65
	v292 = v64
	goto L82
L80:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 344, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v267
	v280 = F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m, l1, int32(512), int32(1), v265, v266+int32(164), l3<<(uint(int32(3))%32)+int32(16069552), int32(8523422), v24+int32(16))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L30
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 84, 4)))
	if v305 == int32(9) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v367 = v259
	goto L7
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 84, 4))) = int32(0)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 4, 4)))
	if v311 != 0 {
		v291 = v311
		v292 = v310
		goto L82
	} else {
		goto L87
	}
L87:
	;
	goto L83
L88:
	;
	goto L9
}
func F__ZN12ha_partition21multi_range_read_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 float64
	_ = v67
	var v68 float64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v79 int32
	_ = v79
	var v82 float64
	_ = v82
	var v84 int32
	_ = v84
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v88, v88__h uint64
	_, _ = v88, v88__h
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v95 float64
	_ = v95
	var v96 float64
	_ = v96
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v103, v103__h uint64
	_, _ = v103, v103__h
	var v106 int32
	_ = v106
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	v9 = int32(0)
	v14 = m.G0
	v15 = int32(80)
	v16 = v14 - v15
	m.G0 = v16
	base.MemoryFill(m, v16, v9, v15)
	base.MemoryFill(m, l7, v9, v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4))) = v9
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v35 = v26
	v37 = v26
	goto L1
L1:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 168, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v45 = (v35 - v42) >> (uint(int32(2)) % 32)
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(base.Ui32(v45)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v51)>>(uint(base.I64_extend_i32_u(v45))%64))&int64(1)) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	m.G0 = v16 + int32(80)
	return int64(0)
L3:
	;
	goto L2
L4:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57-v42+v35)), 0, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	base.MemoryFill(m, v16, v60, int32(80))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 120, 4)))
	v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8)))
	v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 48, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = base.F64_mul(v67, v68)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 236, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int64)(m, v62, l1, l2, l3, l4, v71-v42+v35, l6, v16)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v122 = int32(4)
	v125 = v37 + v122
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v126 != 0 {
		v35 = v35 + v122
		v37 = v125
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int64(0)
L8:
	;
	if v76 != int64(0) {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v82
	v84 = int32(56)
	base.Simd_p_fx412(m, v16, l7)
	v91 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
	v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 72, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 72, 8))) = base.F64_add(v91, v92)
	v95 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
	v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 8))) = base.F64_add(v95, v96)
	v99 = int32(8)
	v106 = int32(40)
	base.Simd_p_fx413(m, v16, l7)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1692, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-v42+v35)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1704, 4))) = v113 + v117
	goto L6
L10:
	;
	goto L3
}
func F__ZN12ha_partition24was_semi_consistent_readEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+v3<<(uint(int32(2))%32))), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 352, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZN12ha_partition25can_use_for_auto_inc_initEv(m *base.Module, l0 int32) int32 {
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
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v8 = v7
	v9 = v4 + int32(4)
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 372, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v8)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v13
L3:
	;
	return int32(0)
L4:
	;
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v17 != 0 {
		v8 = v17
		v9 = v9 + int32(4)
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L2
L8:
	;
	goto L7
}
func F__ZN12ha_partition25change_partitions_to_openEP4ListI6StringE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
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
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1476, 4)))
	if v9 != 0 {
		v129 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v7 + int32(528)
	return v129
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1652, 4))) = l1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v12 = F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m, v11, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v12 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v129 = int32(1)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v17 != int32(2) {
		v129 = v3
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 1))))
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 168, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1672, 4)))
	v78 = int32(base.Ui32(v72+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	v79 = int32(0)
	if v78 == v79 {
		v103 = v79
		goto L23
	} else {
		goto L24
	}
L10:
	;
	goto L9
L11:
	;
	v23 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v25 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 132, 4)))
	if v44 == int32(0) {
		goto L10
	} else {
		goto L17
	}
L13:
	;
	v28 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 == int32(6) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v33 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 48, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v35 == int32(40) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v38 = F__ZNK7handler6ha_thdEv(m, l0)
	mBase = m.M
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v40 != int32(41) {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 184, 4)))
	if v48 == int32(0) {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v58 = int32(base.Ui32(v48+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v58 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4)))
	base.MemoryFill(m, v59, int32(255), v58)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 8))) = v63 ^ int64(-1)
	goto L10
L22:
	;
	if v103 == int32(0) {
		v129 = v3
		goto L1
	} else {
		goto L31
	}
L23:
	;
	goto L22
L24:
	;
	v84 = v69
	v85 = v71
	v86 = v78
	goto L25
L25:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v90 == v91 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v103 = v90 - v91
	goto L23
L27:
	;
	v93 = int32(1)
	v98 = v86 - v93
	if v98 != 0 {
		v84 = v84 + v93
		v85 = v85 + v93
		v86 = v98
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v103 = v79
	goto L23
L31:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 368, 4)))
	v111 = F__ZN12ha_partition13read_par_fileEPKc(m, l0, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	if v111 != 0 {
		v129 = v111
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v113 = F__ZN12ha_partition20open_read_partitionsEPcm(m, l0, v7)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	if v113 != 0 {
		v129 = v113
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4)))
	if v115 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v115, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F_free_root(m, l0+int32(1256), int32(1))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L3
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v124 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1292, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v124
	v129 = v124
	goto L1
}
func F__ZN12ha_partition26check_if_incompatible_dataEP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	v10 = m.G0
	v12 = v10 - int32(336)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	base.MemoryCopy(m, v12+int32(8), l1, int32(328))
	v27 = int32(0)
	v28 = int32(18549232)
	v29 = v14 + int32(16)
	goto L2
L1:
	;
	m.G0 = v12 + int32(336)
	return v74
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v33 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v74 = int32(1)
	goto L1
L4:
	;
	v36 = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v38 == v36 {
		v74 = v36
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v44 = v33
	v45 = v32
	v46 = v29
	goto L6
L6:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 72, 8)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 184, 4))) = v49
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 8))) = v48
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v27)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 584, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32, int32) int32)(m, v56, v12+int32(8), l2)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v42 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v43 = v42
	goto L10
L9:
	;
	v43 = v38
	goto L10
L10:
	;
	v44 = v43
	v45 = v41
	v46 = v37
	goto L6
L11:
	;
	return int32(0)
L12:
	;
	if v61 == int32(0) {
		v27 = v27 + int32(4)
		v28 = v45
		v29 = v46
		goto L2
	} else {
		goto L13
	}
L13:
	;
	goto L3
}
func F__ZN12ha_partition27partition_index_scan_methodEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1684, 4)))
	return v2
}
func F__ZN12ha_partition5checkEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m, l0, l1, l2, int32(3))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_partition5closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int64
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	F__ZN12ha_partition29destroy_record_priority_queueEv(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 4)))
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v18 = v15
	goto L6
L4:
	;
	goto L5
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v40 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	F_my_free(m, v18)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 4))) = v26
	if v26 != 0 {
		v18 = v26
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v43 = v40
	v44 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L23
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v44<<(uint(int32(2))%32))), 0, 4)))
	if v55 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v57 = v55
	goto L18
L16:
	;
	v72 = v43
	goto L17
L17:
	;
	v81 = v44 + int32(1)
	if base.Ui32(v81) < base.Ui32(v72) {
		v43 = v72
		v44 = v81
		goto L13
	} else {
		goto L22
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	F_my_free(m, v57)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L20
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v72 = v69
	goto L17
L20:
	;
	if v66 != 0 {
		v57 = v66
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L14
L23:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4)))
	if v103 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4)))
	F_my_free(m, v119)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L1
	} else {
		goto L37
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4))) = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1760, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v107 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	F_my_free(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L31
	}
L29:
	;
	v111 = v103
	goto L30
L30:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	if v112 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v111 = v110
	goto L30
L32:
	;
	F_my_free(m, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	v116 = v111
	goto L34
L34:
	;
	F_my_free(m, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L1
	} else {
		goto L36
	}
L35:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1764, 4)))
	v116 = v115
	goto L34
L36:
	;
	goto L23
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1748, 4))) = int32(0)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1696, 4)))
	if v124 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F_my_free(m, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L1
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v130 = l0 + int32(1712)
	v132 = l0 + int32(1624)
	v134 = l0 + int32(1600)
	v136 = l0 + int32(1552)
	v138 = l0 + int32(1504)
	v140 = l0 + int32(1656)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v143 = v141
	v144 = v141
	goto L42
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1696, 8))) = int64(0)
	goto L40
L42:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1656, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v156 = (v143 - v153) >> (uint(int32(2)) % 32)
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(base.Ui32(v156)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v162)>>(uint(base.I64_extend_i32_u(v156))%64))&int64(1)) != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	F_my_bitmap_free(m, v138)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L1
	} else {
		goto L49
	}
L44:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v169 = F__ZN7handler8ha_closeEv(m, v168)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v171 = int32(4)
	v174 = v144 + v171
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	if v175 != 0 {
		v143 = v143 + v171
		v144 = v174
		goto L42
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	goto L43
L49:
	;
	F_my_bitmap_free(m, v136)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	F_my_bitmap_free(m, v134)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	F_my_bitmap_free(m, v132)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	F_my_bitmap_free(m, v140)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	F_my_bitmap_free(m, v130)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v188 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4))) = int32(3)
	return int32(0)
L56:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v191 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v197 = v191
	v198 = v188 + int32(4)
	goto L58
L58:
	;
	v206 = F__ZN7handler8ha_closeEv(m, v197)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L1
	} else {
		goto L60
	}
L59:
	;
	F_my_bitmap_free(m, v138)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L1
	} else {
		goto L62
	}
L60:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	if v208 != 0 {
		v197 = v208
		v198 = v198 + int32(4)
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	F_my_bitmap_free(m, v136)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L1
	} else {
		goto L63
	}
L63:
	;
	F_my_bitmap_free(m, v134)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	F_my_bitmap_free(m, v132)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	F_my_bitmap_free(m, v140)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L1
	} else {
		goto L66
	}
L66:
	;
	F_my_bitmap_free(m, v130)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L1
	} else {
		goto L67
	}
L67:
	;
	goto L55
}
func F__ZN12ha_partition7ft_initEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v29 int64
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v176 int64
	_ = v176
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v199 int32
	_ = v199
	var v202 int64
	_ = v202
	var v207 int64
	_ = v207
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v236 int32
	_ = v236
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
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
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v303 int64
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v389 int64
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v454 int64
	_ = v454
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v536 int64
	_ = v536
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v8 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v215 = v213 + int32(168)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 4)))
	if base.Ui32(v219) <= base.Ui32(v220) {
		goto L50
	} else {
		goto L51
	}
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v13 = v11 + int32(112)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 340, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v22 = v21
	v23 = v20
	goto L4
L3:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 336, 4)))
	if v43 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	if base.Ui32(v19) < base.Ui32(v22) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v43 = int32(1)
	goto L3
L6:
	;
	v43 = int32(0)
	goto L3
L7:
	;
	goto L8
L8:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	v31 = int32(8)
	if v29&v30 == int64(0) {
		v22 = v22 + v31
		v23 = v23 + v31
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	if v46 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v67 = v65 + int32(112)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v79 = int32(63)
	v81 = int32(6)
	v82 = int32(base.Ui32(v78+v79) >> (uint(v81) % 32))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	v87 = int32(base.Ui32(v83+v79) >> (uint(v81) % 32))
	if base.Ui32(v82) < base.Ui32(v87) {
		goto L19
	} else {
		goto L20
	}
L13:
	;
	v56 = int32(base.Ui32(v46+int32(63))>>(uint(int32(3))%32))&int32(536870904) - int32(8)
	if v56 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	base.MemoryFill(m, v57, int32(255), v56)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v61 ^ int64(-1)
	goto L1
L17:
	;
	goto L1
L18:
	;
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 8)))
	if base.Ui32(v78) < base.Ui32(v83) {
		goto L42
	} else {
		goto L43
	}
L19:
	;
	v89 = v82
	goto L21
L20:
	;
	v89 = v87
	goto L21
L21:
	;
	if base.Ui32(v89) < base.Ui32(int32(2)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v185 = v77
	v186 = v76
	goto L18
L23:
	;
	goto L24
L24:
	;
	v93 = v76 ^ int32(-1)
	v96 = v76 + v89<<(uint(int32(3))%32)
	v97 = int32(8)
	v98 = v96 - v97
	v100 = v76 + v97
	if base.Ui32(v100) < base.Ui32(v98) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v166 = v156
	v167 = v157
	goto L39
L26:
	;
	v156 = v77
	v157 = v76
	goto L25
L27:
	;
	v102 = v98
	goto L29
L28:
	;
	v102 = v100
	goto L29
L29:
	;
	v103 = v93 + v102
	if base.Ui32(v103) < base.Ui32(int32(152)) {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v107 = v96 - int32(8)
	if base.Ui32(v100) < base.Ui32(v107) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v109 = v107
	goto L33
L32:
	;
	v109 = v100
	goto L33
L33:
	;
	v114 = (v109+v93)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v76) < base.Ui32(v77+v114))&base.B2i32(base.Ui32(v77) < base.Ui32(v114+v76)) != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	v120 = int32(3)
	v123 = int32(base.Ui32(v103)>>(uint(v120)%32)) + int32(1)
	v125 = v123 & int32(1073741822)
	v127 = v125 << (uint(v120) % 32)
	v128 = v77 + v127
	v129 = v127 + v76
	v132 = v76
	v133 = v77
	v134 = v125
	goto L35
L35:
	;
	v140 = int32(0)
	base.Simd_p_fx108(m, v132, v133)
	v147 = int32(16)
	v152 = v134 - int32(2)
	if v152 != 0 {
		v132 = v132 + v147
		v133 = v133 + v147
		v134 = v152
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v125 == v123 {
		v185 = v128
		v186 = v129
		goto L18
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	v156 = v128
	v157 = v129
	goto L25
L39:
	;
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8)))
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 8))) = v176 | v177
	v180 = int32(8)
	v181 = v166 + v180
	v183 = v167 + v180
	if base.Ui32(v183) < base.Ui32(v98) {
		v166 = v181
		v167 = v183
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v185 = v181
	v186 = v183
	goto L18
L41:
	;
	goto L40
L42:
	;
	v199 = v78
	goto L44
L43:
	;
	v199 = v83
	goto L44
L44:
	;
	v202 = int64(-1)
	if v199&int32(63) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v207 = int64(-1)<<(uint(base.I64_extend_i32_u(v199))%64) ^ v202
	goto L47
L46:
	;
	v207 = v202
	goto L47
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v195 | v196&v207
	goto L17
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	return v566
L49:
	;
	if v247 == int32(-1) {
		goto L59
	} else {
		goto L60
	}
L50:
	;
	v223 = int32(0)
	v224 = v219
	goto L53
L51:
	;
	goto L52
L52:
	;
	v247 = int32(-1)
	goto L49
L53:
	;
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
	if v227 != int64(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	v247 = base.I32_wrap_i64(base.I64_ctz(v227)) + v223
	goto L49
L56:
	;
	goto L57
L57:
	;
	v236 = v224 + int32(8)
	if base.Ui32(v236) <= base.Ui32(v220) {
		v223 = v223 - int32(-64)
		v224 = v236
		goto L53
	} else {
		goto L58
	}
L58:
	;
	goto L54
L59:
	;
	v566 = int32(0)
	goto L48
L60:
	;
	goto L61
L61:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v250 == int32(1) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(8)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v247) < base.Ui32(v436) {
		goto L108
	} else {
		goto L109
	}
L63:
	;
	v253 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v253)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	if v255 == v253 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4)))
	if v343 == int32(1) {
		goto L87
	} else {
		goto L88
	}
L66:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v258 == int32(-1) {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	v339 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v339)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1332, 4))) = int32(0)
	goto L62
L69:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v286 = v284
	v287 = v284
	goto L77
L70:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v261 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v264&int32(1) == int32(0) {
		goto L69
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v258<<(uint(int32(2))%32))), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 340, 4)))
	v277 = m.T0[v276].(func(*base.Module, int32, int32) int32)(m, v273, int32(4))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L73
L75:
	;
	return int32(0)
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L69
L77:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 168, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v297 = (v286 - v294) >> (uint(int32(2)) % 32)
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+int32(base.Ui32(v297)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v303)>>(uint(base.I64_extend_i32_u(v297))%64))&int64(1) == int64(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L68
L79:
	;
	v323 = int32(4)
	v326 = v287 + v323
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	if v327 != 0 {
		v286 = v286 + v323
		v287 = v326
		goto L77
	} else {
		goto L86
	}
L80:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v312 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 276, 4)))
	v316 = m.T0[v315].(func(*base.Module, int32) int32)(m, v310)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L75
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 272, 4)))
	m.T0[v318].(func(*base.Module, int32))(m, v310)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L75
	} else {
		goto L85
	}
L84:
	;
	goto L79
L85:
	;
	goto L79
L86:
	;
	goto L78
L87:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	if v346 == int32(-1) {
		goto L90
	} else {
		goto L91
	}
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1332, 4))) = int32(0)
	goto L62
L90:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v372 = v370
	v373 = v370
	goto L97
L91:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v349 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v352&int32(1) == int32(0) {
		goto L90
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357+v346<<(uint(int32(2))%32))), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 340, 4)))
	v365 = m.T0[v364].(func(*base.Module, int32, int32) int32)(m, v361, int32(4))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L75
	} else {
		goto L96
	}
L95:
	;
	goto L94
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L90
L97:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 168, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v383 = (v372 - v380) >> (uint(int32(2)) % 32)
	v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+int32(base.Ui32(v383)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v389)>>(uint(base.I64_extend_i32_u(v383))%64))&int64(1) == int64(0) {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L89
L99:
	;
	v409 = int32(4)
	v412 = v373 + v409
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v413 != 0 {
		v372 = v372 + v409
		v373 = v412
		goto L97
	} else {
		goto L106
	}
L100:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4)))
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v398 == int32(1) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 276, 4)))
	v402 = m.T0[v401].(func(*base.Module, int32) int32)(m, v396)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L75
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 272, 4)))
	m.T0[v404].(func(*base.Module, int32))(m, v396)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L75
	} else {
		goto L105
	}
L104:
	;
	goto L99
L105:
	;
	goto L99
L106:
	;
	goto L98
L107:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v496 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L108:
	;
	v441 = v247
	v442 = v247 << (uint(int32(2)) % 32)
	v443 = v436
	goto L111
L109:
	;
	v482 = v436
	goto L110
L110:
	;
	v486 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1473, 1))) = uint8(v486)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1424, 4))) = v486
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v482 - v486
	return int32(0)
L111:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 168, 4)))
	v454 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+int32(base.Ui32(v441)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v454)>>(uint(base.I64_extend_i32_u(v441))%64))&int64(1)) != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v482 = v473
	goto L110
L113:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+v442)), 0, 4)))
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v466 != 0 {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	v473 = v443
	goto L115
L115:
	;
	v477 = v441 + int32(1)
	if base.Ui32(v477) < base.Ui32(v473) {
		v441 = v477
		v442 = v442 + int32(4)
		v443 = v473
		goto L111
	} else {
		goto L121
	}
L116:
	;
	v467 = int32(268)
	goto L118
L117:
	;
	v467 = int32(264)
	goto L118
L118:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463+v467)), 0, 4)))
	v470 = m.T0[v469].(func(*base.Module, int32) int32)(m, v462)
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L75
	} else {
		goto L119
	}
L119:
	;
	if v470 != 0 {
		goto L107
	} else {
		goto L120
	}
L120:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v473 = v472
	goto L115
L121:
	;
	goto L112
L122:
	;
	v518 = v441 - int32(1)
	if v518 < v247 {
		v566 = v470
		goto L48
	} else {
		goto L128
	}
L123:
	;
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v499&int32(1) == int32(0) {
		goto L122
	} else {
		goto L126
	}
L124:
	;
	goto L125
L125:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504+v247<<(uint(int32(2))%32))), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 340, 4)))
	v512 = m.T0[v511].(func(*base.Module, int32, int32) int32)(m, v508, int32(4))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L75
	} else {
		goto L127
	}
L126:
	;
	goto L125
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L122
L128:
	;
	v523 = v518
	v524 = v442 - int32(4)
	goto L129
L129:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 168, 4)))
	v536 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(base.Ui32(v523)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v536)>>(uint(base.I64_extend_i32_u(v523))%64))&int64(1) == int64(0) {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v566 = v470
	goto L48
L131:
	;
	v561 = v523 - int32(1)
	if v247 <= v561 {
		v523 = v561
		v524 = v524 - int32(4)
		goto L129
	} else {
		goto L138
	}
L132:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543+v524)), 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v547 == int32(1) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 276, 4)))
	v551 = m.T0[v550].(func(*base.Module, int32) int32)(m, v545)
	mBase = m.M
	v552 = m.ExcPending
	if v552 != 0 {
		goto L75
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 272, 4)))
	m.T0[v553].(func(*base.Module, int32))(m, v545)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L75
	} else {
		goto L137
	}
L136:
	;
	goto L131
L137:
	;
	goto L131
L138:
	;
	goto L130
}
func F__ZN12ha_partition7rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 3528, 4))) = v8 - int32(1)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v14 = int32(2)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v13<<(uint(v14)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v13
	v21 = F__ZN7handler10ha_rnd_posEPhS0_(m, v17, l1, l2+v14)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		return v21
	}
}
func F__ZN12ha_partition8truncateEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = int64(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v17 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v17)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v19 != int32(1) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 552, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v10 = F___pthread_mutex_lock(m, v7+int32(8))
	mBase = m.M
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v11)
	goto L1
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v35 = v34
	v36 = v31 + int32(4)
	goto L7
L5:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v22&int32(1) != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v25)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v30 = F___pthread_mutex_unlock(m, v27+int32(8))
	mBase = m.M
	goto L4
L7:
	;
	v38 = F__ZN7handler11ha_truncateEv(m, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	return v38
L9:
	;
	return int32(0)
L10:
	;
	if v38 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v44 != 0 {
		v35 = v44
		v36 = v36 + int32(4)
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L8
L14:
	;
	goto L13
}
func F__ZN12ha_partition9index_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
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
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = v12
	v15 = v9 + int32(4)
	v16 = int32(0)
	goto L1
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 404, 4)))
	switch v17 - int32(1) {
	case 0:
		goto L6
	case 1:
		goto L5
	default:
		v44 = v16
		goto L3
	}
L2:
	;
	F__ZN12ha_partition29destroy_record_priority_queueEv(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L13
	}
L3:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v45 != 0 {
		v14 = v45
		v15 = v15 + int32(4)
		v16 = v44
		goto L1
	} else {
		goto L12
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v35)), 0, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 404, 4))) = v29
	v34 = int32(644)
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 388, 4))) = int32(64)
	v22 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 404, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 332, 4))) = v22
	v34 = int32(636)
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v42 = v38
	goto L11
L10:
	;
	v42 = v16
	goto L11
L11:
	;
	v44 = v42
	goto L3
L12:
	;
	goto L2
L13:
	;
	return v44
}
