package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 42, 1))))
	if v7 < int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v11 = l1 - int32(5)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	v14 = v12 | int32(32)
	if v12 == v14 {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v123 = l1 - int32(6)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m, l2, l0, v123, v124|int32(32))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L9
	} else {
		goto L31
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v14)
	F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t(m, l0, l1, int32(1), l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v14)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v27) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	return
L10:
	;
	return
L11:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v101&int32(1) != 0 {
		goto L1
	} else {
		goto L29
	}
L12:
	;
	v30 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v30))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v35 = v33 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v35)
	if v33&int32(3) == int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	goto L11
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v41 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v49 = v46
	v50 = v41 << (uint(int32(3)) % 32)
	goto L18
L18:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v53 != l0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L15
L20:
	;
	v85 = int32(8)
	v88 = v50 - v85
	if v88 != 0 {
		v49 = v49 + v85
		v50 = v88
		goto L18
	} else {
		goto L28
	}
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 4)))
	if v57&int32(6) == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if v57&int32(16) != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 4))) = v57 | int32(16)
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v69&int32(8) != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v73 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v73) < base.Ui64(int64(2)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v81 = int32(8)
	goto L27
L26:
	;
	v81 = int32(0)
	goto L27
L27:
	;
	v82 = v74&int32(247) | v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v82)
	goto L11
L28:
	;
	goto L19
L29:
	;
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v105 = int32(1)
	v107 = v11 - v22
	v110 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v104, l0, v105, v105, v107&int32(65535))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L9
	} else {
		goto L30
	}
L30:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v112)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 516, 4))) = v110 - v114 - int32(7)
	v120 = v107 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v120)
	return
