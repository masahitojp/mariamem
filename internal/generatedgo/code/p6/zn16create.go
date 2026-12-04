package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Create_func_area12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18521900)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(18522012)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v46, v46__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16472648)
		} else {
		}
		return v7
	}
}
func F__ZN16Create_func_arg211create_funcEP3THDPK25st_mysql_const_lex_stringP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if l3 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
		if v13 == int32(2) {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v26
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
			if v26 == int32(18586424) {
				v41 = int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = l3
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v41 = v39
			}
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 1))))
			if v42&int32(8) == int32(0) {
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 1))))
				if v47&int32(8) == int32(0) {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 4)))
					v63 = m.T0[v62].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v30, v41)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						return int32(0)
					} else {
						v65 = v63
						m.G0 = v11 + int32(32)
						return v65
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v52
					v54 = int32(0)
					F_my_error(m, int32(1583), v54, v11+int32(16))
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
						return int32(0)
					} else {
						v65 = v54
						m.G0 = v11 + int32(32)
						return v65
					}
				}
			} else {
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v52
				v54 = int32(0)
				F_my_error(m, int32(1583), v54, v11+int32(16))
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					v65 = v54
					m.G0 = v11 + int32(32)
					return v65
				}
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v16
			v18 = int32(0)
			F_my_error(m, int32(1582), v18, v11)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v65 = v18
				m.G0 = v11 + int32(32)
				return v65
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v16
		v18 = int32(0)
		F_my_error(m, int32(1582), v18, v11)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v65 = v18
			m.G0 = v11 + int32(32)
			return v65
		}
	}
}
func F__ZN16Create_func_srid12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v55 int64
	_ = v55
	var v60 int64
	_ = v60
	var v65 int32
	_ = v65
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(152))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v19 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v19
			v21 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v21
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 1))) = uint8(v19)
			v25 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 8))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v18 + int32(88)
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))))
			v37 = v35 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 2))) = uint16(v37)
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16363304)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 70, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = int32(18521900)
			v49, v49__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v18, int32(132), v49, v49__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 2))) = uint16(v21)
			v55 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(16474488)
			v60 = v55 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(int64(32))%64))) != 0 {
				v65 = int32(-1)
			} else {
				v65 = base.I32_wrap_i64(v60)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v65
		} else {
		}
		return v8
	}
}
func F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v87 int64
	_ = v87
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int64
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v567, v567__h uint64
	_, _ = v567, v567__h
	var v568 int32
	_ = v568
	var v613 int32
	_ = v613
	var v643 int32
	_ = v643
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v672, v672__h uint64
	_, _ = v672, v672__h
	var v673 int32
	_ = v673
	var v684 int32
	_ = v684
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v731 int32
	_ = v731
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v741, v741__h uint64
	_, _ = v741, v741__h
	var v742 int32
	_ = v742
	var v745, v745__h uint64
	_, _ = v745, v745__h
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v796 int32
	_ = v796
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v811 int64
	_ = v811
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v824 int32
	_ = v824
	var v832 int32
	_ = v832
	v14, v14__h = 0x0, 0x0
	v26 = m.G0
	v28 = v26 - int32(720)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 110, 1))))
	v33 = v31 | v32
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v33)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397912, 0, 1))))
	if v36 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v116 != int32(-1) {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27398120, 0, 1))))
	if v40&int32(16) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v43 = int32(0)
	v49 = F___pthread_mutex_lock(m, int32(27406052))
	mBase = m.M
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406080, 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406084, 0, 4)))
	if base.Ui32(v51) < base.Ui32(v53) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v112
	goto L1
L5:
	;
	v114 = F___pthread_mutex_unlock(m, int32(27406052))
	mBase = m.M
	goto L4
