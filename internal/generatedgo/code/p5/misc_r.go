package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_RemoveCA(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var __phi49 int32
	_ = __phi49
	var v51 int32
	_ = v51
	var __phi51 int32
	_ = __phi51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v10 = int32(-173)
	if l0 == int32(0) {
		v101 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v101
L2:
	;
	if l1 == int32(0) {
		v101 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v21 = l0 + int32(92)
	v24 = F___pthread_mutex_lock(m, v21)
	mBase = m.M
	goto L5
L4:
	;
	if v24 != 0 {
		v101 = int32(-106)
		goto L1
	} else {
		goto L8
	}
L5:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v26 = int32(0)
	v37 = base.I32_rem_u_s(v17<<(uint(int32(16))%32)|v18<<(uint(int32(24))%32)|v16<<(uint(int32(8))%32)|v15, int32(11))
	v40 = l0 + v37<<(uint(int32(2))%32)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v41 == v26 {
		v88 = v26
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v95 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	goto L20
L10:
	;
	__phi49 = v41
	__phi51 = v40
	v49 = __phi49
	v51 = __phi51
	goto L11
L11:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 116, 1))))
	if l2 != v55 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v88 = v26
	goto L9
L13:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 120, 4)))
	if v83 != 0 {
		__phi49 = v83
		__phi51 = v49 + int32(120)
		v49 = __phi49
		v51 = __phi51
		goto L11
	} else {
		goto L18
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(92))), 0, 4)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 76, 8)))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 84, 8)))
	if base.I64_extend_i32_u(v57^v60)|(v63^v64)|(v67^v68) != int64(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	F_FreeSigner(m, v49, v75)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	v88 = int32(1)
	goto L9
L18:
	;
	goto L12
L19:
	;
	v101 = v88
	goto L1
L20:
	;
	goto L22
L22:
	;
	goto L19
}
func F_ReuseKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	v5 = int32(-173)
	switch l1 - int32(10) {
	case 0:
		v8 = F_wc_FreeRsaKey(m, l2)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
			if l2 == int32(0) {
				v54 = int32(-173)
			} else {
				v18 = int32(0)
				base.MemoryFill(m, l2, v18, int32(16508))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16480, 4))) = v12
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16488, 4))) = int32(-1)
				v25 = l2 + int32(2060)
				v30 = F_sp_init_multi(m, l2, v25, v18, v18, v18, v18)
				mBase = m.M
				if v30 != 0 {
					v49 = v30
				} else {
					v31 = int32(0)
					v44 = F_sp_init_multi(m, l2+int32(4120), l2+int32(6180), l2+int32(8240), l2+int32(10300), l2+int32(12360), l2+int32(14420))
					mBase = m.M
					if v44 == v31 {
						v49 = v31
					} else {
						F_sp_clear(m, l2)
						mBase = m.M
						F_sp_clear(m, v25)
						mBase = m.M
						v49 = v44
					}
				}
				v54 = v49
			}
			return v54
		}
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		v168 = v5
		return v168
	case 5:
		if l2 != 0 {
			F_sp_clear(m, l2)
			mBase = m.M
			F_sp_clear(m, l2+int32(2060))
			mBase = m.M
			F_sp_clear(m, l2+int32(4120))
			mBase = m.M
		} else {
		}
		v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		if l2 == int32(0) {
			v167 = int32(-173)
		} else {
			v152 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6184, 4))) = v152
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6180, 4))) = v147
			v162 = F_sp_init_multi(m, l2, l2+int32(2060), l2+int32(4120), v152, v152, v152)
			mBase = m.M
			if v162 != 0 {
				v167 = int32(-125)
			} else {
				v164 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6184, 4))) = v164
				v167 = v164
			}
		}
		v168 = v167
		return v168
	case 27:
		if l2 != 0 {
			F_sp_clear(m, l2+int32(24))
			mBase = m.M
			F_sp_clear(m, l2+int32(2084))
			mBase = m.M
			F_sp_clear(m, l2+int32(4144))
			mBase = m.M
			F_sp_forcezero(m, l2+int32(6208))
			mBase = m.M
		} else {
		}
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
		v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
		if l2 == int32(0) {
			v91 = int32(-173)
		} else {
			v74 = int32(0)
			base.MemoryFill(m, l2, v74, int32(8272))
			v87 = F_sp_init_multi(m, l2+int32(6208), l2+int32(24), l2+int32(2084), l2+int32(4144), v74, v74)
			mBase = m.M
			if v87 != 0 {
				v91 = int32(-125)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v69
				v91 = int32(0)
			}
		}
		return v91
	default:
		if l1 != int32(70) {
			v168 = v5
			return v168
		} else {
			if l2 != 0 {
				v97 = base.AtomicFence(m)
				v99 = l2 & int32(3)
				if v99 == int32(0) {
					base.MemoryFill(m, l2, int32(0), int32(104))
				} else {
					v106 = int32(4) - v99
					if v106 != 0 {
						base.MemoryFill(m, l2, int32(0), v106)
					} else {
					}
					v109 = l2 + v106
					v110 = int32(0)
					base.MemoryFill(m, v109, v110, int32(100))
					if v99 == v110 {
					} else {
						if v99 == int32(0) {
						} else {
							base.MemoryFill(m, v109+int32(100), int32(0), v99)
						}
					}
				}
				v123 = base.AtomicFence(m)
			} else {
			}
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
			if l2 == int32(0) {
				v137 = int32(-173)
			} else {
				v132 = int32(0)
				base.MemoryFill(m, l2, v132, int32(100))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v127
				v137 = v132
			}
			return v137
		}
	}
}
func F___rem_pio2(m *base.Module, l0 float64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v58 float64
	_ = v58
	var v59 float64
	_ = v59
	var v60 float64
	_ = v60
	var v68 float64
	_ = v68
	var v69 float64
	_ = v69
	var v70 float64
	_ = v70
	var v80 float64
	_ = v80
	var v81 float64
	_ = v81
	var v82 float64
	_ = v82
	var v90 float64
	_ = v90
	var v91 float64
	_ = v91
	var v92 float64
	_ = v92
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	var v118 float64
	_ = v118
	var v119 float64
	_ = v119
	var v120 float64
	_ = v120
	var v132 float64
	_ = v132
	var v133 float64
	_ = v133
	var v134 float64
	_ = v134
	var v142 float64
	_ = v142
	var v143 float64
	_ = v143
	var v144 float64
	_ = v144
	var v158 float64
	_ = v158
	var v161 float64
	_ = v161
	var v163 float64
	_ = v163
	var v164 float64
	_ = v164
	var v167 int32
	_ = v167
	var v178 float64
	_ = v178
	var v179 float64
	_ = v179
	var v184 float64
	_ = v184
	var v185 float64
	_ = v185
	var v197 float64
	_ = v197
	var v198 float64
	_ = v198
	var v203 float64
	_ = v203
	var v204 float64
	_ = v204
	var v206 float64
	_ = v206
	var v207 float64
	_ = v207
	var v209 float64
	_ = v209
	var v216 float64
	_ = v216
	var v224 float64
	_ = v224
	var v226 float64
	_ = v226
	var v229 float64
	_ = v229
	var v230 float64
	_ = v230
	var v232 float64
	_ = v232
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v278 int32
	_ = v278
	var v279 float64
	_ = v279
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v371 float64
	_ = v371
	var v377 int32
	_ = v377
	var v380 float64
	_ = v380
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v438 int32
	_ = v438
	var v440 float64
	_ = v440
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v533 int32
	_ = v533
	var v534 float64
	_ = v534
	var v535 float64
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v571 int32
	_ = v571
	var v573 float64
	_ = v573
	var v574 float64
	_ = v574
	var v576 float64
	_ = v576
	var v579 float64
	_ = v579
	var v582 float64
	_ = v582
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v590 float64
	_ = v590
	var v595 int32
	_ = v595
	var v628 int32
	_ = v628
	var v631 float64
	_ = v631
	var v639 float64
	_ = v639
	var v642 float64
	_ = v642
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v711 int32
	_ = v711
	var v745 int32
	_ = v745
	var v747 float64
	_ = v747
	var v750 int32
	_ = v750
	var v758 float64
	_ = v758
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v794 float64
	_ = v794
	var v797 float64
	_ = v797
	var v798 float64
	_ = v798
	var v805 int32
	_ = v805
	var v807 float64
	_ = v807
	var v808 float64
	_ = v808
	var v812 float64
	_ = v812
	var v818 float64
	_ = v818
	var v819 float64
	_ = v819
	var v825 int32
	_ = v825
	var v828 float64
	_ = v828
	var v833 int32
	_ = v833
	var v864 int32
	_ = v864
	var v877 float64
	_ = v877
	var v888 float64
	_ = v888
	var v890 float64
	_ = v890
	var v929 float64
	_ = v929
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v945 float64
	_ = v945
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v958 float64
	_ = v958
	var v959 int32
	_ = v959
	var v966 float64
	_ = v966
	var v972 float64
	_ = v972
	var v973 int32
	_ = v973
	var v975 float64
	_ = v975
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v997 int32
	_ = v997
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1061 int32
	_ = v1061
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1079 int32
	_ = v1079
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1091 int32
	_ = v1091
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1143 int32
	_ = v1143
	var v1152 int32
	_ = v1152
	var v1186 int32
	_ = v1186
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1198 int32
	_ = v1198
	var v1202 float64
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1206 float64
	_ = v1206
	var v1210 float64
	_ = v1210
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1226 float64
	_ = v1226
	var v1233 int32
	_ = v1233
	var v1236 int32
	_ = v1236
	var v1239 float64
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1249 float64
	_ = v1249
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1310 int32
	_ = v1310
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1360 int32
	_ = v1360
	var v1364 int32
	_ = v1364
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1431 int32
	_ = v1431
	var v1432 int32
	_ = v1432
	var v1436 int32
	_ = v1436
	var v1441 int32
	_ = v1441
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1496 int32
	_ = v1496
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1563 int32
	_ = v1563
	var v1569 int32
	_ = v1569
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1611 int32
	_ = v1611
	var v1618 int32
	_ = v1618
	var v1646 int32
	_ = v1646
	var v1651 int32
	_ = v1651
	var v1657 int32
	_ = v1657
	var v1663 int32
	_ = v1663
	var v1664 float64
	_ = v1664
	var v1665 float64
	_ = v1665
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1701 int32
	_ = v1701
	var v1703 float64
	_ = v1703
	var v1704 float64
	_ = v1704
	var v1706 float64
	_ = v1706
	var v1709 float64
	_ = v1709
	var v1712 float64
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1718 int32
	_ = v1718
	var v1720 float64
	_ = v1720
	var v1725 int32
	_ = v1725
	var v1758 int32
	_ = v1758
	var v1761 float64
	_ = v1761
	var v1768 float64
	_ = v1768
	var v1771 float64
	_ = v1771
	var v1815 int32
	_ = v1815
	var v1819 float64
	_ = v1819
	var v1826 int32
	_ = v1826
	var v1829 int32
	_ = v1829
	var v1835 float64
	_ = v1835
	var v1842 int32
	_ = v1842
	var v1845 int32
	_ = v1845
	var v1848 float64
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1856 float64
	_ = v1856
	var v1866 int32
	_ = v1866
	var v1876 int32
	_ = v1876
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1888 int32
	_ = v1888
	var v1901 int32
	_ = v1901
	var v1923 float64
	_ = v1923
	var v1927 float64
	_ = v1927
	var v1934 int32
	_ = v1934
	var v1937 int32
	_ = v1937
	var v1943 float64
	_ = v1943
	var v1950 int32
	_ = v1950
	var v1953 int32
	_ = v1953
	var v1956 float64
	_ = v1956
	var v1957 int32
	_ = v1957
	var v1964 float64
	_ = v1964
	var v1975 int32
	_ = v1975
	var v1983 float64
	_ = v1983
	var v1984 int32
	_ = v1984
	var v1997 float64
	_ = v1997
	var v1999 int32
	_ = v1999
	var v2001 int32
	_ = v2001
	var v2002 int32
	_ = v2002
	var v2033 float64
	_ = v2033
	var v2034 float64
	_ = v2034
	var v2035 int32
	_ = v2035
	var v2039 int32
	_ = v2039
	var v2043 int32
	_ = v2043
	var v2054 int32
	_ = v2054
	var v2096 int32
	_ = v2096
	var v2106 int32
	_ = v2106
	var v2130 int32
	_ = v2130
	var v2132 int32
	_ = v2132
	var v2145 int32
	_ = v2145
	var v2147 float64
	_ = v2147
	var v2149 int32
	_ = v2149
	var v2151 int32
	_ = v2151
	var v2185 float64
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2189 float64
	_ = v2189
	var v2193 float64
	_ = v2193
	var v2194 float64
	_ = v2194
	var v2197 float64
	_ = v2197
	var v2201 int32
	_ = v2201
	var v2203 float64
	_ = v2203
	var v2207 int32
	_ = v2207
	var v2241 int32
	_ = v2241
	var v2243 float64
	_ = v2243
	var v2248 float64
	_ = v2248
	var v2251 float64
	_ = v2251
	var v2338 int32
	_ = v2338
	var v2345 int32
	_ = v2345
	var v2353 float64
	_ = v2353
	var v2355 int32
	_ = v2355
	var v2357 int32
	_ = v2357
	var v2358 int32
	_ = v2358
	var v2389 int32
	_ = v2389
	var v2390 int32
	_ = v2390
	var v2391 float64
	_ = v2391
	var v2392 float64
	_ = v2392
	var v2396 int32
	_ = v2396
	var v2397 float64
	_ = v2397
	var v2401 int32
	_ = v2401
	var v2442 float64
	_ = v2442
	var v2444 int32
	_ = v2444
	var v2447 int32
	_ = v2447
	var v2480 float64
	_ = v2480
	var v2484 float64
	_ = v2484
	var v2488 float64
	_ = v2488
	var v2490 float64
	_ = v2490
	var v2491 float64
	_ = v2491
	var v2495 int32
	_ = v2495
	var v2496 float64
	_ = v2496
	var v2533 float64
	_ = v2533
	var v2535 float64
	_ = v2535
	var v2536 float64
	_ = v2536
	var v2540 int32
	_ = v2540
	var v2541 int32
	_ = v2541
	var v2551 float64
	_ = v2551
	var v2553 int32
	_ = v2553
	var v2556 int32
	_ = v2556
	var v2589 float64
	_ = v2589
	var v2593 float64
	_ = v2593
	var v2597 float64
	_ = v2597
	var v2599 float64
	_ = v2599
	var v2600 float64
	_ = v2600
	var v2604 int32
	_ = v2604
	var v2608 float64
	_ = v2608
	var v2610 int32
	_ = v2610
	var v2651 float64
	_ = v2651
	var v2653 int32
	_ = v2653
	var v2655 int32
	_ = v2655
	var v2687 float64
	_ = v2687
	var v2688 float64
	_ = v2688
	var v2692 int32
	_ = v2692
	var v2693 float64
	_ = v2693
	var v2730 float64
	_ = v2730
	var v2736 int32
	_ = v2736
	var v2737 float64
	_ = v2737
	var v2742 float64
	_ = v2742
	var v2748 float64
	_ = v2748
	var v2753 int32
	_ = v2753
	v3 = int32(0)
	v37 = m.G0
	v39 = v37 - int32(48)
	m.G0 = v39
	v41 = base.I64_reinterpret_f64(l0)
	v44 = base.I32_wrap_i64(int64(base.Ui64(v41) >> (uint(int64(32)) % 64)))
	v46 = v44 & int32(2147483647)
	if base.Ui32(v46) <= base.Ui32(int32(1074752122)) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v39 + int32(48)
	return v2753
L2:
	;
	if base.Ui32(int32(2146435072)) <= base.Ui32(v46) {
		goto L37
	} else {
		goto L38
	}
L3:
	;
	v158 = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	v161 = base.F64_add(l0, base.F64_mul(v158, float64(-1.5707963267341256)))
	v163 = base.F64_mul(v158, float64(6.077100506506192e-11))
	v164 = base.F64_sub(v161, v163)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v164
	v167 = int32(base.Ui32(v46) >> (uint(int32(20)) % 32))
	if v167-base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v164))>>(uint(int64(52))%64)))&int32(2047) < int32(17) {
		v206 = v164
		v207 = v161
		v209 = v163
		goto L32
	} else {
		goto L33
	}
