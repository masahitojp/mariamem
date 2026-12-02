package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Field_decimal14make_new_fieldEP11st_mem_rootP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v11 int32
	_ = v11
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int64
	_ = v83
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	v6, v6__h = 0x0, 0x0
	v11 = m.G0
	if l3 != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 332, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = F_memdup_root(m, l1, l0, v14)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				if v18 == int32(0) {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 484, 4)))
					v26 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4))) = v26
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = l2
					v29, v29__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v18, int32(48), v29, v29__h)
					base.Simd_p_v128_store(m, v18, int32(72), v6, v6__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 1))) = uint8(v26)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4)))
					if v25 != 0 {
						v39 = int32(2544)
					} else {
						v39 = int32(2545)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v36 & v39
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 196, 4)))
					m.T0[v43].(func(*base.Module, int32))(m, v18)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v46 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 89, 1))) = uint8(v46)
						return v18
					}
				}
			}
		}
	} else {
		v50 = F_alloc_root(m, l1, int32(152))
		mBase = m.M
		v51 = m.ExcPending
		if v51 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v50 == int32(0) {
				return int32(0)
			} else {
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v63 != 0 {
					v69 = int32(0)
					v70 = int32(8951523)
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 484, 4)))
					if v65 != 0 {
						v69 = int32(0)
						v70 = int32(8951523)
					} else {
						v69 = int32(1)
						v70 = int32(0)
					}
				}
				v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
				v74 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = v74
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v70
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v74
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(16038456)
				v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 8))) = v83
				v85, v85__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v50, int32(40), v85, v85__h)
				base.Simd_p_v128_store(m, v50, int32(56), v6, v6__h)
				base.Simd_p_v128_store(m, v50, int32(72), v6, v6__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 2))) = uint16(v74)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 92, 4))) = v62
				base.Simd_p_v128_store(m, v50, int32(116), v6, v6__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 132, 4))) = v74
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 96, 4))) = v69
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 139, 1))) = uint8(v73)
				v102 = v72 & int32(64)
				v104 = int32(base.Ui32(v102) >> (uint(int32(6)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 138, 1))) = uint8(v104)
				v106 = int32(38)
				if base.Ui32(v106) <= base.Ui32(v71) {
					v109 = v106
				} else {
					v109 = v71
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 136, 2))) = uint16(v109)
				v111 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 112, 4))) = v111
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 104, 8))) = int64(4607182418800017408)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 100, 4))) = v111
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4))) = v111
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 32, 4))) = int32(8951523)
				if v102|v73&int32(1) != 0 {
					v124 = v69 | v102
					if v73&int32(1) != 0 {
						v129 = v124 | int32(32)
					} else {
						v129 = v124
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 96, 4))) = v129
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(16947256)
				v135 = int32(1)
				v145 = v62&int32(65535) - base.B2i32(v71 != int32(0)) - (v73^int32(-1))&v135
				if v145 <= v135 {
					v148 = v135
				} else {
					v148 = v145
				}
				v150 = v148 & int32(65535)
				if base.Ui32(int32(65)) <= base.Ui32(v150) {
					v153 = int32(65)
				} else {
					v153 = v150
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 140, 2))) = uint16(v153)
				v156 = v153 - v109
				v157 = int32(9)
				v158 = base.I32_div_s(v156, v157)
				v159 = int32(-36)
				v161 = int32(2)
				v164 = int32(16035104)
				v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158*v159+v156<<(uint(v161)%32)+v164)), 0, 4)))
				v168 = base.I32_div_u_s(v109, v157)
				v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168*v159+v109<<(uint(v161)%32)+v164)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 144, 4))) = v166 + (v158+v168)<<(uint(v161)%32) + v180
				v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4))) = l2 + int32(168)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v183
				return v50
			}
		}
	}
}
func F__ZN13Field_decimal5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v210 int32
	_ = v210
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int64
	_ = v559
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v577 int32
	_ = v577
	var v595 int32
	_ = v595
	var v608 int32
	_ = v608
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v685 int32
	_ = v685
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v717 int32
	_ = v717
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v763 int32
	_ = v763
	var v776 int32
	_ = v776
	var v777, v777__h uint64
	_, _ = v777, v777__h
	var v780 int32
	_ = v780
	var v785 int32
	_ = v785
	var v790 int32
	_ = v790
	var v805 int32
	_ = v805
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v990 int32
	_ = v990
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1027 int32
	_ = v1027
	var v1028, v1028__h uint64
	_, _ = v1028, v1028__h
	var v1031 int32
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1042 int32
	_ = v1042
	var v1052 int32
	_ = v1052
	var v1067 int32
	_ = v1067
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1176 int32
	_ = v1176
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1215 int32
	_ = v1215
	var v1246 int32
	_ = v1246
	var v1270 int32
	_ = v1270
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1291 int32
	_ = v1291
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1312 int32
	_ = v1312
	var v1316 int32
	_ = v1316
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1346 int32
	_ = v1346
	var v1347 int32
	_ = v1347
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1363 int32
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1372 int32
	_ = v1372
	var v1378 int32
	_ = v1378
	var v1396, v1396__h uint64
	_, _ = v1396, v1396__h
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1407 int32
	_ = v1407
	var v1413 int32
	_ = v1413
	var v1434 int32
	_ = v1434
	var v1440 int32
	_ = v1440
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1472 int32
	_ = v1472
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1482 int32
	_ = v1482
	var v1509 int32
	_ = v1509
	var v1511 int32
	_ = v1511
	var v1534 int32
	_ = v1534
	var v1537 int32
	_ = v1537
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1576 int32
	_ = v1576
	var v1601 int32
	_ = v1601
	var v1605 int32
	_ = v1605
	var v1607 int32
	_ = v1607
	var v1610 int32
	_ = v1610
	var v1615 int32
	_ = v1615
	var v1641 int32
	_ = v1641
	var v1670 int32
	_ = v1670
	var v1674 int32
	_ = v1674
	var v1694 int32
	_ = v1694
	var v1697 int32
	_ = v1697
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1709 int32
	_ = v1709
	var v1713 int32
	_ = v1713
	var v1741 int32
	_ = v1741
	var v1761 int32
	_ = v1761
	var v1765 int32
	_ = v1765
	var v1767 int32
	_ = v1767
	var v1768 int32
	_ = v1768
	var v1771 int32
	_ = v1771
	var v1776 int32
	_ = v1776
	var v1799 int32
	_ = v1799
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1810 int32
	_ = v1810
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1815 int64
	_ = v1815
	var v1819 int32
	_ = v1819
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1831 int32
	_ = v1831
	var v1859 int32
	_ = v1859
	var v1860 int64
	_ = v1860
	var v1863 int32
	_ = v1863
	var v1866 int32
	_ = v1866
	var v1868 int32
	_ = v1868
	var v1870 int32
	_ = v1870
	var v1878 int32
	_ = v1878
	var v1883 int32
	_ = v1883
	var v1907 int32
	_ = v1907
	var v1910 int32
	_ = v1910
	var v1912 int32
	_ = v1912
	var v1914 int32
	_ = v1914
	var v1920 int32
	_ = v1920
	v5 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(160)
	m.G0 = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 2))) = uint16(v5)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4))) = v30 + int32(80)
	goto L2