L31:
	;
	goto L1
}
func F__Z19fts0b_create_bufferP8_IO_FILEiPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	v9 = F___wrap_malloc(m, int32(48))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(16384)
			v16 = F___wrap_malloc(m, int32(16386))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v16
				if v16 == int32(0) {
					if v9 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, v9)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, v9)
					mBase = m.M
					F__ZL14yy_fatal_errorPKcPv_1(m, int32(8892950))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v21 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v21
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v23
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v23)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v16
					v32 = m.G1
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v33 == v23 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(1)
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v39 = v33 + v36<<(uint(int32(2))%32)
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						if v40 == v9 {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v42
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v45
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v51)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v57<<(uint(int32(2))%32))), 0, 4)))
						if v9 == v61 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(1)
						}
					}
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v90
					return v9
				}
			}
		} else {
			F__ZL14yy_fatal_errorPKcPv_1(m, int32(8892950))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z19get_qsort_sort_costyb(m *base.Module, l0 int64) float64 {
	var v3 float64
	_ = v3
	var v8 float64
	_ = v8
	v3 = base.F64_convert_i64_u(l0)
	v8 = F_log2(m, base.F64_add(v3, float64(1)))
	return base.F64_mul(base.F64_mul(v3, float64(2.7046e-06)), v8)
}
func F__Z19init_update_queriesv(m *base.Module) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h
	mBase := m.M
	_ = mBase
	var v1, v1__h uint64
	_, _ = v1, v1__h
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78, v78__h uint64
	_, _ = v78, v78__h
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91, v91__h uint64
	_, _ = v91, v91__h
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v127, v127__h uint64
	_, _ = v127, v127__h
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v158, v158__h uint64
	_, _ = v158, v158__h
	var v161 int32
	_ = v161
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v237 int32
	_ = v237
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v246 int32
	_ = v246
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261, v261__h uint64
	_, _ = v261, v261__h
	var v268, v268__h uint64
	_, _ = v268, v268__h
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v275, v275__h uint64
	_, _ = v275, v275__h
	var v283, v283__h uint64
	_, _ = v283, v283__h
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v290 int32
	_ = v290
	var v294, v294__h uint64
	_, _ = v294, v294__h
	var v299 int32
	_ = v299
	var v306, v306__h uint64
	_, _ = v306, v306__h
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v329, v329__h uint64
	_, _ = v329, v329__h
	var v334 int32
	_ = v334
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v343, v343__h uint64
	_, _ = v343, v343__h
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v363, v363__h uint64
	_, _ = v363, v363__h
	var v368 int32
	_ = v368
	var v369, v369__h uint64
	_, _ = v369, v369__h
	var v375 int32
	_ = v375
	var v376, v376__h uint64
	_, _ = v376, v376__h
	var v380 int32
	_ = v380
	var v383, v383__h uint64
	_, _ = v383, v383__h
	var v391 int32
	_ = v391
	var v392, v392__h uint64
	_, _ = v392, v392__h
	v1, v1__h = 0x0, 0x0
	v3 = int32(0)
	base.MemoryFill(m, int32(27474416), v3, int32(1008))
	v10 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474436, 0, 4))) = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474456, 0, 8))) = int64(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474448, 0, 4))) = v3
	base.MemoryFill(m, int32(27474528), v3, int32(872))
	base.Simd_p_v128_store(m, int32(27474400), v3, v1, v1__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474500, 0, 8))) = int64(8589934594)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474484, 0, 8))) = int64(8589934592)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474512, 0, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474492, 0, 4))) = v3
	base.MemoryFill(m, int32(27473872), v3, int32(524))
	v42 = int32(27474344)
	v43, v43__h = 0xc1000000c1, 0xc1000000c1
	base.Simd_p_v128_store(m, v42, v3, v43, v43__h)
	v46 = int32(27473888)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27473888, 0, 8))) = int64(36029625956040897)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27473776, 0, 8))) = int64(18015227438170321)
	v52 = int32(27474248)
	v53 = int32(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474248, 0, 4))) = v53
	v55 = int32(27473988)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473988, 0, 4))) = int32(524481)
	v58 = int32(27473896)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473896, 0, 4))) = int32(8388801)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474232, 0, 4))) = int32(193)
	v64 = int32(27474224)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474224, 0, 8))) = int64(828928688321)
	v67 = int32(27474140)
	v68, v68__h = 0xc1000000e1, 0xc1000000c1
	base.Simd_p_v128_store(m, v67, v3, v68, v68__h)
	v71 = int32(27473784)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473784, 0, 4))) = int32(524483)
	v74 = int32(27474028)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474028, 0, 8))) = int64(5719801238409761)
	v77 = int32(27473760)
	v78, v78__h = 0x32522100145221, 0x110522100025221
	base.Simd_p_v128_store(m, v77, v3, v78, v78__h)
	v82 = int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474240, 0, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474120, 0, 4))) = v82
	v87 = int32(27474040)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474040, 0, 4))) = int32(16928)
	v90 = int32(27473744)
	v91, v91__h = 0x4002e300005220, 0xa00d3000800c3
	base.Simd_p_v128_store(m, v90, v3, v91, v91__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474008, 0, 4))) = v82
	v98 = int64(17179869188)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474056, 0, 8))) = v98
	v101 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474036, 0, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474024, 0, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474004, 0, 4))) = v101
	v110 = int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474044, 0, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474052, 0, 4))) = v110
	v116, v116__h = 0x2400000024, 0x400000004
	base.Simd_p_v128_store(m, int32(27473804), v3, v116, v116__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474284, 0, 8))) = v98
	v123, v123__h = 0x400000004, 0x2400000024
	base.Simd_p_v128_store(m, int32(27473836), v3, v123, v123__h)
	v127, v127__h = 0x400000004, 0x400000004
	base.Simd_p_v128_store(m, int32(27473820), v3, v127, v127__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474116, 0, 4))) = v101
	base.Simd_p_v128_store(m, int32(27474360), v3, v123, v123__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474124, 0, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474376, 0, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474236, 0, 4))) = v101
	v146, v146__h = 0x20400000004, 0x400000004
	base.Simd_p_v128_store(m, int32(27474196), v3, v146, v146__h)
	v150, v150__h = 0x2c00000024, 0x2400000024
	base.Simd_p_v128_store(m, int32(27473788), v3, v150, v150__h)
	v154, v154__h = 0x2c00000004, 0x2022300000024
	base.Simd_p_v128_store(m, int32(27473852), v3, v154, v154__h)
	v158, v158__h = 0x400000004, 0xc1000000c1
	base.Simd_p_v128_store(m, int32(27474180), v3, v158, v158__h)
	v161 = int32(27474100)
	v162, v162__h = 0xc1000000c1, 0x4000000c1
	base.Simd_p_v128_store(m, v161, v3, v162, v162__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474132, 0, 4))) = int32(512)
	v169, v169__h = 0x4100e100000200, 0x4800d1004000c1
	base.Simd_p_v128_store(m, int32(27474328), v3, v169, v169__h)
	base.Simd_p_v128_store(m, int32(27474296), v3, v43, v43__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27474380, 0, 8))) = int64(824633721024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473992, 0, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473940, 0, 4))) = v53
	v184 = int32(27473952)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473952, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473952, 0, 4))) = v186 | int32(65536)
	v190 = int32(27473864)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473864, 0, 4)))
	v193 = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473864, 0, 4))) = v192 | v193
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473760, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473760, 0, 4))) = v198 | v193
	v205, v205__h = base.Simd_p_v128_load64_zero(m, v3, v74)
	__sv1, __sv1__h = base.Simd_p_v128_or(v205, v205__h, 0x40000000400, 0x40000000400)
	base.Simd_p_v128_store64_lane(m, v3, v74, v3, __sv1, __sv1__h)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473784, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473868, 0, 4))) = int32(83680)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474040, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474040, 0, 4))) = v218 | v193
	v222 = int32(27474012)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474012, 0, 4)))
	v225, v225__h = 0xc100000402, 0x4620000000c1
	base.Simd_p_v128_store(m, int32(27474084), v3, v225, v225__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474012, 0, 4))) = v223 | v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473948, 0, 4))) = int32(527570)
	v237 = int32(27473932)
	v238, v238__h = base.Simd_p_v128_load64_zero(m, v3, v237)
	__sv2, __sv2__h = base.Simd_p_v128_or(v238, v238__h, 0xc0000000c00, 0xc0000000c00)
	base.Simd_p_v128_store64_lane(m, v3, v237, v3, __sv2, __sv2__h)
	v246 = int32(27474332)
	v247, v247__h = base.Simd_p_v128_load64_zero(m, v3, v246)
	__sv3, __sv3__h = base.Simd_p_v128_or(v247, v247__h, 0x1880000008c00, 0x0)
	base.Simd_p_v128_store64_lane(m, v3, v246, v3, __sv3, __sv3__h)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473988, 0, 4)))
	v256 = int32(32768)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473988, 0, 4))) = v255 | v256
	v261, v261__h = base.Simd_p_v128_load(m, v90, v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473784, 0, 4))) = v212 | int32(101376)
	v274, v274__h = base.Simd_p_fx403(m, v261, v261__h, 0x8c0000000400, 0x18c0000018c00)
	v275, v275__h = 0x800000008000, 0x800000008000
	__sv4, __sv4__h = base.Simd_p_v128_or(v274, v274__h, v275, v275__h)
	base.Simd_p_v128_store64_lane(m, v3, v46, v3, __sv4, __sv4__h)
	base.Simd_p_fx404(m, v275, v275__h)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474248, 0, 4)))
	v294, v294__h = base.Simd_p_i32x4_replace_lane(0x4, 0x400000004, int32(1), v290|v256)
	base.Simd_p_v128_store(m, int32(27474244), v3, v294, v294__h)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473896, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473896, 0, 4))) = v299 | v256
	base.Simd_p_fx405(m, v275, v275__h)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474224, 0, 4)))
	v313 = int32(27474228)
	v314, v314__h = base.Simd_p_v128_load64_zero(m, v3, v313)
	v316, v316__h = 0x400000200, 0x4000080c1
	base.Simd_p_v128_store(m, int32(27474312), v3, v316, v316__h)
	__sv5, __sv5__h = base.Simd_p_v128_or(v314, v314__h, v275, v275__h)
	base.Simd_p_v128_store64_lane(m, v3, v313, v3, __sv5, __sv5__h)
	v329, v329__h = base.Simd_p_i32x4_replace_lane(0x80c1000080c1, 0x80c1, v10, v311|v256)
	base.Simd_p_v128_store(m, int32(27474212), v3, v329, v329__h)
	v334 = int32(27474088)
	v335, v335__h = base.Simd_p_v128_load64_zero(m, v3, v334)
	__sv6, __sv6__h = base.Simd_p_v128_or(v335, v335__h, v275, v275__h)
	base.Simd_p_v128_store64_lane(m, v3, v334, v3, __sv6, __sv6__h)
	v343, v343__h = base.Simd_p_v128_load64_zero(m, v3, v161)
	__sv7, __sv7__h = base.Simd_p_v128_or(v343, v343__h, v275, v275__h)
	base.Simd_p_v128_store64_lane(m, v3, v161, v3, __sv7, __sv7__h)
	v348 = int32(27474108)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474108, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27474108, 0, 4))) = v350 | v256
	v354 = int32(27473768)
	v358, v358__h = 0x32522100088cd2, 0xc100025221
	base.Simd_p_fx406(m, v358, v358__h, 0x40000000400, 0x1880000018c00)
	v368 = int32(27473908)
	v369, v369__h = base.Simd_p_v128_load64_zero(m, v3, v368)
	__sv8, __sv8__h = base.Simd_p_v128_or(v369, v369__h, 0x800000000400, 0x0)
	base.Simd_p_v128_store64_lane(m, v3, v368, v3, __sv8, __sv8__h)
	v375 = int32(27473916)
	v376, v376__h = 0x80c1000000c1, 0x80cd200088cd3
	base.Simd_p_v128_store(m, v375, v3, v376, v376__h)
	v380 = int32(32961)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473880, 0, 4))) = v380
	v383, v383__h = 0x80c1000080c1, 0x80c1000080c1
	base.Simd_p_v128_store(m, int32(27474068), v3, v383, v383__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473916, 0, 4))) = v380
	v391 = int32(27474188)
	v392, v392__h = base.Simd_p_v128_load64_zero(m, v3, v391)
	__sv9, __sv9__h = base.Simd_p_v128_or(v392, v392__h, v275, v275__h)
	base.Simd_p_v128_store64_lane(m, v3, v391, v3, __sv9, __sv9__h)
	return
}
func F__Z19innodb_binlog_purgeP25handler_binlog_purge_info(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v157 int64
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int64
	_ = v186
	var v189 int64
	_ = v189
	var v195 int32
	_ = v195
	var v197 int64
	_ = v197
	var v203 int32
	_ = v203
	var v208 int64
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v284 int32
	_ = v284
	var v285 int64
	_ = v285
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v466 int32
	_ = v466
	v18 = m.G0
	v20 = v18 - int32(4224)
	m.G0 = v20
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v20 + int32(4224)
	return v466
L3:
	;
	v27 = int32(27587176)
	v28 = F___pthread_mutex_lock(m, v27)
	mBase = m.M
	v31 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8)))
	v37 = F___pthread_mutex_unlock(m, v27)
	mBase = m.M
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if v39 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v23 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if v24 != int32(1) {
		v466 = int32(0)
		goto L2
	} else {
		goto L6
	}