L4:
	;
	if v44&int32(1048575) == int32(598523) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if base.Ui32(v46) <= base.Ui32(int32(1075594811)) {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	if base.Ui32(v46) <= base.Ui32(int32(1073928572)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if int64(0) <= v41 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	if int64(0) <= v41 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v58 = base.F64_add(l0, float64(-1.5707963267341256))
	v59 = float64(-6.077100506506192e-11)
	v60 = base.F64_add(v58, v59)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v60
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v58, v60), v59)
	v2753 = int32(1)
	goto L1
L12:
	;
	goto L13
L13:
	;
	v68 = base.F64_add(l0, float64(1.5707963267341256))
	v69 = float64(6.077100506506192e-11)
	v70 = base.F64_add(v68, v69)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v70
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v68, v70), v69)
	v2753 = int32(-1)
	goto L1
L14:
	;
	v80 = base.F64_add(l0, float64(-3.1415926534682512))
	v81 = float64(-1.2154201013012384e-10)
	v82 = base.F64_add(v80, v81)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v82
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v80, v82), v81)
	v2753 = int32(2)
	goto L1
L15:
	;
	goto L16
L16:
	;
	v90 = base.F64_add(l0, float64(3.1415926534682512))
	v91 = float64(1.2154201013012384e-10)
	v92 = base.F64_add(v90, v91)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v92
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v90, v92), v91)
	v2753 = int32(-2)
	goto L1