L6:
	;
	v87 = base.I64_ctz(v82 ^ int64(-1))
	v91 = base.I32_wrap_i64(v87) + v80<<(uint(int32(6))%32)
	if v91 != int32(-1) {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v55 = v43
	v56 = v51
	goto L10
L8:
	;
	v68 = v43
	v69 = v51
	goto L9
L9:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8)))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27406088, 0, 8)))
	if v73|v75 != int64(-1) {
		v80 = v68
		v82 = v73
		goto L6
	} else {
		goto L14
	}
L10:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	if v60 != int64(-1) {
		v80 = v55
		v82 = v60
		goto L6
	} else {
		goto L12
	}
L11:
	;
	v68 = v64
	v69 = v66
	goto L9
L12:
	;
	v64 = v55 + int32(1)
	v66 = v56 + int32(8)
	if base.Ui32(v66) < base.Ui32(v53) {
		v55 = v64
		v56 = v66
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v112 = int32(-1)
	goto L5
L15:
	;
	v98 = v51 + int32(base.Ui32(v91)>>(uint(int32(3))%32))&int32(536870904)
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8))) = v99 | int64(1)<<(uint(v87)%64)
	v106 = v91
	goto L17
L16:
	;
	v106 = int32(-1)
	goto L17
L17:
	;
	v112 = v106
	goto L5
L18:
	;
	v149 = v28 + int32(160)
	v152 = int32(27405984)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v156 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4))) = int32(8573974)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4))) = v119
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398368, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 140, 4))) = v116
	v133 = F_snprintf(m, v28+int32(160), int32(512), int32(8589255), v28+int32(128))
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 688, 4))) = int32(512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 684, 4))) = v28 + int32(160)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m, l1, v28+int32(684), v144)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L22
	} else {
		goto L24
	}
L22:
	;
	return int32(0)
L23:
	;
	goto L18
L24:
	;
	goto L18
L25:
	;
	v184 = F_fn_format(m, v149, v149, v181, int32(8953159), int32(6))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L22
	} else {
		goto L32
	}
L26:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v181 = v160
	goto L25
L27:
	;
	goto L28
L28:
	;
	v162 = int32(27406024)
	v163 = F___pthread_mutex_lock(m, v162)
	mBase = m.M
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+v165<<(uint(int32(2))%32))), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v165 != v173 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v175 = v165 + int32(1)
	goto L31
L30:
	;
	v175 = int32(0)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v175
	v177 = F___pthread_mutex_unlock(m, v162)
	mBase = m.M
	v181 = v169
	goto L25
L32:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v186 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	v312 = v308 + (v309 + v310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v312
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 110, 1))))
	if v314 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L34:
	;
	v190 = l0 + int32(60)
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
	if v191 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	if base.Ui32(int32(16777216)) <= base.Ui32(v273) {
		goto L48
	} else {
		goto L49
	}
L36:
	;
	v197 = v186
	v199 = v190
	goto L39
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4))) = int32(0)
	goto L35
L39:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 284, 4)))
	v221 = m.T0[v220].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L22
	} else {
		goto L42
	}
L40:
	;
	goto L35
L41:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	if v245 != 0 {
		v197 = v245
		v199 = v244
		goto L39
	} else {
		goto L47
	}
L42:
	;
	if v221 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4))) = v225 - int32(1)
	v244 = v199
	goto L41
L44:
	;
	goto L45
L45:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
	v231 = int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 72, 2))) = uint16(v231)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 12, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 88, 4)))
	v238 = base.I32_div_u_s(v235, v237)
	if base.Ui32(v238) < base.Ui32(int32(513)) {
		v244 = v197
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v241 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v241)
	v244 = v197
	goto L41
L47:
	;
	goto L40
L48:
	;
	v276 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v276)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	if v278 == int32(0) {
		goto L33
	} else {
		goto L51
	}
L51:
	;
	v281 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v281)
	goto L33
L52:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 4)))
	v319 = v317 + v30
	goto L54
L53:
	;
	v319 = v30
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4))) = v319
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414740, 0, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v323, v28+int32(684), int32(16384), int32(32768), int32(65536))
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L22
	} else {
		goto L55
	}