L6:
	;
	goto L3
L7:
	;
	v42 = int32(-1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v44 = int32(8861944)
	goto L12
L8:
	;
	v157 = int64(-1)
	goto L9
L9:
	;
	goto L43
L10:
	;
	if v85-v87 != 0 {
		v466 = v42
		goto L2
	} else {
		goto L25
	}
L12:
	;
	goto L13
L13:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v51 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	goto L10
L15:
	;
	v83 = v44
	v85 = int32(0)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v59 = v43 + int32(1)
	v60 = v44
	v61 = int32(6)
	v62 = v51
	goto L19
L18:
	;
	v83 = v79
	v85 = v81
	goto L14
L19:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v62 != v64 {
		v79 = v60
		v81 = v62
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v79 = v73
	v81 = int32(0)
	goto L18
L21:
	;
	if v64 == int32(0) {
		v79 = v60
		v81 = v62
		goto L18
	} else {
		goto L22
	}
L22:
	;
	if v61 == int32(0) {
		v79 = v60
		v81 = v62
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v70 = int32(1)
	v73 = v60 + v70
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v74 != 0 {
		v59 = v59 + v70
		v60 = v73
		v61 = v61 - v70
		v62 = v74
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	v95 = F_strlen(m, v43)
	mBase = m.M
	if base.Ui32(v95) < base.Ui32(int32(12)) {
		v466 = v42
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v100 = v43 + v95 - int32(4)
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8708586, 0, 1))))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v105 == int32(0) {
		v128 = v104
		v129 = v105
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v129-v128 != 0 {
		v466 = v42
		goto L2
	} else {
		goto L35
	}
L28:
	;
	goto L27
L29:
	;
	if v104 != v105 {
		v128 = v104
		v129 = v105
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v113 = v100 + int32(1)
	v114 = int32(8708587)
	goto L31
L31:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v118 == int32(0) {
		v128 = v117
		v129 = v118
		goto L28
	} else {
		goto L33
	}
L32:
	;
	v128 = v117
	v129 = v118
	goto L28
L33:
	;
	v121 = int32(1)
	if v117 == v118 {
		v113 = v113 + v121
		v114 = v114 + v121
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 7, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v131-int32(48))&int32(255)) {
		v466 = v42
		goto L2
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 4))) = int32(0)
	v145 = F_strtoull(m, v43+int32(7), v20+int32(224), int32(10))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	return int32(0)