L17:
	;
	if base.Ui32(v46) <= base.Ui32(int32(1075183036)) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(int32(1094263290)) < base.Ui32(v46) {
		goto L2
	} else {
		goto L31
	}
L20:
	;
	if v46 == int32(1074977148) {
		goto L3
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v46 == int32(1075388923) {
		goto L3
	} else {
		goto L27
	}
L23:
	;
	if int64(0) <= v41 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v108 = base.F64_add(l0, float64(-4.712388980202377))
	v109 = float64(-1.8231301519518578e-10)
	v110 = base.F64_add(v108, v109)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v110
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v108, v110), v109)
	v2753 = int32(3)
	goto L1
L25:
	;
	goto L26
L26:
	;
	v118 = base.F64_add(l0, float64(4.712388980202377))
	v119 = float64(1.8231301519518578e-10)
	v120 = base.F64_add(v118, v119)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v120
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v118, v120), v119)
	v2753 = int32(-3)
	goto L1
L27:
	;
	if int64(0) <= v41 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v132 = base.F64_add(l0, float64(-6.2831853069365025))
	v133 = float64(-2.430840202602477e-10)
	v134 = base.F64_add(v132, v133)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v134
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v132, v134), v133)
	v2753 = int32(4)
	goto L1
L29:
	;
	goto L30
L30:
	;
	v142 = base.F64_add(l0, float64(6.2831853069365025))
	v143 = float64(2.430840202602477e-10)
	v144 = base.F64_add(v142, v143)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v144
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_add(base.F64_sub(v142, v144), v143)
	v2753 = int32(-4)
	goto L1
L31:
	;
	goto L3
L32:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_sub(base.F64_sub(v207, v206), v209)
	v2753 = base.I32_trunc_sat_f64_s(v158)
	goto L1
L33:
	;
	v178 = base.F64_mul(v158, float64(6.077100506303966e-11))
	v179 = base.F64_sub(v161, v178)
	v184 = base.F64_sub(base.F64_mul(v158, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(v161, v179), v178))
	v185 = base.F64_sub(v179, v184)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v185
	if v167-base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v185))>>(uint(int64(52))%64)))&int32(2047) < int32(50) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v206 = v185
	v207 = v179
	v209 = v184
	goto L32
L35:
	;
	goto L36
L36:
	;
	v197 = base.F64_mul(v158, float64(2.0222662487111665e-21))
	v198 = base.F64_sub(v179, v197)
	v203 = base.F64_sub(base.F64_mul(v158, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v179, v198), v197))
	v204 = base.F64_sub(v198, v203)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v204
	v206 = v204
	v207 = v198
	v209 = v203
	goto L32
L37:
	;
	v216 = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v216
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v216
	v2753 = int32(0)
	goto L1
L38:
	;
	goto L39
L39:
	;
	v224 = base.F64_reinterpret_i64(v41&int64(4503599627370495) | int64(4710765210229538816))
	v226 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(v224))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 8))) = v226
	v229 = float64(1.6777216e+07)
	v230 = base.F64_mul(base.F64_sub(v224, v226), v229)
	v232 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(v230))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 24, 8))) = v232
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 8))) = base.F64_mul(base.F64_sub(v230, v232), v229)
	v244 = v39 + int32(32)
	v250 = int32(4)
	goto L40
L40:
	;
	v278 = v250 - int32(1)
	v279 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8)))
	if base.F64_eq(v279, float64(0)) != 0 {
		v244 = v244 - int32(8)
		v250 = v278
		goto L40
	} else {
		goto L42
	}
L41:
	;
	v285 = v39 + int32(16)
	v286 = m.G0
	v288 = v286 - int32(560)
	m.G0 = v288
	v293 = int32(base.Ui32(v46)>>(uint(int32(20))%32)) - int32(1046)
	v297 = base.I32_div_s(v293-int32(3), int32(24))
	v298 = int32(0)
	if v298 < v297 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L41
L43:
	;
	v301 = v297
	goto L45
L44:
	;
	v301 = v298
	goto L45