L55:
	;
	v331 = int32(40)
	v341 = int32(32)
	v343 = int32(28)
	v344 = l0 + v343
	v346 = l0 + v341
	v349 = int32(160)
	v351 = int32(2)
	v353 = int32(4)
	v356 = v312 << (uint(v351) % 32)
	v358 = v356 + v353
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v364 = F_strlen(m, v28+v349)
	mBase = m.M
	v371 = int32(0)
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v372 == v371 {
		v378 = v371
		goto L56
	} else {
		goto L57
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(116))), 0, 8))) = int64(4)
	v385 = int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(104))), 0, 4))) = l0 + v385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(100))), 0, 4))) = v378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(96))), 0, 4))) = l0 + v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(92))), 0, 4))) = v364 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(84))), 0, 4))) = v359 << (uint(v351) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(80))), 0, 4))) = l2 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(76))), 0, 4))) = v312*int32(80) + v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(72))), 0, 4))) = l2 + v331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(68))), 0, 4))) = v359*v343 + v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(-64))), 0, 4))) = l0 + int32(36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(60))), 0, 4))) = int32(120)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(56))), 0, 4))) = l2 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(52))), 0, 4))) = v319<<(uint(v351)%32) + v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(48))), 0, 4))) = l2 + v341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v385)), 0, 4))) = v356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(40))), 0, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(36))), 0, 4))) = v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(28))), 0, 4))) = v356
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(24))), 0, 4))) = v346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(20))), 0, 4))) = v358
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(108))), 0, 4))) = int32(base.Ui32(v312+int32(63))>>(uint(int32(3))%32)) & int32(536870904) * int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4))) = int32(848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = int32(712)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(112))), 0, 4))) = v28 + int32(148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(88))), 0, 4))) = v28 + int32(672)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(32))), 0, 4))) = v28 + int32(152)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(16))), 0, 4))) = v28 + int32(156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v28 + int32(676)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v28 + int32(680)
	v489 = F_multi_alloc_root(m, v28+int32(684), v28)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L22
	} else {
		goto L60
	}
L57:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v376 != 0 {
		v378 = int32(0)
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	v378 = v377
	goto L56
L59:
	;
	m.G0 = v28 + int32(720)
	return v832
L60:
	;
	if v489 == int32(0) {
		v832 = int32(0)
		goto L59
	} else {
		goto L61
	}
L61:
	;
	goto L62
L62:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v494 = int32(-1)
	v498 = base.I64_extend_i32_u(v312) * int64(76)
	v499 = base.I32_wrap_i64(v498)
	v501 = v499 + int32(4)
	if base.Ui32(v501) < base.Ui32(v499) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	if v508 != 0 {
		goto L73
	} else {
		goto L74
	}
L64:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L22
	} else {
		goto L72
	}
L65:
	;
	v503 = v494
	goto L67
L66:
	;
	v503 = v501
	goto L67
L67:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v498)>>(uint(int64(32))%64))) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v507 = v494
	goto L70
L69:
	;
	v507 = v503
	goto L70
L70:
	;
	v508 = F_alloc_root(m, v493, v507)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L64
	} else {
		goto L71
	}
L71:
	;
	goto L63
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4))) = v312
	v517 = int32(4)
	if v312 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	v817 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v817
	F_free_root(m, v28+int32(684), v817)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L22
	} else {
		goto L106
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v508 + v517
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 672, 4)))
	v714 = F___stpcpy(m, v711, v28+int32(160))
	mBase = m.M
	goto L88
L77:
	;
	v522 = int32(76)
	v523 = v499 - v522
	v525 = base.I32_div_u_s(v523, v522)
	v527 = v525 + int32(1)
	v529 = v527 & int32(3)
	if base.Ui32(int32(228)) <= base.Ui32(v523) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v542 = int32(0)
	v543 = v527 & int32(134217724)
	goto L81
