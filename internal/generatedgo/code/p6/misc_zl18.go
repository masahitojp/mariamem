package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18check_tx_isolationP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v9 != 0 {
		v24 = v4
		m.G0 = v7 + int32(16)
		return v24
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v10&int32(1) == int32(0) {
			v24 = v4
			m.G0 = v7 + int32(16)
			return v24
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8753357)
			F_my_error(m, int32(1568), int32(0), v7)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v24 = int32(1)
				m.G0 = v7 + int32(16)
				return v24
			}
		}
	}
}
func F__ZL18dict_col_copy_typePK10dict_col_tP7dtype_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = v4 | v5&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 2))))
	v17 = v8&int32(-16776961) | v14<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v17
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = v17&int32(-117440513) | v21&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v24&int32(-939524097) | v28&int32(939524096)
	return
}
func F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v202 int32
	_ = v202
	var v207 int64
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v226 int64
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v268, v268__h uint64
	_, _ = v268, v268__h
	var v279 int32
	_ = v279
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v283 int32
	_ = v283
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298, v298__h uint64
	_, _ = v298, v298__h
	var v301, v301__h uint64
	_, _ = v301, v301__h
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v313, v313__h uint64
	_, _ = v313, v313__h
	var v340, v340__h uint64
	_, _ = v340, v340__h
	var v344 int32
	_ = v344
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v352 int32
	_ = v352
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v553 int64
	_ = v553
	var v556 int64
	_ = v556
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v595 int32
	_ = v595
	var v599 int64
	_ = v599
	var v600 int32
	_ = v600
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v627 int32
	_ = v627
	var v630 int64
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v646 int32
	_ = v646
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v682, v682__h uint64
	_, _ = v682, v682__h
	var v684, v684__h uint64
	_, _ = v684, v684__h
	var v695 int32
	_ = v695
	var v698, v698__h uint64
	_, _ = v698, v698__h
	var v699 int32
	_ = v699
	var v700, v700__h uint64
	_, _ = v700, v700__h
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714, v714__h uint64
	_, _ = v714, v714__h
	var v717, v717__h uint64
	_, _ = v717, v717__h
	var v720, v720__h uint64
	_, _ = v720, v720__h
	var v723, v723__h uint64
	_, _ = v723, v723__h
	var v725, v725__h uint64
	_, _ = v725, v725__h
	var v729, v729__h uint64
	_, _ = v729, v729__h
	var v756, v756__h uint64
	_, _ = v756, v756__h
	var v760 int32
	_ = v760
	var v763, v763__h uint64
	_, _ = v763, v763__h
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v778 int32
	_ = v778
	var v799 int32
	_ = v799
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v825 int32
	_ = v825
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v923 int32
	_ = v923
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v958 int32
	_ = v958
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t(m, l3, base.I64_extend_i32_u(l4)|v30<<(uint(int64(32))%64))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v44 = F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m, l0, l4, l3, v27+int32(8), v27+int32(12))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	m.G0 = v27 + int32(16)
	return v958
L7:
	;
	if v44 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v958 = v48
	goto L6
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(int32(14)) <= base.Ui32(v39) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v949 = F__ZNK11fil_space_t13set_corruptedEv(m, l0)
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		goto L4
	} else {
		goto L122
	}
L12:
	;
	v56 = int32(63)
	goto L14
L13:
	;
	v56 = int32(base.Ui32(int32(1048576))>>(uint(v39)%32)) - int32(1)
	goto L14
L14:
	;
	v58 = int32(1)
	v59 = v56 & l4 << (uint(v58) % 32)
	v62 = v44 + int32(base.Ui32(v59)>>(uint(int32(3))%32))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 1))))
	v65 = v59 & int32(6)
	if int32(base.Ui32(v63)>>(uint(v65)%32))&v58 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(20))), 0, 4)))
	if v71 != int32(67108864) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v80 = int32(60)
	goto L19
L17:
	;
	goto L18