L45:
	;
	v304 = v293 + v301*int32(-24)
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16354052, 0, 4)))
	v308 = v278 - int32(1)
	v309 = v306 + v308
	if v309 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v479 = v304 - int32(24)
	v480 = int32(0)
	if v480 < v306 {
		goto L64
	} else {
		goto L65
	}
L47:
	;
	v312 = v301 - v308
	v313 = v278 + v306
	if v309 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v316 = int32(2)
	v329 = v288 + int32(320)
	v331 = v3
	v332 = v301<<(uint(v316)%32) - v278<<(uint(v316)%32) + int32(16354072)
	goto L51
L49:
	;
	v393 = v312
	v394 = v3
	goto L50
L50:
	;
	if v313&int32(1) == int32(0) {
		goto L46
	} else {
		goto L60
	}
L51:
	;
	v363 = v312 + v331
	if int32(0) <= v363 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v393 = v312 + v387
	v394 = v387
	goto L50
L53:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332-int32(4))), 0, 4)))
	v371 = base.F64_convert_i32_s(v368)
	goto L55
L54:
	;
	v371 = float64(0)
	goto L55
L55:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 8))) = v371
	if int32(-1) <= v363 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4)))
	v380 = base.F64_convert_i32_s(v377)
	goto L58
L57:
	;
	v380 = float64(0)
	goto L58
L58:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+int32(8))), 0, 8))) = v380
	v387 = v331 + int32(2)
	if v313&int32(-2) != v387 {
		v329 = v329 + int32(16)
		v331 = v387
		v332 = v332 + int32(8)
		goto L51
	} else {
		goto L59
	}
L59:
	;
	goto L52
L60:
	;
	if v393 < int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v440 = float64(0)
	goto L63
L62:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393<<(uint(int32(2))%32))), 16354064, 4)))
	v440 = base.F64_convert_i32_s(v438)
	goto L63
L63:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(320)+v394<<(uint(int32(3))%32))), 0, 8))) = v440
	goto L46
L64:
	;
	v484 = v306
	goto L66
L65:
	;
	v484 = v480
	goto L66
L66:
	;
	v496 = v480
	v502 = v278<<(uint(int32(3))%32) + v288 + int32(304)
	goto L67
L67:
	;
	if v278 <= int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v694 = int32(48) - v304
	v696 = v288 + int32(476)
	v711 = v306
	goto L82
L69:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v496<<(uint(int32(3))%32))), 0, 8))) = v642
	if v496 != v484 {
		v496 = v496 + int32(1)
		v502 = v502 + int32(8)
		goto L67
	} else {
		goto L80
	}
L70:
	;
	v642 = float64(0)
	goto L69
L71:
	;
	goto L72
L72:
	;
	v533 = int32(0)
	v534 = float64(0)
	if v308 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v535 = v534
	v537 = v502
	v539 = v285
	v540 = v533
	goto L76
L74:
	;
	v590 = v534
	v595 = v533
	goto L75
L75:
	;
	if v278&int32(1) == int32(0) {
		v642 = v590
		goto L69
	} else {
		goto L79
	}
L76:
	;
	v571 = int32(8)
	v573 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539+v571)), 0, 8)))
	v574 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 8)))
	v576 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 8)))
	v579 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537+v571)), 0, 8)))
	v582 = base.F64_add(base.F64_mul(v573, v574), base.F64_add(base.F64_mul(v576, v579), v535))
	v583 = int32(16)
	v588 = v540 + int32(2)
	if v278&int32(2147483646) != v588 {
		v535 = v582
		v537 = v537 - v583
		v539 = v539 + v583
		v540 = v588
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v590 = v582
	v595 = v588
	goto L75
L78:
	;
	goto L77
L79:
	;
	v628 = int32(3)
	v631 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v595<<(uint(v628)%32))), 0, 8)))
	v639 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(320)+(v496+v308-v595)<<(uint(v628)%32))), 0, 8)))
	v642 = base.F64_add(base.F64_mul(v631, v639), v590)
	goto L69
L80:
	;
	goto L68
L81:
	;
	if int32(0) <= v1888 {
		goto L231
	} else {
		goto L232
	}
L82:
	;
	v745 = v711 << (uint(int32(3)) % 32)
	v747 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v745)), 0, 8)))
	if v711 <= int32(0) {
		v890 = v747
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v1815 = int32(24) - v304
	if int32(1024) <= v1815 {
		goto L212
	} else {
		goto L213
	}
L84:
	;
	if int32(1024) <= v479 {
		goto L95
	} else {
		goto L96
	}
L85:
	;
	v750 = int32(0)
	if v711 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v828 = v747
	v833 = v750
	v864 = v711
	goto L88
L87:
	;
	v758 = v747
	v760 = v745 + (v288 - int32(16))
	v762 = v288 + int32(480)
	v763 = v750
	goto L89
L88:
	;
	if v711&int32(1) == int32(0) {
		v890 = v828
		goto L84
	} else {
		goto L92
	}
L89:
	;
	v794 = float64(5.960464477539063e-08)
	v797 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(v758, v794)))
	v798 = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(v797, v798), v758))
	v805 = int32(8)
	v807 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760+v805)), 0, 8)))
	v808 = base.F64_add(v807, v797)
	v812 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(v808, v794)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762+int32(4))), 0, 4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(v812, v798), v808))
	v818 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 8)))
	v819 = base.F64_add(v818, v812)
	v825 = v763 + int32(2)
	if v711&int32(2147483646) != v825 {
		v758 = v819
		v760 = v760 - int32(16)
		v762 = v762 + v805
		v763 = v825
		goto L89
	} else {
		goto L91
	}
L90:
	;
	v828 = v819
	v833 = v825
	v864 = v711 - v825
	goto L88
L91:
	;
	goto L90
L92:
	;
	v877 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(v828, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(480)+v833<<(uint(int32(2))%32))), 0, 4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(v877, float64(-1.6777216e+07)), v828))
	v888 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864<<(uint(int32(3))%32)+v288-int32(8))), 0, 8)))
	v890 = base.F64_add(v888, v877)
	goto L84
L93:
	;
	v972 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(v966, float64(0.125))), float64(-8)), v966)
	v973 = base.I32_trunc_sat_f64_s(v972)
	v975 = base.F64_sub(v972, base.F64_convert_i32_s(v973))
	v976 = int32(0)
	v977 = base.B2i32(v479 <= v976)
	if v977 == v976 {
		goto L115
	} else {
		goto L116
	}
L94:
	;
	v966 = base.F64_mul(v958, base.F64_reinterpret_i64(base.I64_extend_i32_u(v959+int32(1023))<<(uint(int64(52))%64)))
	goto L93
L95:
	;
	v929 = base.F64_mul(v890, float64(8.98846567431158e+307))
	if base.Ui32(v479) < base.Ui32(int32(2047)) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	if int32(-1023) < v479 {
		v958 = v890
		v959 = v479
		goto L94
	} else {
		goto L104
	}
L98:
	;
	v958 = v929
	v959 = v479 - int32(1023)
	goto L94
L99:
	;
	goto L100
L100:
	;
	v936 = int32(3069)
	if base.Ui32(v936) <= base.Ui32(v479) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v939 = v936
	goto L103
L102:
	;
	v939 = v479
	goto L103
L103:
	;
	v958 = base.F64_mul(v929, float64(8.98846567431158e+307))
	v959 = v939 - int32(2046)
	goto L94