L38:
	;
	if v145 == int64(-1) {
		v466 = v42
		goto L2
	} else {
		goto L39
	}
L39:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 4)))
	if v151 != v100 {
		v466 = v42
		goto L2
	} else {
		goto L40
	}
L40:
	;
	if base.Ui64(v33) < base.Ui64(v145) {
		v466 = v42
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v157 = v145
	goto L9
L42:
	;
	v466 = v449
	goto L2
L43:
	;
	goto L46
L44:
	;
	v449 = int32(-2)
	goto L42
L45:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L37
	} else {
		goto L152
	}
L46:
	;
	v159 = F_lf_pinbox_get_pins(m, int32(27587452))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v159 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L45
L49:
	;
	goto L47
L50:
	;
	goto L148
L51:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v161 == int64(-1) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	goto L144
L54:
	;
	if base.Ui64(v35) < base.Ui64(v31) {
		goto L67
	} else {
		goto L68
	}
L55:
	;
	v175 = v161
	goto L54
L56:
	;
	goto L57
L57:
	;
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
	if base.Ui64(v161) <= base.Ui64(v165) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v175 = v161
	goto L54
L59:
	;
	goto L60
L60:
	;
	goto L61
L61:
	;
	v169 = F__ZN17ibb_file_oob_refs19get_oob_ref_file_noEyP7LF_PINSPy(m, v161, v159, v20+int32(224))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v169 != 0 {
		goto L50
	} else {
		goto L65
	}
L63:
	;
	goto L45
L64:
	;
	goto L62
L65:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 8)))
	if base.Ui64(v171) < base.Ui64(v161) {
		v175 = v171
		goto L54
	} else {
		goto L66
	}
L66:
	;
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v175 = v173
	goto L54
L67:
	;
	v177 = v35
	goto L69
L68:
	;
	v177 = v31
	goto L69
L69:
	;
	if base.Ui64(v177) < base.Ui64(v175) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v179 = v177
	goto L72
L71:
	;
	v179 = v175
	goto L72
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v179
	goto L73
L73:
	;
	v182 = F___pthread_mutex_lock(m, int32(27612396))
	mBase = m.M
	goto L74
L74:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v189 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if base.Ui64(v189) < base.Ui64(v186) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8614104), int32(8704395), int32(4844))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L45
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587344, 0, 8)))
	if base.Ui64(v197) < base.Ui64(v186) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L1
L80:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8542809), int32(8704395), int32(4845))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L45
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612424, 0, 4)))
	v211 = int32(1)
	v218 = v208
	v221 = v210
	v227 = base.B2i32(base.Ui64(v189) <= base.Ui64(v186+int64(2)))
	goto L86
L83:
	;
	goto L1
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 8))) = v218
	v404 = F_snprintf(m, l0+int32(43), int32(512), int32(8708573), v20+int32(32))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L45
	} else {
		goto L138
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612424, 0, 4))) = v221
	goto L134
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 8))) = v218
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v234
	v242 = F_snprintf(m, v20+int32(224), int32(4000), int32(8708570), v20-int32(-64))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L45
	} else {
		goto L88
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612424, 0, 4))) = v221
	goto L129
L88:
	;
	v249 = F_my_stat(m, v20+int32(224), v20+int32(80), int32(0))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L45
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	v218 = v218 + int64(1)
	v221 = v374
	v227 = v375
	goto L86
L91:
	;
	if v249 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v253 = m.G1
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(368))), 0, 4)))
	goto L95
L93:
	;
	goto L94
L94:
	;
	if v185&v211 != 0 {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	if v257 == int32(44) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v20 + int32(224)
	F__Z21sql_print_informationPKcz(m, int32(8906812), v20)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L45
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v266 = m.G1
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+int32(368))), 0, 4)))
	goto L100
L99:
	;
	v374 = v221
	v375 = v227
	goto L90
L100:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v270
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v20 + int32(224)
	F__Z17sql_print_warningPKcz(m, int32(8882245), v20+int32(16))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L45
	} else {
		goto L101
	}
L101:
	;
	v374 = v221
	v375 = v227
	goto L90
L102:
	;
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 8)))
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v284 = base.B2i32(v281 < v282)
	goto L104
L103:
	;
	v284 = int32(0)
	goto L104
L104:
	;
	if v184&v211 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v289 = base.B2i32(base.Ui64(v285) < base.Ui64(base.I64_extend_i32_u(v221))) | v284
	goto L107
L106:
	;
	v289 = v284
	goto L107
L107:
	;
	v292 = v289 | base.B2i32(base.Ui64(v218) < base.Ui64(v157))&v183
	if base.Ui64(v186) <= base.Ui64(v218) {
		goto L89
	} else {
		goto L108
	}
L108:
	;
	if v292&int32(1) == int32(0) {
		goto L89
	} else {
		goto L109
	}
L109:
	;
	v298 = m.G0
	v300 = v298 - int32(16)
	m.G0 = v300
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 8, 8))) = v218
	v304 = int32(8)
	v307 = F_lf_hash_search(m, int32(27587432), v159, v300+v304, v304)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L45
	} else {
		goto L110
	}
L110:
	;
	if v307 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v309 = int32(8)
	v310 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v307, int32(8), 8)))))
	v311 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v159, int32(8), 4))), uint32(v311))
	v318 = base.B2i32(v310 != int64(0))
	goto L113
L112:
	;
	v318 = int32(0)
	goto L113