L1:
	;
	v1907 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 1))))
	if v1907 == int32(1) {
		goto L288
	} else {
		goto L289
	}
L2:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v40) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v1883 = v1767
	goto L1
L4:
	;
	v1859 = int32(m.ExcTag)
	v1860 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v30
	v1863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 1))))
	if v1863 == int32(1) {
		goto L279
	} else {
		goto L280
	}
L5:
	;
	v51 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v30+int32(56), l1, l2, l3, int32(18519724), v30+int32(52))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	v55 = l1
	v56 = l2
	goto L7
L7:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v58 = v55 + v56
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4)))
	v55 = v54
	v56 = v53
	goto L7
L9:
	;
	if v58 == v185 {
		goto L31
	} else {
		goto L32
	}
L10:
	;
	switch v91 - int32(43) {
	case 0, 2:
		goto L26
	default:
		goto L25
	}
L11:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v67 = v56
	v73 = v55
	goto L14
L12:
	;
	v111 = v55
	goto L13
L13:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v129 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(1)+v91)), 0, 1))))
	if v93&int32(8) == int32(0) {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	v111 = v58
	goto L13
L16:
	;
	v98 = int32(1)
	v101 = v67 - v98
	if v101 != 0 {
		v67 = v101
		v73 = v73 + v98
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v136 = int32(0)
	v137 = int32(1)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10364, 4)))
	if v138 < int32(2) {
		v185 = v111
		v192 = v136
		v193 = v137
		goto L9
	} else {
		goto L23
	}
L19:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 32, 4)))
	v135 = v130
	goto L18
L20:
	;
	goto L21
L21:
	;
	v131 = m.G1
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(372))), 0, 4)))
	goto L22
L22:
	;
	v135 = v134
	goto L18
L23:
	;
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 10072, 8))) = v141 + int64(1)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 2516, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 1060, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16248, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 688, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4))) = v151
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4))) = v148
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v135, int32(1), int32(1265), v147, v30+int32(32))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v185 = v111
	v192 = v136
	v193 = v137
	goto L9