L104:
	;
	v945 = base.F64_mul(v890, float64(2.004168360008973e-292))
	if base.Ui32(int32(-1992)) < base.Ui32(v479) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v958 = v945
	v959 = v479 + int32(969)
	goto L94
L106:
	;
	goto L107
L107:
	;
	v952 = int32(-2960)
	if base.Ui32(v479) <= base.Ui32(v952) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v955 = v952
	goto L110
L109:
	;
	v955 = v479
	goto L110
L110:
	;
	v958 = base.F64_mul(v945, float64(2.004168360008973e-292))
	v959 = v955 + int32(1938)
	goto L94
L111:
	;
	if base.F64_eq(v1249, float64(0)) != 0 {
		goto L171
	} else {
		goto L172
	}
L112:
	;
	v1014 = int32(1)
	if v711 <= int32(0) {
		v1152 = v1014
		goto L121
	} else {
		goto L122
	}
L113:
	;
	if base.F64_ge(v975, float64(0.5)) != 0 {
		v1012 = int32(2)
		v1013 = v973
		goto L112
	} else {
		goto L120
	}
L114:
	;
	if v1003 <= int32(0) {
		v1249 = v975
		v1268 = v1003
		v1269 = v1002
		goto L111
	} else {
		goto L119
	}
L115:
	;
	v984 = v711<<(uint(int32(2))%32) + v288 + int32(476)
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 0, 4)))
	v986 = v985 >> (uint(v694) % 32)
	v988 = v985 - v986<<(uint(v694)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 0, 4))) = v988
	v1002 = v986 + v973
	v1003 = v988 >> (uint(int32(47)-v304) % 32)
	goto L114
L116:
	;
	goto L117
L117:
	;
	if v479 != 0 {
		goto L113
	} else {
		goto L118
	}
L118:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711<<(uint(int32(2))%32)+v288+int32(476))), 0, 4)))
	v1002 = v973
	v1003 = v997 >> (uint(int32(23)) % 32)
	goto L114
L119:
	;
	v1012 = v1003
	v1013 = v1002
	goto L112
L120:
	;
	v1249 = v975
	v1268 = int32(0)
	v1269 = v973
	goto L111
L121:
	;
	if v479 <= v976 {
		goto L147
	} else {
		goto L148
	}
L122:
	;
	v1017 = int32(0)
	if v711 != int32(1) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v1027 = v288 + int32(480)
	v1030 = v1017
	v1033 = int32(0)
	goto L126
L124:
	;
	v1097 = v1014
	v1098 = v1017
	goto L125
L125:
	;
	if v711&int32(1) == int32(0) {
		v1152 = v1097
		goto L121
	} else {
		goto L141
	}
L126:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4)))
	if v1033 != 0 {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	v1097 = v1087
	v1098 = v1091
	goto L125
L128:
	;
	v1073 = v1027 + int32(4)
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1073)), 0, 4)))
	if v1071 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	v1071 = int32(1)
	goto L128
L130:
	;
	v1066 = int32(16777215)
	goto L132
L131:
	;
	if v1061 == int32(0) {
		goto L129
	} else {
		goto L133
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 4))) = v1066 - v1061
	v1071 = int32(0)
	goto L128
L133:
	;
	v1066 = int32(16777216)
	goto L132
L134:
	;
	v1091 = v1030 + int32(2)
	if v711&int32(2147483646) != v1091 {
		v1027 = v1027 + int32(8)
		v1030 = v1091
		v1033 = v1086
		goto L126
	} else {
		goto L140
	}
L135:
	;
	v1086 = int32(0)
	v1087 = int32(1)
	goto L134
L136:
	;
	if v1074 == int32(0) {
		goto L135
	} else {
		goto L139
	}
L137:
	;
	v1079 = int32(16777215)
	goto L138
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1073)), 0, 4))) = v1079 - v1074
	v1086 = int32(1)
	v1087 = int32(0)
	goto L134
L139:
	;
	v1079 = int32(16777216)
	goto L138
L140:
	;
	goto L127
L141:
	;
	v1137 = v288 + int32(480) + v1098<<(uint(int32(2))%32)
	v1138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 4)))
	if v1097 != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v1152 = int32(1)
	goto L121
L143:
	;
	if v1138 == int32(0) {
		goto L142
	} else {
		goto L146
	}
L144:
	;
	v1143 = int32(16777215)
	goto L145
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 4))) = v1143 - v1138
	v1152 = int32(0)
	goto L121
L146:
	;
	v1143 = int32(16777216)
	goto L145
L147:
	;
	v1198 = v1013 + int32(1)
	if v1012 != int32(2) {
		v1249 = v975
		v1268 = v1012
		v1269 = v1198
		goto L111
	} else {
		goto L151
	}
L148:
	;
	switch v304 - int32(25) {
	case 0:
		v1186 = int32(8388607)
		goto L149
	case 1:
		goto L150
	default:
		goto L147
	}
L149:
	;
	v1191 = v711<<(uint(int32(2))%32) + v288 + int32(476)
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4))) = v1192 & v1186
	goto L147
L150:
	;
	v1186 = int32(4194303)
	goto L149
L151:
	;
	v1202 = base.F64_sub(float64(1), v975)
	v1203 = int32(2)
	if v1152&int32(1) != 0 {
		v1249 = v1202
		v1268 = v1203
		v1269 = v1198
		goto L111
	} else {
		goto L152
	}
L152:
	;
	v1206 = float64(1)
	if int32(1024) <= v479 {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	v1249 = base.F64_sub(v1202, base.F64_mul(v1239, base.F64_reinterpret_i64(base.I64_extend_i32_u(v1240+int32(1023))<<(uint(int64(52))%64))))
	v1268 = v1203
	v1269 = v1198
	goto L111
L154:
	;
	goto L153
L155:
	;
	v1210 = base.F64_mul(v1206, float64(8.98846567431158e+307))
	if base.Ui32(v479) < base.Ui32(int32(2047)) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	if int32(-1023) < v479 {
		v1239 = v1206
		v1240 = v479
		goto L154
	} else {
		goto L164
	}
L158:
	;
	v1239 = v1210
	v1240 = v479 - int32(1023)
	goto L154
L159:
	;
	goto L160
L160:
	;
	v1217 = int32(3069)
	if base.Ui32(v1217) <= base.Ui32(v479) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v1220 = v1217
	goto L163
L162:
	;
	v1220 = v479
	goto L163
L163:
	;
	v1239 = base.F64_mul(v1210, float64(8.98846567431158e+307))
	v1240 = v1220 - int32(2046)
	goto L154
L164:
	;
	v1226 = base.F64_mul(v1206, float64(2.004168360008973e-292))
	if base.Ui32(int32(-1992)) < base.Ui32(v479) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v1239 = v1226
	v1240 = v479 + int32(969)
	goto L154
L166:
	;
	goto L167
L167:
	;
	v1233 = int32(-2960)
	if base.Ui32(v479) <= base.Ui32(v1233) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v1236 = v1233
	goto L170
L169:
	;
	v1236 = v479
	goto L170
L170:
	;
	v1239 = base.F64_mul(v1226, float64(2.004168360008973e-292))
	v1240 = v1236 + int32(1938)
	goto L154
L171:
	;
	if v711 <= v306 {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	goto L173
L173:
	;
	goto L83
L174:
	;
	v1563 = v696 + v306<<(uint(int32(2))%32)
	v1569 = v711
	goto L192
L175:
	;
	v1288 = v711 - v306
	v1290 = v1288 & int32(3)
	v1291 = int32(0)
	if base.Ui32(v306-v711) <= base.Ui32(int32(-4)) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v1302 = v288 + int32(464) + v711<<(uint(int32(2))%32)
	v1304 = v1291
	v1308 = v711
	v1310 = v1288 & int32(-4)
	goto L179
L177:
	;
	v1360 = v1291
	v1364 = v711
	goto L178
L178:
	;
	if v1290 != 0 {
		goto L182
	} else {
		goto L183
	}
L179:
	;
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 0, 4)))
	v1337 = int32(4)
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302+v1337)), 0, 4)))
	v1342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302+int32(8))), 0, 4)))
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302+int32(12))), 0, 4)))
	v1349 = v1336 | (v1339 | (v1342 | (v1345 | v1304)))
	v1353 = v1308 - v1337
	v1355 = v1310 - v1337
	if v1355 != 0 {
		v1302 = v1302 - int32(16)
		v1304 = v1349
		v1308 = v1353
		v1310 = v1355
		goto L179
	} else {
		goto L181
	}