L113:
	;
	m.G0 = v300 + int32(16)
	if v318 != 0 {
		goto L85
	} else {
		goto L114
	}
L114:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8))) = v218 + int64(1)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4)))
	if v227&base.B2i32(base.Ui64(v189) <= base.Ui64(v218+int64(2))) != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v331 = int32(0)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587424, 0, 4)))
	F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m, v333, v189, v331)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L45
	} else {
		goto L118
	}
L116:
	;
	v337 = v227
	goto L117
L117:
	;
	F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS(m, v218, v159)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L45
	} else {
		goto L119
	}
L118:
	;
	v337 = v331
	goto L117
L119:
	;
	v343 = F_my_delete(m, v20+int32(224), int32(0))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L45
	} else {
		goto L120
	}
L120:
	;
	if base.Ui32(v326) <= base.Ui32(v221) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v347 = v326
	goto L123
L122:
	;
	v347 = int32(0)
	goto L123
L123:
	;
	v348 = v221 - v347
	if v343 == int32(0) {
		v374 = v348
		v375 = v337
		goto L90
	} else {
		goto L124
	}
L124:
	;
	v351 = m.G1
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351+int32(368))), 0, 4)))
	goto L125
L125:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	if v355 == int32(44) {
		v374 = v348
		v375 = v337
		goto L90
	} else {
		goto L126
	}
L126:
	;
	v358 = m.G1
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(368))), 0, 4)))
	goto L127
L127:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v362
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v20 + int32(224)
	F__Z17sql_print_warningPKcz(m, int32(8882320), v20+int32(48))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L45
	} else {
		goto L128
	}
L128:
	;
	v374 = v348
	v375 = v337
	goto L90
L129:
	;
	v383 = F___pthread_mutex_unlock(m, int32(27612396))
	mBase = m.M
	F_lf_pinbox_put_pins(m, v159)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v292&int32(1) != 0 {
		goto L84
	} else {
		goto L133
	}
L131:
	;
	goto L45
L132:
	;
	goto L130
L133:
	;
	v449 = int32(0)
	goto L42
L134:
	;
	v391 = F___pthread_mutex_unlock(m, int32(27612396))
	mBase = m.M
	F_lf_pinbox_put_pins(m, v159)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	goto L84
L136:
	;
	goto L45
L137:
	;
	goto L135
L138:
	;
	v406 = int32(-8)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v407 != 0 {
		v449 = v406
		goto L42
	} else {
		goto L139
	}
L139:
	;
	if v218 == v177 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(8625326)
	v449 = v406
	goto L42
L141:
	;
	goto L142
L142:
	;
	if v218 != v175 {
		v449 = v406
		goto L42
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(8876636)
	v449 = v406
	goto L42
L144:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8477218), int32(8704395), int32(5027))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L146:
	;
	goto L45
L147:
	;
	goto L145
L148:
	;
	F_lf_pinbox_put_pins(m, v159)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	goto L44
L150:
	;
	goto L45
L151:
	;
	goto L149
L152:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v9 != 0 {
		v14 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v7, int32(512), l1, int32(8951523), int32(8443746), int32(0))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v20 = F__Z11load_db_optP3THDPKcP23Schema_specification_st(m, l0, v7, l2)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(528)
				return v20
			}
		}
	} else {
		v18 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))) = uint8(v18)
		v20 = F__Z11load_db_optP3THDPKcP23Schema_specification_st(m, l0, v7, l2)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(528)
			return v20
		}
	}
}
func F__Z19lock_table_childrenP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v368 int64
	_ = v368
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v427 int32
	_ = v427
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v529 int32
	_ = v529
	var v540 int32
	_ = v540
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v604 int32
	_ = v604
	var v613 int32
	_ = v613
	var v614 int64
	_ = v614
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v627 int64
	_ = v627
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v642 int64
	_ = v642
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	if v112 == int32(0) {
		goto L203
	} else {
		goto L204
	}
L3:
	;
	v21 = F__Znwm(m, int32(8))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v604 = int32(0)
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v613 = int32(m.ExcTag)
	v614 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	if v604 != 0 {
		goto L194
	} else {
		goto L195
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = l0
	goto L7
L7:
	;
	v26 = int32(18739648)
	v29 = F___pthread_rwlock_tryrdlock(m, v26)
	mBase = m.M
	if v29 != int32(10) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v101 = v19 + int32(296)
	v103 = l0 + int32(196)
	v104 = int32(1)
	v106 = v21 + int32(8)
	v110 = v106
	v112 = v21
	v116 = v106
	goto L35
L10:
	;
	goto L8
L11:
	;
	goto L10
L12:
	;
	v34 = int32(-100)
	goto L13
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v36 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v49 = F___pthread_rwlock_tryrdlock(m, v26)
	mBase = m.M
	if v49 != int32(10) {
		goto L11
	} else {
		goto L21
	}
L15:
	;
	goto L14
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v39 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v40 = base.AtomicFence(m)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v41 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v44 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v45 = base.AtomicFence(m)
	v47 = v34 + int32(2)
	if v47 != 0 {
		v34 = v47
		goto L13
	} else {
		goto L20
	}
L20:
	;
	goto L15
L21:
	;
	goto L22
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v56 = int32(2147483647)
	if v55&v56 != v56 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L11
L24:
	;
	v91 = F___pthread_rwlock_tryrdlock(m, v26)
	mBase = m.M
	if v91 == int32(10) {
		goto L22
	} else {
		goto L34
	}
L25:
	;
	goto L26
L26:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v67 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v63, v63+int32(1))
	if v63 != v67 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v69 = int32(-1)
	v71 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v55, v69)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v74 = F___timedwait(m, v26, v69)
	mBase = m.M
	goto L29
L28:
	;
	goto L27
L29:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v82 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v78, v78-int32(1))
	if v78 != v82 {
		goto L29
	} else {
		goto L31
	}