L25:
	;
	v185 = v73
	v192 = int32(0)
	v193 = v5
	goto L9
L26:
	;
	v163 = v73 + int32(1)
	if v91 != int32(45) {
		v185 = v163
		v192 = v91
		v193 = v5
		goto L9
	} else {
		goto L27
	}
L27:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v166&int32(1) == int32(0) {
		v185 = v163
		v192 = v91
		v193 = v5
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v171 = int32(1)
	F__ZN13Field_decimal8overflowEb(m, l0, v171)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v1883 = v171
	goto L1
L30:
	;
	if v58 == v243 {
		v319 = v243
		v324 = v243
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v243 = v185
	goto L30
L32:
	;
	goto L33
L33:
	;
	v210 = v185
	goto L34
L34:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	if v232 != int32(48) {
		v243 = v210
		goto L30
	} else {
		goto L36
	}
L35:
	;
	v243 = v55 + v56
	goto L30
L36:
	;
	v236 = v210 + int32(1)
	if v236 != v58 {
		v210 = v236
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	if v58 == v319 {
		goto L46
	} else {
		goto L47
	}
L39:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v272 = v243 + (v55 + v56 - v243)
	v284 = v243
	goto L41
L40:
	;
	v319 = v284 + base.B2i32(v300 == int32(46))
	v324 = v284
	goto L38
L41:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(1)+v300)), 0, 1))))
	if v302&int32(4) == int32(0) {
		goto L40
	} else {
		goto L43
	}
L42:
	;
	v319 = v272
	v324 = v272
	goto L38
L43:
	;
	v308 = v284 + int32(1)
	if v308 != v58 {
		v284 = v308
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v498 != 0 {
		goto L69
	} else {
		goto L70
	}
L46:
	;
	v474 = v319
	v481 = v5
	v484 = v58
	v486 = v5
	goto L45
L47:
	;
	goto L48
L48:
	;
	v341 = v55 + v56
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v345 = v343 + int32(1)
	v349 = v319
	goto L50
L49:
	;
	if v373|int32(32) != int32(101) {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v373)), 0, 1))))
	if v375&int32(4) == int32(0) {
		goto L49
	} else {
		goto L52
	}
L51:
	;
	v474 = v341
	v481 = v5
	v484 = v341
	v486 = v5
	goto L45
L52:
	;
	v381 = v349 + int32(1)
	if v381 != v58 {
		v349 = v381
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v474 = v349
	v481 = v5
	v484 = v349
	v486 = v5
	goto L45
L55:
	;
	goto L56
L56:
	;
	v387 = int32(43)
	v389 = v349 + int32(1)
	if v389 == v58 {
		v397 = v389
		v398 = v387
		goto L57
	} else {
		goto L58
	}
L57:
	;
	if v397 == v58 {
		v446 = v397
		v454 = v5
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))))
	switch v391 - int32(43) {
	case 0, 2:
		goto L59
	default:
		v397 = v389
		v398 = v387
		goto L57
	}
L59:
	;
	v397 = v349 + int32(2)
	v398 = v391
	goto L57
L60:
	;
	v474 = v446
	v481 = v454
	v484 = v349
	v486 = v398
	goto L45
L61:
	;
	v402 = v397
	v410 = v5
	goto L62
L62:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 1))))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v427)), 0, 1))))
	if v429&int32(4) == int32(0) {
		v446 = v402
		v454 = v410
		goto L60
	} else {
		goto L64
	}
L63:
	;
	v474 = v341
	v481 = v438
	v484 = v349
	v486 = v398
	goto L45
L64:
	;
	v438 = v410*int32(10) + v427 - int32(48)
	if base.Ui32(int32(1024)) < base.Ui32(v438) {
		v446 = v402
		v454 = v438
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v442 = v402 + int32(1)
	if v442 != v58 {
		v402 = v442
		v410 = v438
		goto L62
	} else {
		goto L66
	}
L66:
	;
	goto L63
L67:
	;
	if v57 != 0 {
		goto L88
	} else {
		goto L89
	}
L68:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 10364, 4)))
	if v505 < int32(2) {
		v595 = v193
		goto L67
	} else {
		goto L73
	}
L69:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 32, 4)))
	v504 = v499
	goto L68
L70:
	;
	goto L71
L71:
	;
	v500 = m.G1
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+int32(372))), 0, 4)))
	goto L72
L72:
	;
	v504 = v503
	goto L68
L73:
	;
	if v474 == v58 {
		v595 = v193
		goto L67
	} else {
		goto L74
	}
L74:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519764, 0, 4)))
	v516 = v474
	goto L75
L75:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+int32(1)+v540)), 0, 1))))
	if v542&int32(8) != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v548 != 0 {
		goto L82
	} else {
		goto L83
	}