L180:
	;
	v1360 = v1349
	v1364 = v1353
	goto L178
L181:
	;
	goto L180
L182:
	;
	v1397 = v696 + v1364<<(uint(int32(2))%32)
	v1399 = v1360
	v1400 = v1290
	goto L185
L183:
	;
	v1441 = v1360
	goto L184
L184:
	;
	if v1441 == int32(0) {
		goto L174
	} else {
		goto L188
	}
L185:
	;
	v1431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4)))
	v1432 = v1431 | v1399
	v1436 = v1400 - int32(1)
	if v1436 != 0 {
		v1397 = v1397 - int32(4)
		v1399 = v1432
		v1400 = v1436
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v1441 = v1432
	goto L184
L187:
	;
	goto L186
L188:
	;
	v1482 = v711<<(uint(int32(2))%32) + v288 + int32(476)
	v1483 = v711
	v1496 = v479
	goto L189
L189:
	;
	v1517 = v1483 - int32(1)
	v1519 = v1496 - int32(24)
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 4)))
	if v1520 == int32(0) {
		v1482 = v1482 - int32(4)
		v1483 = v1517
		v1496 = v1519
		goto L189
	} else {
		goto L191
	}
L190:
	;
	v1888 = v1517
	v1901 = v1519
	goto L81
L191:
	;
	goto L190
L192:
	;
	v1598 = v1569 + int32(1)
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 0, 4)))
	if v1599 == int32(0) {
		v1563 = v1563 - int32(4)
		v1569 = v1598
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v1611 = v711
	v1618 = v288 + int32(312) + (v711+v278)<<(uint(int32(3))%32)
	goto L195
L194:
	;
	goto L193
L195:
	;
	v1646 = v1611 + v278
	v1651 = v1611 + int32(1)
	v1657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v1651+v301)<<(uint(int32(2))%32)+int32(16354064))), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(320)+v1646<<(uint(int32(3))%32))), 0, 8))) = base.F64_convert_i32_s(v1657)
	if v278 <= int32(0) {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	v711 = v1598
	goto L82
L197:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v1651<<(uint(int32(3))%32))), 0, 8))) = v1771
	if v1651 < v1598 {
		v1611 = v1651
		v1618 = v1618 + int32(8)
		goto L195
	} else {
		goto L208
	}
L198:
	;
	v1771 = float64(0)
	goto L197
L199:
	;
	goto L200
L200:
	;
	v1663 = int32(0)
	v1664 = float64(0)
	if v308 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v1665 = v1664
	v1667 = v1618
	v1669 = v285
	v1670 = v1663
	goto L204
L202:
	;
	v1720 = v1664
	v1725 = v1663
	goto L203
L203:
	;
	if v278&int32(1) == int32(0) {
		v1771 = v1720
		goto L197
	} else {
		goto L207
	}
L204:
	;
	v1701 = int32(8)
	v1703 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669+v1701)), 0, 8)))
	v1704 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667)), 0, 8)))
	v1706 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 0, 8)))
	v1709 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667+v1701)), 0, 8)))
	v1712 = base.F64_add(base.F64_mul(v1703, v1704), base.F64_add(base.F64_mul(v1706, v1709), v1665))
	v1713 = int32(16)
	v1718 = v1670 + int32(2)
	if v278&int32(2147483646) != v1718 {
		v1665 = v1712
		v1667 = v1667 - v1713
		v1669 = v1669 + v1713
		v1670 = v1718
		goto L204
	} else {
		goto L206
	}
L205:
	;
	v1720 = v1712
	v1725 = v1718
	goto L203
L206:
	;
	goto L205
L207:
	;
	v1758 = int32(3)
	v1761 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285+v1725<<(uint(v1758)%32))), 0, 8)))
	v1768 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(320)+(v1646-v1725)<<(uint(v1758)%32))), 0, 8)))
	v1771 = base.F64_add(base.F64_mul(v1761, v1768), v1720)
	goto L197
L208:
	;
	goto L196
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(480)+v1877<<(uint(int32(2))%32))), 0, 4))) = v1876
	v1888 = v1877
	v1901 = v1878
	goto L81
L210:
	;
	if base.F64_ge(v1856, float64(1.6777216e+07)) != 0 {
		goto L228
	} else {
		goto L229
	}
L211:
	;
	v1856 = base.F64_mul(v1848, base.F64_reinterpret_i64(base.I64_extend_i32_u(v1849+int32(1023))<<(uint(int64(52))%64)))
	goto L210
L212:
	;
	v1819 = base.F64_mul(v1249, float64(8.98846567431158e+307))
	if base.Ui32(v1815) < base.Ui32(int32(2047)) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	goto L214
L214:
	;
	if int32(-1023) < v1815 {
		v1848 = v1249
		v1849 = v1815
		goto L211
	} else {
		goto L221
	}
L215:
	;
	v1848 = v1819
	v1849 = v1815 - int32(1023)
	goto L211
L216:
	;
	goto L217
L217:
	;
	v1826 = int32(3069)
	if base.Ui32(v1826) <= base.Ui32(v1815) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1829 = v1826
	goto L220
L219:
	;
	v1829 = v1815
	goto L220
L220:
	;
	v1848 = base.F64_mul(v1819, float64(8.98846567431158e+307))
	v1849 = v1829 - int32(2046)
	goto L211
L221:
	;
	v1835 = base.F64_mul(v1249, float64(2.004168360008973e-292))
	if base.Ui32(int32(-1992)) < base.Ui32(v1815) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1848 = v1835
	v1849 = v1815 + int32(969)
	goto L211
L223:
	;
	goto L224
L224:
	;
	v1842 = int32(-2960)
	if base.Ui32(v1815) <= base.Ui32(v1842) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v1845 = v1842
	goto L227
L226:
	;
	v1845 = v1815
	goto L227
L227:
	;
	v1848 = base.F64_mul(v1835, float64(2.004168360008973e-292))
	v1849 = v1845 + int32(1938)
	goto L211