L18:
	;
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8)))
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if v225 != v226 {
		goto L11
	} else {
		goto L45
	}
L19:
	;
	v100 = int32(4)
	v101 = v80 + v100
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v80+v100)), 0, 4)))
	v110 = int32(8)
	if int32(base.Ui32((v104^base.I32_rotr(v104, int32(16)))&int32(-16711936))>>(uint(v110)%32))^base.I32_rotr(v104, v110) != l4 {
		v80 = v101
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v120 = (l1-v116)&int32(65535) + v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v116)), 0, 4))) = int32(-1)
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v128) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L20
L22:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v202&int32(1) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L23:
	;
	v131 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8))), uint64(v131))
	goto L22
L24:
	;
	goto L25
L25:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v136 = v134 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v136)
	if v134&int32(3) == int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	goto L22
L27:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v142 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v150 = v147
	v151 = v142 << (uint(int32(3)) % 32)
	goto L29
L29:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v154 != l2 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L26
L31:
	;
	v186 = int32(8)
	v189 = v151 - v186
	if v189 != 0 {
		v150 = v150 + v186
		v151 = v189
		goto L29
	} else {
		goto L39
	}
L32:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4)))
	if v158&int32(6) == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	if v158&int32(16) != 0 {
		goto L26
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4))) = v158 | int32(16)
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v170&int32(8) != 0 {
		goto L26
	} else {
		goto L35
	}
L35:
	;
	v174 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(16), 8)))))
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v174) < base.Ui64(int64(2)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v182 = int32(8)
	goto L38
L37:
	;
	v182 = int32(0)
	goto L38
L38:
	;
	v183 = v175&int32(247) | v182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v183)
	goto L22
L39:
	;
	goto L30
L40:
	;
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v209 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v207, l2, int32(2), v120)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L4
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v223 = F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t(m, l0, l4, l3)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L4
	} else {
		goto L44
	}
L43:
	;
	v211 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 2))) = uint16(v211)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 516, 4))) = v209 - v213 - int32(6)
	v219 = v120 + int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v219)
	goto L42
L44:
	;
	v958 = v223
	goto L6
L45:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v230 = l1 - v229
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 168, 4)))
	v235 = v44 - v232 + int32(8)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v240) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v516 = int32(8)
	v529 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l3, l2, l1+v516, v511+(int32(base.Ui32((v228^base.I32_rotr(v228, int32(16)))&int32(-16711936))>>(uint(v516)%32))^base.I32_rotr(v228, v516)))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L4
	} else {
		goto L71
	}
L47:
	;
	if v228 == int32(0) {
		goto L11
	} else {
		goto L70
	}
L48:
	;
	v244 = int32(64)
	goto L50
L49:
	;
	v244 = int32(base.Ui32(int32(1048576)) >> (uint(v240) % 32))
	goto L50
L50:
	;
	if v244 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v244) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	v473 = int32(65535)
	v476 = v235 & v473
	v477 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, l2, (v230+int32(44))&v473, v231, v476, v236, l3)
	mBase = m.M
	v478 = m.ExcPending
	if v478 != 0 {
		goto L4
	} else {
		goto L66
	}
L54:
	;
	if v430 != v244 {
		goto L47
	} else {
		goto L65
	}
L55:
	;
	v253 = v244 & int32(2097148)
	v260 = v253
	v266, v266__h = 0x0, 0x0
	v268, v268__h = base.Simd_p_fx182(m, v244, 0xffffffff00000000, 0xfffffffdfffffffe)
	goto L58
L56:
	;
	v362 = int32(0)
	v363 = v244
	goto L57
L57:
	;
	v388 = v363<<(uint(int32(1))%32) - int32(2)
	v390 = v362
	v391 = v363
	goto L62