L77:
	;
	v546 = v516 + int32(1)
	if v58 != v546 {
		v516 = v546
		goto L75
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	goto L76
L80:
	;
	v595 = v193
	goto L67
L81:
	;
	v555 = int32(1)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 10364, 4)))
	if v556 < int32(2) {
		v595 = v555
		goto L67
	} else {
		goto L86
	}
L82:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 32, 4)))
	v554 = v549
	goto L81
L83:
	;
	goto L84
L84:
	;
	v550 = m.G1
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550+int32(372))), 0, 4)))
	goto L85
L85:
	;
	v554 = v553
	goto L81
L86:
	;
	v559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 10072, 8))) = v559 + int64(1)
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 2516, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 1060, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 16248, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v567)), 688, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v569
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v566
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v554, int32(1), int32(1265), v565, v30+int32(16))
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L4
	} else {
		goto L87
	}
L87:
	;
	v595 = v555
	goto L67
L88:
	;
	v608 = v57 + int32(1)
	goto L90
L89:
	;
	v608 = int32(0)
	goto L90
L90:
	;
	if v486 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v728 = base.B2i32(v192 == int32(45))
	if base.Ui32(v726) < base.Ui32(v725+v728) {
		goto L113
	} else {
		goto L114
	}
L92:
	;
	v700 = v324
	v704 = v319
	v705 = v319
	v708 = v481
	v717 = v5
	v725 = v324 + (v608 - v243)
	goto L91
L93:
	;
	goto L94
L94:
	;
	if v486 == int32(45) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v615 = v324 - v243
	if base.Ui32(v481) < base.Ui32(v615) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v622 = v484 - v319
	if base.Ui32(v481) < base.Ui32(v622) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v617 = v481
	goto L100
L99:
	;
	v617 = v615
	goto L100
L100:
	;
	v619 = v324 - v617
	v700 = v619
	v704 = v319
	v705 = v319
	v708 = v481 - v617
	v717 = v5
	v725 = v619 + (v608 - v243)
	goto L91
L101:
	;
	v624 = v481
	goto L103
L102:
	;
	v624 = v622
	goto L103
L103:
	;
	v625 = v319 + v624
	v626 = v481 - v624
	if v243 != v324 {
		v672 = v319
		v685 = v626
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v700 = v324
	v704 = v672
	v705 = v625
	v708 = v481
	v717 = v685
	v725 = v324 + (v608 - v243) + v625 - v672 + v685
	goto L91
L105:
	;
	if v624 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v672 = v319
	v685 = int32(0)
	goto L104
L107:
	;
	goto L108
L108:
	;
	v634 = v624
	v637 = v319
	goto L109
L109:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 1))))
	if v658 != int32(48) {
		v672 = v637
		v685 = v626
		goto L104
	} else {
		goto L111
	}
L110:
	;
	v672 = v625
	v685 = int32(0)
	goto L104
L111:
	;
	v661 = int32(1)
	v664 = v634 - v661
	if v664 != 0 {
		v634 = v664
		v637 = v637 + v661
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	F__ZN13Field_decimal8overflowEb(m, l0, v728)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L4
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v734 = v726 - v725
	v735 = v59 + v734
	if v700 == v243 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v1883 = int32(1)
	goto L1
L117:
	;
	if v486 != int32(43) {
		v1246 = v963
		goto L140
	} else {
		goto L141
	}
L118:
	;
	v963 = v735
	goto L117
L119:
	;
	goto L120
L120:
	;
	v737 = v700 - v243
	if base.Ui32(v737) < base.Ui32(int32(16)) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	v816 = (v700 - v805) & int32(7)
	if v816 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L122:
	;
	v790 = v735
	v805 = v243
	goto L121
L123:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v243+v725-(v59+v726)) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v746 = v737 & int32(-16)
	v748 = v735 + v746
	v750 = v243
	v753 = v735
	v763 = v746
	goto L125
L125:
	;
	v776 = int32(0)
	base.Simd_p_fx0(m, v750, v753)
	v780 = int32(16)
	v785 = v763 - v780
	if v785 != 0 {
		v750 = v750 + v780
		v753 = v753 + v780
		v763 = v785
		goto L125
	} else {
		goto L127
	}
L126:
	;
	if v737 == v746 {
		v963 = v748
		goto L117
	} else {
		goto L128
	}
L127:
	;
	goto L126
L128:
	;
	v790 = v748
	v805 = v243 + v746
	goto L121
L129:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v805-v700) {
		v963 = v857
		goto L117
	} else {
		goto L136
	}
L130:
	;
	v857 = v790
	v858 = v805
	goto L129
L131:
	;
	goto L132