L228:
	;
	v1866 = base.I32_trunc_sat_f64_s(base.F64_mul(v1856, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(480)+v711<<(uint(int32(2))%32))), 0, 4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(v1866), float64(-1.6777216e+07)), v1856))
	v1876 = v1866
	v1877 = v711 + int32(1)
	v1878 = v304
	goto L209
L229:
	;
	goto L230
L230:
	;
	v1876 = base.I32_trunc_sat_f64_s(v1856)
	v1877 = v711
	v1878 = v479
	goto L209
L231:
	;
	v1923 = float64(1)
	if int32(1024) <= v1901 {
		goto L236
	} else {
		goto L237
	}
L232:
	;
	goto L233
L233:
	;
	if v1888 < int32(0) {
		goto L280
	} else {
		goto L281
	}
L234:
	;
	if v1888&int32(1) != 0 {
		goto L252
	} else {
		goto L253
	}
L235:
	;
	v1964 = base.F64_mul(v1956, base.F64_reinterpret_i64(base.I64_extend_i32_u(v1957+int32(1023))<<(uint(int64(52))%64)))
	goto L234
L236:
	;
	v1927 = base.F64_mul(v1923, float64(8.98846567431158e+307))
	if base.Ui32(v1901) < base.Ui32(int32(2047)) {
		goto L239
	} else {
		goto L240
	}
L237:
	;
	goto L238
L238:
	;
	if int32(-1023) < v1901 {
		v1956 = v1923
		v1957 = v1901
		goto L235
	} else {
		goto L245
	}
L239:
	;
	v1956 = v1927
	v1957 = v1901 - int32(1023)
	goto L235
L240:
	;
	goto L241
L241:
	;
	v1934 = int32(3069)
	if base.Ui32(v1934) <= base.Ui32(v1901) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1937 = v1934
	goto L244
L243:
	;
	v1937 = v1901
	goto L244
L244:
	;
	v1956 = base.F64_mul(v1927, float64(8.98846567431158e+307))
	v1957 = v1937 - int32(2046)
	goto L235
L245:
	;
	v1943 = base.F64_mul(v1923, float64(2.004168360008973e-292))
	if base.Ui32(int32(-1992)) < base.Ui32(v1901) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1956 = v1943
	v1957 = v1901 + int32(969)
	goto L235
L247:
	;
	goto L248
L248:
	;
	v1950 = int32(-2960)
	if base.Ui32(v1901) <= base.Ui32(v1950) {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1953 = v1950
	goto L251
L250:
	;
	v1953 = v1901
	goto L251
L251:
	;
	v1956 = base.F64_mul(v1943, float64(2.004168360008973e-292))
	v1957 = v1953 + int32(1938)
	goto L235
L252:
	;
	v1983 = v1964
	v1984 = v1888
	goto L254
L253:
	;
	v1975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(480)+v1888<<(uint(int32(2))%32))), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v1888<<(uint(int32(3))%32))), 0, 8))) = base.F64_mul(v1964, base.F64_convert_i32_s(v1975))
	v1983 = base.F64_mul(v1964, float64(5.960464477539063e-08))
	v1984 = v1888 - int32(1)
	goto L254
L254:
	;
	if v1888 != 0 {
		goto L255
	} else {
		goto L256
	}
L255:
	;
	v1997 = v1983
	v1999 = v1984<<(uint(int32(2))%32) + v288 + int32(476)
	v2001 = v1984<<(uint(int32(3))%32) + v288 - int32(8)
	v2002 = v1984 + int32(1)
	goto L258
L256:
	;
	goto L257
L257:
	;
	v2096 = v1888
	v2106 = v288 + v1888<<(uint(int32(3))%32)
	goto L261
L258:
	;
	v2033 = float64(5.960464477539063e-08)
	v2034 = base.F64_mul(v1997, v2033)
	v2035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2001)), 0, 8))) = base.F64_mul(v2034, base.F64_convert_i32_s(v2035))
	v2039 = int32(8)
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999+int32(4))), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2001+v2039)), 0, 8))) = base.F64_mul(v1997, base.F64_convert_i32_s(v2043))
	v2054 = v2002 - int32(2)
	if v2054 != 0 {
		v1997 = base.F64_mul(v2034, v2033)
		v1999 = v1999 - v2039
		v2001 = v2001 - int32(16)
		v2002 = v2054
		goto L258
	} else {
		goto L260
	}
L259:
	;
	goto L257
L260:
	;
	goto L259
L261:
	;
	v2130 = v1888 - v2096
	if v306 < v2130 {
		goto L264
	} else {
		goto L265
	}
L262:
	;
	goto L233
L263:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(160)+v2130<<(uint(int32(3))%32))), 0, 8))) = v2251
	if int32(0) < v2096 {
		v2096 = v2096 - int32(1)
		v2106 = v2106 - int32(8)
		goto L261
	} else {
		goto L278
	}
L264:
	;
	v2132 = v306
	goto L266
L265:
	;
	v2132 = v2130
	goto L266
L266:
	;
	if v2132 < int32(0) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v2251 = float64(0)
	goto L263
L268:
	;
	goto L269
L269:
	;
	if v2132 == int32(0) {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	if v2132&int32(1) != 0 {
		v2251 = v2203
		goto L263
	} else {
		goto L277
	}
L271:
	;
	v2203 = float64(0)
	v2207 = int32(0)
	goto L270
L272:
	;
	goto L273
L273:
	;
	v2145 = int32(0)
	v2147 = float64(0)
	v2149 = v2145
	v2151 = v2145
	goto L274
L274:
	;
	v2185 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2149+int32(16356840))), 0, 8)))
	v2186 = v2149 + v2106
	v2189 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2186+int32(8))), 0, 8)))
	v2193 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2149+int32(16356832))), 0, 8)))
	v2194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2186)), 0, 8)))
	v2197 = base.F64_add(base.F64_mul(v2185, v2189), base.F64_add(base.F64_mul(v2193, v2194), v2147))
	v2201 = v2151 + int32(2)
	if (v2132+int32(1))&int32(-2) != v2201 {
		v2147 = v2197
		v2149 = v2149 + int32(16)
		v2151 = v2201
		goto L274
	} else {
		goto L276
	}
L275:
	;
	v2203 = v2197
	v2207 = v2201
	goto L270
L276:
	;
	goto L275
L277:
	;
	v2241 = int32(3)
	v2243 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2207<<(uint(v2241)%32))), 16356832, 8)))
	v2248 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+(v2207+v2096)<<(uint(v2241)%32))), 0, 8)))
	v2251 = base.F64_add(base.F64_mul(v2243, v2248), v2203)
	goto L263
L278:
	;
	goto L262
L279:
	;
	if v1268 != 0 {
		goto L294
	} else {
		goto L295
	}
L280:
	;
	v2496 = float64(0)
	goto L279
L281:
	;
	goto L282
L282:
	;
	v2338 = int32(3)
	if v1888&v2338 == v2338 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	if base.Ui32(v1888) < base.Ui32(int32(3)) {
		v2496 = v2397
		goto L279
	} else {
		goto L290
	}
L284:
	;
	v2397 = float64(0)
	v2401 = v1888
	goto L283
L285:
	;
	goto L286
L286:
	;
	v2345 = int32(3)
	v2353 = float64(0)
	v2355 = v288 + int32(160) + v1888<<(uint(v2345)%32)
	v2357 = v1888
	v2358 = (v1888 + int32(1)) & v2345
	goto L287