L58:
	;
	v279 = int32(1)
	v283 = int32(3)
	v282, v282__h, v284, v284__h = base.Simd_p_fx183(m, v268, v268__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v288 = int32(2)
	v294 = int32(0)
	v297 = int32(24)
	v298, v298__h = base.Simd_p_v128_load8_splat(m, v44+base.Simd_p_i32x4_extract_lane(v284, v284__h, v294), v297)
	v301, v301__h = base.Simd_p_v128_load8_lane(m, v44+base.Simd_p_i32x4_extract_lane(v284, v284__h, v279), v297, v279, v298, v298__h)
	v304, v304__h = base.Simd_p_v128_load8_lane(m, v44+base.Simd_p_i32x4_extract_lane(v284, v284__h, v288), v297, v288, v301, v301__h)
	v307, v307__h = base.Simd_p_v128_load8_lane(m, v44+base.Simd_p_i32x4_extract_lane(v284, v284__h, v283), v297, v283, v304, v304__h)
	v309, v309__h = base.Simd_p_fx184(m, v307, v307__h)
	v313, v313__h = base.Simd_p_v128_and(v282, v282__h, 0x600000006, 0x600000006)
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v309, v309__h, v294)) >> (uint(base.Simd_p_i32x4_extract_lane(v313, v313__h, v294)) % 32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v279, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v309, v309__h, v279))>>(uint(base.Simd_p_i32x4_extract_lane(v313, v313__h, v279))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v288, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v309, v309__h, v288))>>(uint(base.Simd_p_i32x4_extract_lane(v313, v313__h, v288))%32)))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v283, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v309, v309__h, v283))>>(uint(base.Simd_p_i32x4_extract_lane(v313, v313__h, v283))%32)))
	v340, v340__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv1, __sv1__h, v266, v266__h)
	v344 = v260 - int32(4)
	if v344 != 0 {
		v260 = v344
		v266, v266__h = v340, v340__h
		v268, v268__h = base.Simd_p_i32x4_add(v268, v268__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		goto L58
	} else {
		goto L60
	}
L59:
	;
	v347, v347__h = base.Simd_p_fx104(m, v340, v340__h, v309, v309__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v347, v347__h)
	v352 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v244 == v253 {
		v430 = v352
		goto L54
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v362 = v352
	v363 = v244 & int32(3)
	goto L57
L62:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(base.Ui32(v388)>>(uint(int32(3))%32)))), 24, 1))))
	v415 = int32(1)
	v417 = (int32(base.Ui32(v409)>>(uint(v388&int32(6))%32))^int32(-1))&v415 + v390
	v421 = v391 - v415
	if v421 != 0 {
		v388 = v388 - int32(2)
		v390 = v417
		v391 = v421
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v430 = v417
	goto L54
L64:
	;
	goto L63
L65:
	;
	goto L53
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v477
	if v477 != 0 {
		v958 = v477
		goto L6
	} else {
		goto L67
	}
L67:
	;
	v484 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, l2, (v230+int32(28))&int32(65535), v231, v476, v236, l3)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L4
	} else {
		goto L68
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v484
	if v484 == int32(0) {
		v511 = v56
		goto L46
	} else {
		goto L69
	}
L69:
	;
	v958 = v484
	goto L6
L70:
	;
	v511 = int32(-1)
	goto L46
L71:
	;
	v532 = v62 + int32(24)
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 1))))
	v534 = int32(1)
	v536 = v533 | v534<<(uint(v65)%32)
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v537&v534 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v655) {
		goto L98
	} else {
		goto L99
	}
L73:
	;
	v542 = int32(255)
	if v533&v542 == v536&v542 {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 1))) = uint8(v536)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 168, 4)))
	v553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v553) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L75
L77:
	;
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v627&int32(1) != 0 {
		goto L72
	} else {
		goto L95
	}
L78:
	;
	v556 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v231, int32(16), 8))), uint64(v556))
	goto L77
L79:
	;
	goto L80