L132:
	;
	v820 = v816
	v822 = v790
	v823 = v805
	goto L133
L133:
	;
	v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 1))) = uint8(v846)
	v848 = int32(1)
	v849 = v822 + v848
	v851 = v823 + v848
	v853 = v820 - v848
	if v853 != 0 {
		v820 = v853
		v822 = v849
		v823 = v851
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v857 = v849
	v858 = v851
	goto L129
L135:
	;
	goto L134
L136:
	;
	v887 = v857
	v888 = v858
	goto L137
L137:
	;
	v911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 1))) = uint8(v911)
	v913 = int32(1)
	v917 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v913)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v913)), 0, 1))) = uint8(v917)
	v919 = int32(2)
	v923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v919)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v919)), 0, 1))) = uint8(v923)
	v925 = int32(3)
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v925)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v925)), 0, 1))) = uint8(v929)
	v931 = int32(4)
	v935 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v931)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v931)), 0, 1))) = uint8(v935)
	v937 = int32(5)
	v941 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v937)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v937)), 0, 1))) = uint8(v941)
	v943 = int32(6)
	v947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v943)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v943)), 0, 1))) = uint8(v947)
	v949 = int32(7)
	v953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888+v949)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887+v949)), 0, 1))) = uint8(v953)
	v955 = int32(8)
	v956 = v887 + v955
	v958 = v888 + v955
	if v958 != v700 {
		v887 = v956
		v888 = v958
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v963 = v956
	goto L117
L139:
	;
	goto L138
L140:
	;
	v1270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	if v1270 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L141:
	;
	if v704 == v705 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if v717 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L143:
	;
	v1215 = v963
	goto L142
L144:
	;
	goto L145
L145:
	;
	v990 = v705 - v704
	if base.Ui32(v990) < base.Ui32(int32(16)) {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v1067 = (v705 - v1052) & int32(7)
	if v1067 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L147:
	;
	v1042 = v963
	v1052 = v704
	goto L146
L148:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v704-v963) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v997 = v990 & int32(-16)
	v999 = v963 + v997
	v1001 = v997
	v1003 = v963
	v1006 = v704
	goto L150
L150:
	;
	v1027 = int32(0)
	base.Simd_p_fx0(m, v1006, v1003)
	v1031 = int32(16)
	v1036 = v1001 - v1031
	if v1036 != 0 {
		v1001 = v1036
		v1003 = v1003 + v1031
		v1006 = v1006 + v1031
		goto L150
	} else {
		goto L152
	}
L151:
	;
	if v990 == v997 {
		v1215 = v999
		goto L142
	} else {
		goto L153
	}
L152:
	;
	goto L151
L153:
	;
	v1042 = v999
	v1052 = v704 + v997
	goto L146
L154:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v1052-v705) {
		v1215 = v1109
		goto L142
	} else {
		goto L161
	}
L155:
	;
	v1108 = v1052
	v1109 = v1042
	goto L154
L156:
	;
	goto L157
L157:
	;
	v1073 = v1052
	v1074 = v1042
	v1076 = v1067
	goto L158