L287:
	;
	v2389 = int32(1)
	v2390 = v2357 - v2389
	v2391 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2355)), 0, 8)))
	v2392 = base.F64_add(v2353, v2391)
	v2396 = v2358 - v2389
	if v2396 != 0 {
		v2353 = v2392
		v2355 = v2355 - int32(8)
		v2357 = v2390
		v2358 = v2396
		goto L287
	} else {
		goto L289
	}
L288:
	;
	v2397 = v2392
	v2401 = v2390
	goto L283
L289:
	;
	goto L288
L290:
	;
	v2442 = v2397
	v2444 = v2401<<(uint(int32(3))%32) + v288 + int32(136)
	v2447 = v2401 + int32(1)
	goto L291
L291:
	;
	v2480 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2444+int32(24))), 0, 8)))
	v2484 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2444+int32(16))), 0, 8)))
	v2488 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2444+int32(8))), 0, 8)))
	v2490 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2444)), 0, 8)))
	v2491 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(v2442, v2480), v2484), v2488), v2490)
	v2495 = v2447 - int32(4)
	if v2495 != 0 {
		v2442 = v2491
		v2444 = v2444 - int32(32)
		v2447 = v2495
		goto L291
	} else {
		goto L293
	}
L292:
	;
	v2496 = v2491
	goto L279
L293:
	;
	goto L292
L294:
	;
	v2533 = base.F64_neg(v2496)
	goto L296
L295:
	;
	v2533 = v2496
	goto L296
L296:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v2533
	v2535 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 160, 8)))
	v2536 = base.F64_sub(v2535, v2496)
	if v1888 <= int32(0) {
		v2693 = v2536
		goto L297
	} else {
		goto L298
	}
L297:
	;
	if v1268 != 0 {
		goto L309
	} else {
		goto L310
	}
L298:
	;
	v2540 = int32(3)
	v2541 = v1888 & v2540
	if base.Ui32(v2540) <= base.Ui32(v1888-int32(1)) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	v2551 = v2536
	v2553 = v288 + int32(192)
	v2556 = int32(0)
	goto L302
L300:
	;
	v2608 = v2536
	v2610 = int32(1)
	goto L301
L301:
	;
	if v2541 == int32(0) {
		v2693 = v2608
		goto L297
	} else {
		goto L305
	}
L302:
	;
	v2589 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553-int32(24))), 0, 8)))
	v2593 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553-int32(16))), 0, 8)))
	v2597 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553-int32(8))), 0, 8)))
	v2599 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2553)), 0, 8)))
	v2600 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(v2551, v2589), v2593), v2597), v2599)
	v2604 = v2556 + int32(4)
	if v1888&int32(2147483644) != v2604 {
		v2551 = v2600
		v2553 = v2553 + int32(32)
		v2556 = v2604
		goto L302
	} else {
		goto L304
	}
L303:
	;
	v2608 = v2600
	v2610 = v2556 + int32(5)
	goto L301
L304:
	;
	goto L303
L305:
	;
	v2651 = v2608
	v2653 = v288 + int32(160) + v2610<<(uint(int32(3))%32)
	v2655 = v2541
	goto L306
L306:
	;
	v2687 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2653)), 0, 8)))
	v2688 = base.F64_add(v2651, v2687)
	v2692 = v2655 - int32(1)
	if v2692 != 0 {
		v2651 = v2688
		v2653 = v2653 + int32(8)
		v2655 = v2692
		goto L306
	} else {
		goto L308
	}
L307:
	;
	v2693 = v2688
	goto L297
L308:
	;
	goto L307
L309:
	;
	v2730 = base.F64_neg(v2693)
	goto L311
L310:
	;
	v2730 = v2693
	goto L311
L311:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8))) = v2730
	m.G0 = v288 + int32(560)
	v2736 = v1269 & int32(7)
	v2737 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	if v41 < int64(0) {
		goto L312
	} else {
		goto L313
	}
L312:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.F64_neg(v2737)
	v2742 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_neg(v2742)
	v2753 = int32(0) - v2736
	goto L1
L313:
	;
	goto L314
L314:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v2737
	v2748 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v2748
	v2753 = v2736
	goto L1
}
func F_read_num(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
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
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = int32(2)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(v10)%32))), 15993264, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(v10)%32))), 15992964, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(v10)%32)+int32(15993776))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v24 = l0 + int32(8)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v22, v24, v25, v26)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v28
	v33 = int32(1)
	if v28 <= int32(0) {
		v76 = v15
		goto L6
	} else {
		goto L7
	}
L3:
	;
	return v130
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v120)), 0, 4))) = v124
	v130 = v121
	goto L3
L5:
	;
	v102 = int32(0)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v104 != 0 {
		goto L18
	} else {
		goto L19
	}
L6:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v81) < base.Ui32(v82) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v37 = v15
	v38 = v28
	goto L8
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v42) {
		v76 = v37
		goto L6
	} else {
		goto L10
	}
L9:
	;
	v76 = v55
	goto L6
L10:
	;
	v47 = int32(2)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42<<(uint(v47)%32))), 15993264, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37*int32(36)+v49<<(uint(v47)%32)+int32(15992928))), 0, 4)))
	if v55 <= int32(0) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = v58 + v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v59
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55<<(uint(int32(2))%32))), 15993776, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v63 | v64
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32) int32)(m, v67, v24, v59, v68)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v70
	if int32(0) < v70 {
		v37 = v55
		v38 = v70
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v120 = int32(16)
	v121 = v33
	v124 = int32(-1)
	goto L4
L15:
	;
	goto L16
L16:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76*int32(36)+int32(15992952))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v90
	if int32(1)<<(uint(v76)%32)&int32(135) != 0 {
		v130 = v33
		goto L3
	} else {
		goto L17
	}
L17:
	;
	goto L5
L18:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v105<<(uint(int32(2))%32))), 0, 4)))
	v110 = v109
	goto L20
L19:
	;
	v110 = v102
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v110
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v120 = int32(60)
	v121 = v102
	v124 = v115 - v116
	goto L4
}
func F_recursive_iterate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	if l0 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v42 = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L13
	}
L2:
	;
	return v39
L3:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v39 = int32(0)
	goto L2
L6:
	;
	v13 = int32(0)
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v13)), 0, 4)))
	v20 = F_recursive_iterate(m, v19, l1-int32(1), l2, l3)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L5
L9:
	;
	return int32(0)
L10:
	;
	if v20 != 0 {
		v39 = v20
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v25 = v13 + int32(4)
	if v25 != int32(1024) {
		v13 = v25
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L8
L13:
	;
	return v42
}
func F_routine_failure(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	if l0 == v3 {
		v31 = int32(8820700)
		v32 = v3
		v33 = int32(8551321)
	} else {
		if l0 != 0 {
			v20 = l0 + int32(88)
		} else {
			v20 = int32(27456944)
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548652, 0, 4)))
		if l0 != 0 {
			v26 = l0 + int32(607)
		} else {
			v26 = v25
		}
		if l0 != 0 {
			v30 = l0 + int32(95)
		} else {
			v30 = int32(27456960)
		}
		v31 = v26
		v32 = v21
		v33 = v30
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(20))), 0, 4))) = int32(8699531)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(8685389)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
	v47 = F_fprintf(m, v12, int32(8947846), v9)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		return
	} else {
		m.G0 = v9 + int32(32)
		return
	}
}