L80:
	;
	v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v561 = v559 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v561)
	if v559&int32(3) == int32(1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	goto L77
L82:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v567 == int32(0) {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v575 = v572
	v576 = v567 << (uint(int32(3)) % 32)
	goto L84
L84:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	if v579 != v231 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L81
L86:
	;
	v611 = int32(8)
	v614 = v576 - v611
	if v614 != 0 {
		v575 = v575 + v611
		v576 = v614
		goto L84
	} else {
		goto L94
	}
L87:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+int32(4))), 0, 4)))
	if v583&int32(6) == int32(0) {
		goto L86
	} else {
		goto L88
	}
L88:
	;
	if v583&int32(16) != 0 {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+int32(4))), 0, 4))) = v583 | int32(16)
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v595&int32(8) != 0 {
		goto L81
	} else {
		goto L90
	}
L90:
	;
	v599 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v231, int32(16), 8)))))
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v599) < base.Ui64(int64(2)) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v607 = int32(8)
	goto L93
L92:
	;
	v607 = int32(0)
	goto L93
L93:
	;
	v608 = v600&int32(247) | v607
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v608)
	goto L77
L94:
	;
	goto L85
L95:
	;
	v630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 8)))
	v631 = int32(1)
	v633 = v532 - v548
	v636 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v630, v231, v631, v631, v633&int32(65535))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L4
	} else {
		goto L96
	}
L96:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 1))) = uint8(v638)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 516, 4))) = v636 - v640 - int32(7)
	v646 = v633 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v646)
	goto L72
L97:
	;
	F__ZN5mtr_t4freeERK11fil_space_tj(m, l3, l0, l4)
	mBase = m.M
	v923 = m.ExcPending
	if v923 != 0 {
		goto L4
	} else {
		goto L121
	}
L98:
	;
	v659 = int32(64)
	goto L100
L99:
	;
	v659 = int32(base.Ui32(int32(1048576)) >> (uint(v655) % 32))
	goto L100
L100:
	;
	if v659 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	if base.Ui32(v659) < base.Ui32(int32(4)) {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	goto L103
L103:
	;
	v888 = int32(65535)
	v892 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, l2, (v230+int32(28))&v888, v231, v235&v888, v236, l3)
	mBase = m.M
	v893 = m.ExcPending
	if v893 != 0 {
		goto L4
	} else {
		goto L117
	}
L104:
	;
	if v839 != 0 {
		goto L97
	} else {
		goto L116
	}
L105:
	;
	v799 = v771
	v804 = v778<<(uint(int32(1))%32) - int32(2)
	v806 = v778
	goto L113
L106:
	;
	v771 = int32(0)
	v778 = v659
	goto L105
L107:
	;
	goto L108
L108:
	;
	v669 = v659 & int32(2097148)
	v676 = v669
	v682, v682__h = 0x0, 0x0
	v684, v684__h = base.Simd_p_fx182(m, v659, 0xffffffff00000000, 0xfffffffdfffffffe)
	goto L109