L158:
	;
	v1097 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1073)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1074)), 0, 1))) = uint8(v1097)
	v1099 = int32(1)
	v1100 = v1074 + v1099
	v1102 = v1073 + v1099
	v1104 = v1076 - v1099
	if v1104 != 0 {
		v1073 = v1102
		v1074 = v1100
		v1076 = v1104
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v1108 = v1102
	v1109 = v1100
	goto L154
L160:
	;
	goto L159
L161:
	;
	v1138 = v1108
	v1139 = v1109
	goto L162
L162:
	;
	v1162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 0, 1))) = uint8(v1162)
	v1164 = int32(1)
	v1168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1164)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1164)), 0, 1))) = uint8(v1168)
	v1170 = int32(2)
	v1174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1170)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1170)), 0, 1))) = uint8(v1174)
	v1176 = int32(3)
	v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1176)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1176)), 0, 1))) = uint8(v1180)
	v1182 = int32(4)
	v1186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1182)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1182)), 0, 1))) = uint8(v1186)
	v1188 = int32(5)
	v1192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1188)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1188)), 0, 1))) = uint8(v1192)
	v1194 = int32(6)
	v1198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1194)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1194)), 0, 1))) = uint8(v1198)
	v1200 = int32(7)
	v1204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1138+v1200)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139+v1200)), 0, 1))) = uint8(v1204)
	v1206 = int32(8)
	v1207 = v1139 + v1206
	v1209 = v1138 + v1206
	if v1209 != v705 {
		v1138 = v1209
		v1139 = v1207
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v1215 = v1207
	goto L142
L164:
	;
	goto L163
L165:
	;
	v1246 = v1215
	goto L140
L166:
	;
	goto L167
L167:
	;
	if v717 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	base.MemoryFill(m, v1215, int32(48), v717)
	goto L170
L169:
	;
	goto L170
L170:
	;
	v1246 = v1215 + v717
	goto L140
L171:
	;
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v1341 = v59 + (v1339 - v608)
	if v57 != 0 {
		goto L198
	} else {
		goto L199
	}
L172:
	;
	if v734 <= int32(0) {
		goto L171
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v1280 = v734 - int32(1)
	if v486 != 0 {
		v1305 = v1280
		goto L177
	} else {
		goto L178
	}
L175:
	;
	if v734 == int32(0) {
		goto L171
	} else {
		goto L176
	}
L176:
	;
	base.MemoryFill(m, v59, int32(48), v734)
	goto L171
L177:
	;
	v1308 = v1305 + v59
	if v1308 == v1246-int32(1) {
		goto L190
	} else {
		goto L191
	}
L178:
	;
	if v192 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v1283 = int32(0)
	goto L181
L180:
	;
	v1283 = int32(-1)
	goto L181
L181:
	;
	if v1280 <= v1283 {
		v1305 = v1280
		goto L177
	} else {
		goto L182
	}
L182:
	;
	if v243 == v185 {
		v1305 = v1280
		goto L177
	} else {
		goto L183
	}
L183:
	;
	v1287 = v734 - int32(2)
	v1288 = v1287 - v1283
	v1291 = v243 + (v185 ^ int32(-1))
	if base.Ui32(v1288) < base.Ui32(v1291) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v1293 = v1288
	goto L186
L185:
	;
	v1293 = v1291
	goto L186
L186:
	;
	v1295 = v1293 + int32(1)
	if v1295 != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	base.MemoryFill(m, v59+(v726+(v725^int32(-1))-v1293), int32(48), v1295)
	goto L189
L188:
	;
	goto L189
L189:
	;
	v1305 = v1287 - v1293
	goto L177
L190:
	;
	v1312 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))) = uint8(v1312)
	v1316 = v1305 - int32(1)
	goto L192
L191:
	;
	v1316 = v1305
	goto L192
L192:
	;
	if v192 == int32(0) {
		v1325 = v1316
		goto L193
	} else {
		goto L194
	}
L193:
	;
	if v1325 == int32(-1) {
		goto L171
	} else {
		goto L196
	}
L194:
	;
	if v1316 == int32(-1) {
		v1325 = v1316
		goto L193
	} else {
		goto L195
	}
L195:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1316+v59)), 0, 1))) = uint8(v192)
	v1325 = v1316 - int32(1)
	goto L193
L196:
	;
	v1329 = v1325 + int32(1)
	if v1329 == int32(0) {
		goto L171
	} else {
		goto L197
	}
L197:
	;
	base.MemoryFill(m, v59, int32(32), v1329)
	goto L171
L198:
	;
	v1342 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 1))) = uint8(v1342)
	v1346 = v1341 + int32(1)
	goto L200
L199:
	;
	v1346 = v1341
	goto L200
L200:
	;
	v1347 = v1339 + v59
	if v486 != int32(45) {
		v1641 = v1346
		goto L201
	} else {
		goto L202
	}
L201:
	;
	if v1641 != v1347 {
		goto L253
	} else {
		goto L254
	}
L202:
	;
	if v708 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L203:
	;
	v1641 = v1615
	goto L201
L204:
	;
	if v1548 == v324 {
		v1615 = v1550
		goto L203
	} else {
		goto L241
	}
L205:
	;
	if v1482 == v1347 {
		v1548 = v700
		v1550 = v1482
		goto L204
	} else {
		goto L234
	}
L206:
	;
	v1482 = v1346
	goto L205
L207:
	;
	goto L208