L30:
	;
	if v74 == int32(0) {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	if v74 != int32(27) {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	goto L24
L34:
	;
	goto L23
L35:
	;
	v121 = int32(0)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v122 == v103 {
		v380 = v121
		v385 = v104
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L113
L37:
	;
	goto L36
L38:
	;
	if v110 == v112 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v305 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v305
	v310 = F__Z23dict_acquire_mdl_sharedILb0EEP12dict_table_tS1_P11MDL_contextPP10MDL_ticket15dict_table_op_t(m, v299, v101, v17+int32(12), v305)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		v604 = v112
		goto L5
	} else {
		goto L81
	}
L40:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
	if v126 != 0 {
		v299 = v126
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v195 = v122
	goto L58
L43:
	;
	v129 = v122
	goto L44
L44:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v141 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v299 = v190
	goto L39
L46:
	;
	if v176 == v103 {
		v380 = v121
		v385 = v104
		goto L37
	} else {
		goto L56
	}
L47:
	;
	v146 = v141
	goto L50
L48:
	;
	goto L49
L49:
	;
	v159 = v129
	goto L53
L50:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	if v156 != 0 {
		v146 = v156
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v176 = v146
	goto L46
L53:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 8, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v159 != v172 {
		v159 = v171
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v176 = v171
	goto L46
L55:
	;
	goto L54
L56:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 20, 4)))
	if v190 == int32(0) {
		v129 = v176
		goto L44
	} else {
		goto L57
	}
L57:
	;
	goto L45
L58:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 20, 4)))
	if v208 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v380 = v121
	v385 = v104
	goto L37
L60:
	;
	v213 = v112
	goto L63
L61:
	;
	goto L62
L62:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	if v243 != 0 {
		goto L71
	} else {
		goto L72
	}
L63:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	if v208 != v223 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v110 == v213 {
		v299 = v208
		goto L39
	} else {
		goto L69
	}
L65:
	;
	v226 = v213 + int32(8)
	if v226 != v110 {
		v213 = v226
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v299 = v208
	goto L39
L69:
	;
	goto L62
L70:
	;
	if v278 != v103 {
		v195 = v278
		goto L58
	} else {
		goto L80
	}
L71:
	;
	v248 = v243
	goto L74
L72:
	;
	goto L73
L73:
	;
	v261 = v195
	goto L77
L74:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	if v258 != 0 {
		v248 = v258
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v278 = v248
	goto L70
L77:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 8, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4)))
	if v261 != v274 {
		v261 = v273
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v278 = v273
	goto L70
L79:
	;
	goto L78
L80:
	;
	goto L59
L81:
	;
	if v310 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v380 = int32(33)
	v385 = int32(0)
	goto L37
L83:
	;
	goto L84
L84:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v316 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v319 = base.AtomicRmwAdd32(m, v310, int32(352), int32(1))
	goto L87
L86:
	;
	goto L87
L87:
	;
	if base.Ui32(v110) < base.Ui32(v116) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v310
	v110 = v110 + int32(8)
	goto L35
L89:
	;
	goto L90
L90:
	;
	v325 = v110 - v112
	v327 = v325 >> (uint(int32(3)) % 32)
	v329 = v327 + int32(1)
	if base.Ui32(int32(536870912)) <= base.Ui32(v329) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		v604 = v112
		goto L5
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v335 = v116 - v112
	v337 = v335 >> (uint(int32(2)) % 32)
	if base.Ui32(v329) < base.Ui32(v337) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L1
L95:
	;
	v339 = v337
	goto L97
L96:
	;
	v339 = v329
	goto L97
L97:
	;
	if base.Ui32(int32(2147483640)) <= base.Ui32(v335) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v342 = int32(536870911)
	goto L100
L99:
	;
	v342 = v339
	goto L100
L100:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v342) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		v604 = v112
		goto L5
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v348 = v342 << (uint(int32(3)) % 32)
	v349 = F__Znwm(m, v348)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		v604 = v112
		goto L5
	} else {
		goto L105
	}
L104:
	;
	goto L1
L105:
	;
	v351 = v349 + v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4))) = v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4))) = v310
	v356 = v351 - v327<<(uint(int32(3))%32)
	if v325 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	base.MemoryCopy(m, v356, v112, v325)
	goto L108
L107:
	;
	goto L108
L108:
	;
	if v112 == int32(0) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v110 = v351 + int32(8)
	v112 = v356
	v116 = v348 + v349
	goto L35
L110:
	;
	F_dlfree(m, v112)
	mBase = m.M
	goto L109
L111:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v361 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v365 = F_malloc_usable_size(m, v112)
	mBase = m.M
	v368 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v365))
	goto L110
L113:
	;
	v387 = int32(18739648)
	goto L117
L114:
	;
	if v385 == int32(0) {
		v457 = v380
		goto L129
	} else {
		goto L130
	}
L116:
	;
	goto L114
L117:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v399 = int32(1)
	v403 = v398 & int32(2147483647)
	if v403 != v399 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v410 != 0 {
		goto L126
	} else {
		goto L127
	}
L119:
	;
	v406 = v398 - v399
	goto L121
L120:
	;
	v406 = int32(0)
	goto L121
L121:
	;
	if v403 != int32(2147483647) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v410 = v406
	goto L124
L123:
	;
	v410 = int32(0)
	goto L124
L124:
	;
	v412 = base.AtomicRmwCmpxchg32(m, v387, int32(0), v398, v410)
	if v412 != v398 {
		goto L117
	} else {
		goto L125
	}
L125:
	;
	goto L118
L126:
	;
	goto L116