L79:
	;
	v643 = v517
	goto L80
L80:
	;
	v652 = v643 + v508 + int32(48)
	v653 = v529
	goto L85
L81:
	;
	v560 = v542 + v508
	v563 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(48))), 0, 4))) = v563
	v567, v567__h = 0x0, 0x0
	v568 = int32(0)
	base.Simd_p_v128_store(m, v560+int32(52), v568, v567, v567__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(68))), 0, 2))) = uint16(v568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(124))), 0, 4))) = v563
	base.Simd_p_v128_store(m, v560+int32(128), v568, v14, v14__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(144))), 0, 2))) = uint16(v568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(200))), 0, 4))) = v563
	base.Simd_p_v128_store(m, v560+int32(204), v568, v14, v14__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(220))), 0, 2))) = uint16(v568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(276))), 0, 4))) = v563
	base.Simd_p_v128_store(m, v560+int32(280), v568, v14, v14__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(296))), 0, 2))) = uint16(v568)
	v613 = v543 - int32(4)
	if v613 != 0 {
		v542 = v542 + int32(304)
		v543 = v613
		goto L81
	} else {
		goto L83
	}
L82:
	;
	if v529 == int32(0) {
		goto L76
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	v643 = v542 + int32(308)
	goto L80
L85:
	;
	v672, v672__h = 0x0, 0x0
	v673 = int32(0)
	base.Simd_p_v128_store(m, v652, v673, v672, v672__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 2))) = uint16(v673)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652-int32(4))), 0, 4))) = int32(18521900)
	v684 = v653 - int32(1)
	if v684 != 0 {
		v652 = v652 + int32(76)
		v653 = v684
		goto L85
	} else {
		goto L87
	}
L86:
	;
	goto L76
L87:
	;
	goto L86
L88:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 680, 4)))
	base.MemoryFill(m, v715, int32(0), int32(712))
	if v358 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 156, 4)))
	base.MemoryFill(m, v719, int32(0), v358)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v722 = int32(0)
	v723 = base.B2i32(v356 == v722)
	if v723 == v722 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 4)))
	base.MemoryFill(m, v726, int32(0), v356)
	goto L94
L93:
	;
	goto L94
L94:
	;
	if v723 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	base.MemoryFill(m, v731, int32(0), v356)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4))) = int32(0)
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 680, 4)))
	v742 = int32(560)
	base.Simd_p_fx672(m, v28, v739)
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 716, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 592, 4))) = v748
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v739 + v742
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 156, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 116, 4))) = v754
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 412, 4))) = v756
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v762 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 184, 1))))
	if v762 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v765 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 184, 1))) = uint8(v765)
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 168, 4)))
	F_my_free(m, v767)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L22
	} else {
		goto L101
	}
L99:
	;
	v771 = v739
	goto L100
L100:
	;
	v772 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 176, 4))) = v772
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 172, 4))) = v760
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 168, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 164, 4))) = v759
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 440, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 552, 4))) = int32(13)
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v782 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 504, 1))) = uint8(v782)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 468, 4))) = v781
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 32, 4))) = l1
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 109, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 507, 1))) = uint8(v786)
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 111, 1))))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 676, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 4))) = v789
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 656, 4))) = l1 + int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 596, 1))) = uint8(v788)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 672, 4)))
	F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m, l1, v789, int32(8953159), v772, int32(8866211), v796, v782)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L22
	} else {
		goto L102
	}
L101:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 680, 4)))
	v771 = v770
	goto L100
L102:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 676, 4)))
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 268, 4))) = v801
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 300, 4))) = v803
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 684, 4))) = int32(64)
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 1))))
	if v807 == int32(1) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v811 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 344, 8))) = v811
	goto L105
L104:
	;
	goto L105
L105:
	;
	v813 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 1))) = uint8(v813)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v750
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 680, 4)))
	v832 = v816
	goto L59
L106:
	;
	v832 = v817
	goto L59
}