L109:
	;
	v695 = int32(1)
	v699 = int32(3)
	v698, v698__h, v700, v700__h = base.Simd_p_fx183(m, v684, v684__h, 0xfffffffefffffffe, 0xfffffffefffffffe)
	v704 = int32(2)
	v710 = int32(0)
	v713 = int32(24)
	v714, v714__h = base.Simd_p_v128_load8_splat(m, v44+base.Simd_p_i32x4_extract_lane(v700, v700__h, v710), v713)
	v717, v717__h = base.Simd_p_v128_load8_lane(m, v44+base.Simd_p_i32x4_extract_lane(v700, v700__h, v695), v713, v695, v714, v714__h)
	v720, v720__h = base.Simd_p_v128_load8_lane(m, v44+base.Simd_p_i32x4_extract_lane(v700, v700__h, v704), v713, v704, v717, v717__h)
	v723, v723__h = base.Simd_p_v128_load8_lane(m, v44+base.Simd_p_i32x4_extract_lane(v700, v700__h, v699), v713, v699, v720, v720__h)
	v725, v725__h = base.Simd_p_fx184(m, v723, v723__h)
	v729, v729__h = base.Simd_p_v128_and(v698, v698__h, 0x600000006, 0x600000006)
	__sv9, __sv9__h = base.Simd_p_i32x4_splat(int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v725, v725__h, v710)) >> (uint(base.Simd_p_i32x4_extract_lane(v729, v729__h, v710)) % 32)))
	__sv8, __sv8__h = base.Simd_p_i32x4_replace_lane(__sv9, __sv9__h, v695, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v725, v725__h, v695))>>(uint(base.Simd_p_i32x4_extract_lane(v729, v729__h, v695))%32)))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v704, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v725, v725__h, v704))>>(uint(base.Simd_p_i32x4_extract_lane(v729, v729__h, v704))%32)))
	__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v699, int32(base.Ui32(base.Simd_p_i32x4_extract_lane(v725, v725__h, v699))>>(uint(base.Simd_p_i32x4_extract_lane(v729, v729__h, v699))%32)))
	v756, v756__h = base.Simd_p_fx185(m, 0x100000001, 0x100000001, __sv6, __sv6__h, v682, v682__h)
	v760 = v676 - int32(4)
	if v760 != 0 {
		v676 = v760
		v682, v682__h = v756, v756__h
		v684, v684__h = base.Simd_p_i32x4_add(v684, v684__h, 0xfffffffcfffffffc, 0xfffffffcfffffffc)
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v763, v763__h = base.Simd_p_fx104(m, v756, v756__h, v725, v725__h)
	__sv10, __sv10__h = base.Simd_p_fx97(m, v763, v763__h)
	v768 = base.Simd_p_i32x4_extract_lane(__sv10, __sv10__h, int32(0))
	if v659 == v669 {
		v839 = v768
		goto L104
	} else {
		goto L112
	}
L111:
	;
	goto L110
L112:
	;
	v771 = v768
	v778 = v659 & int32(3)
	goto L105
L113:
	;
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(base.Ui32(v804)>>(uint(int32(3))%32)))), 24, 1))))
	v831 = int32(1)
	v833 = (int32(base.Ui32(v825)>>(uint(v804&int32(6))%32))^int32(-1))&v831 + v799
	v837 = v806 - v831
	if v837 != 0 {
		v799 = v833
		v804 = v804 - int32(2)
		v806 = v837
		goto L113
	} else {
		goto L115
	}
L114:
	;
	v839 = v833
	goto L104
L115:
	;
	goto L114
L116:
	;
	goto L103
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v892
	if v892 != 0 {
		v958 = v892
		goto L6
	} else {
		goto L118
	}
L118:
	;
	v895 = F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t(m, l0, l4, l3)
	mBase = m.M
	v896 = m.ExcPending
	if v896 != 0 {
		goto L4
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v895
	if v895 != 0 {
		v958 = v895
		goto L6
	} else {
		goto L120
	}
L120:
	;
	goto L97
L121:
	;
	v958 = int32(0)
	goto L6
L122:
	;
	v958 = int32(37)
	goto L6
}
func F__ZL18get_server_errmsgsi(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v2 = m.G1
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(372))), 0, 4)))
	if v5 == int32(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406132, 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
		v19 = v10 + int32(4)
	} else {
		v13 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(372))), 0, 4)))
		v19 = v16 + int32(2516)
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = int32(1000)
	v24 = base.I32_div_s(l0-v21, v21)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v24<<(uint(int32(2))%32))), 0, 4)))
	return v28
}
func F__ZL18my_wc_mb_item_namePK15charset_info_stmPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	if base.Ui32(l1-int32(2097152)) <= base.Ui32(int32(-2097152)) {
		if base.Ui32(l3) <= base.Ui32(l2+int32(4)) {
			v33 = int32(-103)
			return v33
		} else {
			v13 = int32(30812)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v13)
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&int32(15))), 9692512, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v17)
			v19 = int32(4)
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(v19)%32))&int32(255))), 9692512, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v23)
			return v19
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13661896, 0, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			v33 = v29
			return v33
		}
	}
}