L127:
	;
	v414 = int32(0)
	if base.B2i32(v397 == v414)&base.B2i32(v414 <= v398) != 0 {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	F___wasilibc_futex_wake_wasix(m, v387, v403)
	mBase = m.M
	goto L126
L129:
	;
	goto L141
L130:
	;
	v427 = v112
	goto L131
L131:
	;
	if v427 == v110 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v457 = int32(0)
	goto L129
L134:
	;
	goto L135
L135:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 4, 4)))
	if v441 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v445 = F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m, v442, l1, int32(3), int32(0))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		v604 = v112
		goto L5
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v427 = v427 + int32(8)
	goto L131
L139:
	;
	if v445 != 0 {
		v457 = v445
		goto L129
	} else {
		goto L140
	}
L140:
	;
	goto L138
L141:
	;
	v464 = int32(18739648)
	v467 = F___pthread_rwlock_tryrdlock(m, v464)
	mBase = m.M
	if v467 != int32(10) {
		goto L145
	} else {
		goto L146
	}
L142:
	;
	v540 = v112
	goto L169
L144:
	;
	goto L142
L145:
	;
	goto L144
L146:
	;
	v472 = int32(-100)
	goto L147
L147:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v474 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v487 = F___pthread_rwlock_tryrdlock(m, v464)
	mBase = m.M
	if v487 != int32(10) {
		goto L145
	} else {
		goto L155
	}
L149:
	;
	goto L148
L150:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v477 != 0 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v478 = base.AtomicFence(m)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v479 == int32(0) {
		goto L149
	} else {
		goto L152
	}
L152:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v482 != 0 {
		goto L149
	} else {
		goto L153
	}
L153:
	;
	v483 = base.AtomicFence(m)
	v485 = v472 + int32(2)
	if v485 != 0 {
		v472 = v485
		goto L147
	} else {
		goto L154
	}
L154:
	;
	goto L149
L155:
	;
	goto L156
L156:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v494 = int32(2147483647)
	if v493&v494 != v494 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	goto L145
L158:
	;
	v529 = F___pthread_rwlock_tryrdlock(m, v464)
	mBase = m.M
	if v529 == int32(10) {
		goto L156
	} else {
		goto L168
	}
L159:
	;
	goto L160
L160:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v505 = base.AtomicRmwCmpxchg32(m, v464, int32(4), v501, v501+int32(1))
	if v501 != v505 {
		goto L160
	} else {
		goto L162
	}
L161:
	;
	v507 = int32(-1)
	v509 = base.AtomicRmwCmpxchg32(m, v464, int32(0), v493, v507)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v512 = F___timedwait(m, v464, v507)
	mBase = m.M
	goto L163
L162:
	;
	goto L161
L163:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v520 = base.AtomicRmwCmpxchg32(m, v464, int32(4), v516, v516-int32(1))
	if v516 != v520 {
		goto L163
	} else {
		goto L165
	}
L164:
	;
	if v512 == int32(0) {
		goto L158
	} else {
		goto L166
	}
L165:
	;
	goto L164
L166:
	;
	if v512 != int32(27) {
		goto L145
	} else {
		goto L167
	}
L167:
	;
	goto L158
L168:
	;
	goto L157
L169:
	;
	if v540 == v110 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	goto L174
L172:
	;
	goto L173
L173:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 4, 4)))
	if v589 != 0 {
		goto L190
	} else {
		goto L191
	}
L174:
	;
	v553 = int32(18739648)
	goto L178
L177:
	;
	goto L2
L178:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v565 = int32(1)
	v569 = v564 & int32(2147483647)
	if v569 != v565 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if v576 != 0 {
		goto L187
	} else {
		goto L188
	}
L180:
	;
	v572 = v564 - v565
	goto L182
L181:
	;
	v572 = int32(0)
	goto L182
L182:
	;
	if v569 != int32(2147483647) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v576 = v572
	goto L185
L184:
	;
	v576 = int32(0)
	goto L185
L185:
	;
	v578 = base.AtomicRmwCmpxchg32(m, v553, int32(0), v564, v576)
	if v578 != v564 {
		goto L178
	} else {
		goto L186
	}
L186:
	;
	goto L179
L187:
	;
	goto L177
L188:
	;
	v580 = int32(0)
	if base.B2i32(v563 == v580)&base.B2i32(v580 <= v564) != 0 {
		goto L187
	} else {
		goto L189
	}
L189:
	;
	F___wasilibc_futex_wake_wasix(m, v553, v569)
	mBase = m.M
	goto L187
L190:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 4)))
	v593 = base.AtomicRmwSub32(m, v590, int32(352), int32(1))
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 4, 4)))
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v101, v594)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		v604 = v112
		goto L5
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v540 = v540 + int32(8)
	goto L169
L193:
	;
	goto L192
L194:
	;
	if v604 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L195:
	;
	goto L196
L196:
	;
	{
		m.ExcTag = uint32(v613)
		m.ExcVals[0] = uint64(v614)
		m.ExcPending = 1
	}
	goto L201
L197:
	;
	goto L196
L198:
	;
	F_dlfree(m, v604)
	mBase = m.M
	goto L197
L199:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v620 == int32(0) {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v624 = F_malloc_usable_size(m, v604)
	mBase = m.M
	v627 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v624))
	goto L198
L201:
	;
	return int32(0)
L202:
	;
	m.G0 = v17 + int32(16)
	return v457
L203:
	;
	F_dlfree(m, v112)
	mBase = m.M
	goto L202
L204:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v635 == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	v639 = F_malloc_usable_size(m, v112)
	mBase = m.M
	v642 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v639))
	goto L203
}
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v87 int32
	_ = v87
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v6)
	goto L1
L1:
	;
	if l2&int32(-2) != int32(100) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8779452), int32(8704956), int32(1169))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l3 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L8:
	;
	if l1&int32(-5) != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v40 = int32(1140850688)
	goto L10
L10:
	;
	if v40&int32(4096) != 0 {
		goto L20
	} else {
		goto L21
	}