L208:
	;
	v1353 = v708 - int32(1)
	v1355 = v1339 + v59 - v1346
	if base.Ui32(v1353) < base.Ui32(v1355) {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	v1434 = v1407
	v1440 = v1413
	goto L222
L210:
	;
	v1357 = v1353
	goto L212
L211:
	;
	v1357 = v1355
	goto L212
L212:
	;
	v1359 = v1357 + int32(1)
	if base.Ui32(v1359) < base.Ui32(int32(17)) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v1407 = v1346
	v1413 = v708
	goto L209
L214:
	;
	goto L215
L215:
	;
	v1363 = v1359 & int32(15)
	if v1363 != 0 {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1365 = v1363
	goto L218
L217:
	;
	v1365 = int32(16)
	goto L218
L218:
	;
	v1366 = v1359 - v1365
	v1372 = v1346
	v1378 = v1366
	goto L219
L219:
	;
	v1396, v1396__h = 0x3030303030303030, 0x3030303030303030
	base.Simd_p_v128_store(m, v1372, int32(0), v1396, v1396__h)
	v1399 = int32(16)
	v1402 = v1378 - v1399
	if v1402 != 0 {
		v1372 = v1372 + v1399
		v1378 = v1402
		goto L219
	} else {
		goto L221
	}
L220:
	;
	v1407 = v1346 + v1366
	v1413 = v708 - v1366
	goto L209
L221:
	;
	goto L220
L222:
	;
	if v1434 == v1347 {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	v1482 = v1475
	goto L205
L224:
	;
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v1458 != 0 {
		goto L228
	} else {
		goto L229
	}
L225:
	;
	goto L226
L226:
	;
	v1472 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 1))) = uint8(v1472)
	v1474 = int32(1)
	v1475 = v1434 + v1474
	v1477 = v1440 - v1474
	if v1477 != 0 {
		v1434 = v1475
		v1440 = v1477
		goto L222
	} else {
		goto L233
	}
L227:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 10364, 4)))
	if v595|base.B2i32(v1465 < int32(2)) == int32(0) {
		v1548 = v700
		v1550 = v1347
		goto L204
	} else {
		goto L232
	}
L228:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 32, 4)))
	v1464 = v1459
	goto L227
L229:
	;
	goto L230
L230:
	;
	v1460 = m.G1
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460+int32(372))), 0, 4)))
	goto L231
L231:
	;
	v1464 = v1463
	goto L227
L232:
	;
	v1883 = int32(0)
	goto L1
L233:
	;
	goto L223
L234:
	;
	if v700 == v324 {
		v1615 = v1482
		goto L203
	} else {
		goto L235
	}
L235:
	;
	v1509 = v700
	v1511 = v1482
	goto L236
L236:
	;
	v1534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 0, 1))) = uint8(v1534)
	v1537 = v1511 + int32(1)
	if v1537 == v1347 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v1542 = int32(1)
	v1548 = v1509 + v1542
	v1550 = v1511 + v1542
	goto L204
L238:
	;
	goto L237
L239:
	;
	v1540 = v1509 + int32(1)
	if v324 != v1540 {
		v1509 = v1540
		v1511 = v1537
		goto L236
	} else {
		goto L240
	}
L240:
	;
	v1641 = v1537
	goto L201
L241:
	;
	v1576 = v1548
	goto L242
L242:
	;
	v1601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 0, 1))))
	if v1601 == int32(48) {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	v1607 = int32(0)
	if v595 != 0 {
		v1883 = v1607
		goto L1
	} else {
		goto L248
	}
L244:
	;
	v1605 = v1576 + int32(1)
	if v324 != v1605 {
		v1576 = v1605
		goto L242
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	goto L243
L247:
	;
	v1615 = v1550
	goto L203
L248:
	;
	F__ZNK5Field11set_warningEji(m, l0, int32(1265))
	mBase = m.M
	v1610 = m.ExcPending
	if v1610 != 0 {
		goto L4
	} else {
		goto L249
	}
L249:
	;
	v1883 = v1607
	goto L1
L250:
	;
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 10364, 4)))
	if v1812 < int32(2) {
		v1883 = v1767
		goto L1
	} else {
		goto L277
	}
L251:
	;
	v1807 = m.G1
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807+int32(372))), 0, 4)))
	goto L276
L252:
	;
	v1799 = int32(0)
	if v1776 == v1347 {
		v1883 = v1799
		goto L1
	} else {
		goto L274
	}
L253:
	;
	if v705 == v484 {
		goto L256
	} else {
		goto L257
	}
L254:
	;
	v1709 = v1641
	v1713 = v705
	goto L255
L255:
	;
	if v1713 == v484 {
		goto L264
	} else {
		goto L265
	}
L256:
	;
	v1776 = v1641
	goto L252
L257:
	;
	goto L258
L258:
	;
	v1670 = v1641
	v1674 = v705
	goto L259
L259:
	;
	v1694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1674)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 0, 1))) = uint8(v1694)
	v1697 = v1670 + int32(1)
	if v1697 == v1347 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v1702 = int32(1)
	v1709 = v1670 + v1702
	v1713 = v1674 + v1702
	goto L255
L261:
	;
	goto L260
L262:
	;
	v1700 = v1674 + int32(1)
	if v1700 != v484 {
		v1670 = v1697
		v1674 = v1700
		goto L259
	} else {
		goto L263
	}
L263:
	;
	v1776 = v1697
	goto L252
L264:
	;
	v1776 = v1709
	goto L252
L265:
	;
	goto L266
L266:
	;
	v1741 = v1713
	goto L268