L11:
	;
	v30 = int32(1409286144)
	goto L13
L12:
	;
	v30 = int32(1409306624)
	goto L13
L13:
	;
	if l2 == int32(101) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v37 = int32(27744233)
	goto L16
L15:
	;
	v37 = int32(18739440)
	goto L16
L16:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v38 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v39 = v30 | int32(2)
	goto L19
L18:
	;
	v39 = v30
	goto L19
L19:
	;
	v40 = v39
	goto L10
L20:
	;
	v45 = int32(8622072)
	goto L22
L21:
	;
	v45 = int32(8568094)
	goto L22
L22:
	;
	goto L24
L23:
	;
	m.G0 = v10 + int32(16)
	return v60
L24:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v58
	v60 = F___wrap_open(m, l0, v40, v10)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v67 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v67)
	goto L23
L26:
	;
	if v60 == int32(-1) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v65 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, l0, v45, int32(0), base.B2i32(l1&int32(4) != int32(0)))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L25
L30:
	;
	if v65 != 0 {
		goto L24
	} else {
		goto L31
	}
L31:
	;
	goto L23
L32:
	;
	return int32(0)
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z19os_file_read_stringP8_IO_FILEPcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	if l2 != 0 {
		F_rewind(m, l0)
		mBase = m.M
		v5 = m.ExcPending
		if v5 != 0 {
			return
		} else {
			v6 = int32(1)
			v9 = F_fread(m, l1, v6, l2-v6, l0)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				v12 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+l1)), 0, 1))) = uint8(v12)
				return
			}
		}
	} else {
		return
	}
}
func F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72, v72__h uint64
	_, _ = v72, v72__h
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v16 = v12&int32(252) | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v16)
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, l0, int32(0))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = F__ZN10buf_pool_t14scratch_buffer7reserveEv(m)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
			if v27 != 0 {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				base.MemoryCopy(m, v25, v28, v27)
			} else {
			}
			F__Z11page_createP11buf_block_tP5mtr_tb(m, l0, l3, int32(1))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
				if v35&int32(16) != 0 {
					v38 = int32(48709)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 2))) = uint16(v38)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 2))) = uint16(v38)
					v43 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 26, 8))) = v43
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 26, 8))) = v43
				} else {
				}
				v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 42, 1))))
				if int32(0) <= v50 {
					v53 = int32(101)
				} else {
					v53 = int32(99)
				}
				v55 = F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t(m, l0, v25+v53, l1, l3)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 56, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v57
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
					v62 = v59&int32(252) | v12&int32(3)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v62)
					v64 = F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m, l0, l1, l2, l3)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						if v64 == int32(0) {
							v68 = int32(1000)
							if l4 == int32(0) {
								v89 = v68
							} else {
								v71 = int32(38)
								base.Simd_p_fx602(m, v25, v11)
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								v78 = v76 - int32(102)
								if v78 == int32(0) {
									v89 = v68
								} else {
									v81 = int32(94)
									base.MemoryCopy(m, v11+v81, v25+v81, v78)
									v89 = v68
								}
							}
							v90 = int32(0)
							base.AtomicStore32_8(m, v23, v90, v90)
							return v89
						} else {
							F__Z25lock_move_reorganize_pagePK11buf_block_tPKh(m, l0, v25)
							mBase = m.M
							v87 = m.ExcPending
							if v87 != 0 {
								return int32(0)
							} else {
								v89 = v55
								v90 = int32(0)
								base.AtomicStore32_8(m, v23, v90, v90)
								return v89
							}
						}
					}
				}
			}
		}
	}
}
func F__Z19prepare_for_replaceP5TABLE15enum_duplicatesb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v7 = l2 | base.B2i32(l1 != int32(0))
	if v7 != int32(1) {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v32 = F__ZN7handler18prepare_for_modifyEbb(m, v30, int32(1), v7)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			v34 = v32
			return v34
		}
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 340, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v10, int32(25))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 17, 1))))
			if v19&int32(1) == int32(0) {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v32 = F__ZN7handler18prepare_for_modifyEbb(m, v30, int32(1), v7)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					v34 = v32
					return v34
				}
			} else {
				v26 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v18, int32(0))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if v26 != 0 {
						v34 = int32(1)
						return v34
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v32 = F__ZN7handler18prepare_for_modifyEbb(m, v30, int32(1), v7)
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							v34 = v32
							return v34
						}
					}
				}
			}
		}
	}
}
func F__Z19sp_cache_invalidatev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	v1 = int32(27471064)
	v2 = F___pthread_mutex_lock(m, v1)
	mBase = m.M
	v3 = int32(18559224)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4))) = v5 + int32(1)
	v10 = F___pthread_mutex_unlock(m, v1)
	mBase = m.M
	return
}
func F__Z19sys_var_add_optionsP16st_dynamic_arrayi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470980, 0, 4)))
	if v6 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l1 != int32(-2) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v49 = F_fwrite(m, int32(8493460), int32(37), int32(1), v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L12
	} else {
		goto L24
	}
L4:
	;
	v14 = v6
	goto L7
L5:
	;
	goto L6
L6:
	;
	v30 = v6
	goto L16
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	if base.Ui32(int32(-3)) < base.Ui32(v16) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v27 != 0 {
		v14 = v27
		goto L7
	} else {
		goto L15
	}
L10:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4)))
	if v19&int32(4096) != l1 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v25 = F_insert_dynamic(m, l0, v14+int32(24))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	if v25 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L1
L16:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	if v32 == int32(-2) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L1
L18:
	;
	v37 = F_insert_dynamic(m, l0, v30+int32(24))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L12
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v39 != 0 {
		v30 = v39
		goto L16
	} else {
		goto L23
	}
L21:
	;
	if v37 != 0 {
		goto L3
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L17
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9
	goto L1
}