L267:
	;
	v1767 = int32(0)
	if v595 != 0 {
		v1883 = v1767
		goto L1
	} else {
		goto L272
	}
L268:
	;
	v1761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 0, 1))))
	if v1761 != int32(48) {
		goto L267
	} else {
		goto L270
	}
L269:
	;
	v1776 = v1709
	goto L252
L270:
	;
	v1765 = v1741 + int32(1)
	if v1765 != v484 {
		v1741 = v1765
		goto L268
	} else {
		goto L271
	}
L271:
	;
	goto L269
L272:
	;
	v1768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v1768 == int32(0) {
		goto L251
	} else {
		goto L273
	}
L273:
	;
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1768)), 32, 4)))
	v1811 = v1771
	goto L250
L274:
	;
	v1802 = v1339 + v59 - v1776
	if v1802 == int32(0) {
		v1883 = v1799
		goto L1
	} else {
		goto L275
	}
L275:
	;
	base.MemoryFill(m, v1776, int32(48), v1802)
	v1883 = v1799
	goto L1
L276:
	;
	v1811 = v1810
	goto L250
L277:
	;
	v1815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 10072, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 10072, 8))) = v1815 + int64(1)
	v1819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 2516, 4)))
	v1820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1819)), 0, 4)))
	v1821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1820)), 1060, 4)))
	v1822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v1823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1811)), 16248, 4)))
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 688, 4)))
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1824)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v1825
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v1822
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v1811, int32(0), int32(1265), v1821, v30)
	mBase = m.M
	v1831 = m.ExcPending
	if v1831 != 0 {
		goto L4
	} else {
		goto L278
	}
L278:
	;
	goto L3
L279:
	;
	v1866 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 1))) = uint8(v1866)
	goto L282
L280:
	;
	goto L281
L281:
	;
	{
		m.ExcTag = uint32(v1859)
		m.ExcVals[0] = uint64(v1860)
		m.ExcPending = 1
	}
	goto L286
L282:
	;
	v1868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4)))
	F_my_free(m, v1868)
	mBase = m.M
	v1870 = m.ExcPending
	if v1870 != 0 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	goto L281
L284:
	;
	m.ExcPending = 0
	m.G0 = v30
	F__ZSt9terminatev(m)
	mBase = m.M
	v1878 = m.ExcPending
	if v1878 != 0 {
		goto L286
	} else {
		goto L287
	}
L285:
	;
	goto L283
L286:
	;
	return int32(0)
L287:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L288:
	;
	v1910 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 1))) = uint8(v1910)
	goto L291
L289:
	;
	goto L290
L290:
	;
	m.G0 = v30 + int32(160)
	return v1883
L291:
	;
	v1912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4)))
	F_my_free(m, v1912)
	mBase = m.M
	v1914 = m.ExcPending
	if v1914 != 0 {
		goto L293
	} else {
		goto L294
	}
L292:
	;
	goto L290
L293:
	;
	m.ExcPending = 0
	m.G0 = v30
	F__ZSt9terminatev(m)
	mBase = m.M
	v1920 = m.ExcPending
	if v1920 != 0 {
		goto L286
	} else {
		goto L295
	}
L294:
	;
	goto L292
L295:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN13Field_decimal8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 float64
	_ = v18
	var v21 int32
	_ = v21
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519828, 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, int32(18519724), v9, v10, v6+int32(8), v6+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return float64(0)
	} else {
		m.G0 = v6 + int32(16)
		return v18
	}
}
func F__ZN13Field_longstr4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10, v10__h uint64
	_, _ = v10, v10__h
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = int32(18519724)
	v10, v10__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v6, int32(12), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 2))) = uint16(v3)
	v16 = v6 + int32(8)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, v16, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v32 = int32(m.ExcTag)
		v33 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
		if v36 == int32(1) {
			v39 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v39)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
			F_my_free(m, v41)
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				m.ExcPending = 0
				m.G0 = v6
				F__ZSt9terminatev(m)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v32)
					m.ExcVals[0] = uint64(v33)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v32)
				m.ExcVals[0] = uint64(v33)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2488, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 84, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v23, v24, v25, v27)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v32 = int32(m.ExcTag)
			v33 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v36 == int32(1) {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v39)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				F_my_free(m, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v32)
						m.ExcVals[0] = uint64(v33)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				{
					m.ExcTag = uint32(v32)
					m.ExcVals[0] = uint64(v33)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))))
			if v53 == int32(1) {
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v56)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
				F_my_free(m, v58)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					m.ExcPending = 0
					m.G0 = v6
					F__ZSt9terminatev(m)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v6 + int32(32)
					return v30
				}
			} else {
				m.G0 = v6 + int32(32)
				return v30
			}
		}
	}
}
