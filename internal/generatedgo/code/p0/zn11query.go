package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_cache16invalidate_tableEP3THDPhm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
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
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	F__ZN11Query_cache4lockEP3THD(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405228, 0, 4)))
	if v8 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v119 = F___pthread_mutex_lock(m, int32(27405332))
	mBase = m.M
	v121 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405324, 0, 4))) = v121
	v123 = int32(27405268)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405268, 0, 4)))
	if v125 == v121 {
		goto L39
	} else {
		goto L40
	}
L4:
	;
	v12 = F_my_hash_search(m, int32(27405452), l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v12 == int32(0) {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	v18 = v12 + int32(32)
	if v16 == v18 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v20 = v16
	goto L8
L8:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v25 = int32(4)
	v27 = v20 - v24<<(uint(v25)%32)
	v29 = v27 - int32(32)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27-v25)), 0, 4)))
	v37 = v29 + v32<<(uint(v25)%32) + int32(40)
	v40 = F___pthread_rwlock_trywrlock(m, v37)
	mBase = m.M
	if v40 != int32(10) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L3
L10:
	;
	v107 = F_my_hash_delete(m, int32(27405388), v29)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L35
	}
L11:
	;
	goto L10
L12:
	;
	v45 = int32(-100)
	goto L13
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v47 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v60 = F___pthread_rwlock_trywrlock(m, v37)
	mBase = m.M
	if v60 != int32(10) {
		goto L11
	} else {
		goto L21
	}
L15:
	;
	goto L14
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v50 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v51 = base.AtomicFence(m)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v52 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v55 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v56 = base.AtomicFence(m)
	v58 = v45 + int32(2)
	if v58 != 0 {
		v45 = v58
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
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v66 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L11
L24:
	;
	v100 = F___pthread_rwlock_trywrlock(m, v37)
	mBase = m.M
	if v100 == int32(10) {
		goto L22
	} else {
		goto L34
	}
L25:
	;
	goto L26
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v76 = base.AtomicRmwCmpxchg32(m, v37, int32(4), v72, v72+int32(1))
	if v72 != v76 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v79 = v66 | int32(-2147483648)
	v81 = base.AtomicRmwCmpxchg32(m, v37, int32(0), v66, v79)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v83 = F___timedwait(m, v37, v79)
	mBase = m.M
	goto L29
L28:
	;
	goto L27
L29:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v91 = base.AtomicRmwCmpxchg32(m, v37, int32(4), v87, v87-int32(1))
	if v87 != v91 {
		goto L29
	} else {
		goto L31
	}
L30:
	;
	if v83 == int32(0) {
		goto L24
	} else {
		goto L32
	}
L31:
	;
	goto L30
L32:
	;
	if v83 != int32(27) {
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
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, int32(27405228), v29)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	if v112 != v18 {
		v20 = v112
		goto L8
	} else {
		goto L37
	}
L37:
	;
	goto L9
L38:
	;
	v149 = int32(27405320)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4)))
	v153 = v151 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405320, 0, 4))) = v153
	if v153 != 0 {
		goto L48
	} else {
		goto L49
	}
L39:
	;
	v129 = F___private_cond_signal(m, v123, int32(1))
	mBase = m.M
	goto L38
L40:
	;
	goto L41
L41:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405268, 12, 4)))
	if v130 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v132 = int32(27405276)
	goto L45
L43:
	;
	goto L44
L44:
	;
	goto L38
L45:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405276, 0, 4)))
	v139 = base.AtomicRmwCmpxchg32(m, v132, int32(0), v135, v135+int32(1))
	if v135 != v139 {
		goto L45
	} else {
		goto L47
	}
L46:
	;
	F___wasilibc_futex_wake_wasix(m, v132, int32(1))
	mBase = m.M
	goto L44
L47:
	;
	goto L46
L48:
	;
	v165 = F___pthread_mutex_unlock(m, int32(27405332))
	mBase = m.M
	return
L49:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
	if v156 != int32(1) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	F__ZN11Query_cache10free_cacheEv(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4))) = int32(2)
	goto L48
}
func F__ZN11Query_cache21send_result_to_clientEP3THDPcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v653 int32
	_ = v653
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v741 int32
	_ = v741
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v878 int32
	_ = v878
	var v885 int64
	_ = v885
	var v889 int64
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int64
	_ = v948
	var v949 int32
	_ = v949
	var v950 int64
	_ = v950
	var v951 int64
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1058 int32
	_ = v1058
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1102 int32
	_ = v1102
	var v1108 int32
	_ = v1108
	var v1115 int32
	_ = v1115
	var v1121 int32
	_ = v1121
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1155 int64
	_ = v1155
	var v1159 int32
	_ = v1159
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1175 int32
	_ = v1175
	var v1182 int32
	_ = v1182
	var v1197 int64
	_ = v1197
	var v1199, v1199__h uint64
	_, _ = v1199, v1199__h
	var v1200 int32
	_ = v1200
	var v1216 int32
	_ = v1216
	var v1220 int64
	_ = v1220
	var v1237 int32
	_ = v1237
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1254 int32
	_ = v1254
	var v1259 int32
	_ = v1259
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1296 int32
	_ = v1296
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1317 int32
	_ = v1317
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1338 int32
	_ = v1338
	var v1343 int32
	_ = v1343
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1362 int32
	_ = v1362
	var v1366 int32
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1370 int32
	_ = v1370
	var v1379 int32
	_ = v1379
	var v1383 int32
	_ = v1383
	var v1385 int32
	_ = v1385
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1392 int64
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1397 int32
	_ = v1397
	var v1399 int32
	_ = v1399
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1408 int32
	_ = v1408
	var v1410 int32
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1429 int32
	_ = v1429
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1482 int32
	_ = v1482
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1509 int32
	_ = v1509
	var v1515 int64
	_ = v1515
	var v1516 int64
	_ = v1516
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1524 int32
	_ = v1524
	var v1526 int32
	_ = v1526
	var v1529 int32
	_ = v1529
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1559 int32
	_ = v1559
	var v1564 int32
	_ = v1564
	var v1567 int32
	_ = v1567
	var v1572 int32
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1579 int32
	_ = v1579
	var v1582 int32
	_ = v1582
	var v1583 int32
	_ = v1583
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1593 int32
	_ = v1593
	var v1599 int32
	_ = v1599
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1610 int32
	_ = v1610
	var v1614 int32
	_ = v1614
	var v1618 int32
	_ = v1618
	var v1627 int32
	_ = v1627
	var v1634 int32
	_ = v1634
	var v1635 int32
	_ = v1635
	var v1638 int32
	_ = v1638
	var v1639 int32
	_ = v1639
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1669 int32
	_ = v1669
	var v1676 int32
	_ = v1676
	var v1679 int32
	_ = v1679
	var v1704 int32
	_ = v1704
	var v1706 int32
	_ = v1706
	var v1708 int32
	_ = v1708
	var v1711 int32
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1717 int32
	_ = v1717
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1732 int32
	_ = v1732
	var v1735 int32
	_ = v1735
	var v1737 int32
	_ = v1737
	var v1742 int32
	_ = v1742
	var v1743 int64
	_ = v1743
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1754 int32
	_ = v1754
	var v1758 int32
	_ = v1758
	var v1762 int32
	_ = v1762
	var v1764 int32
	_ = v1764
	var v1766 int32
	_ = v1766
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1789 int32
	_ = v1789
	var v1791 int32
	_ = v1791
	var v1795 int32
	_ = v1795
	var v1798 int32
	_ = v1798
	var v1804 int32
	_ = v1804
	var v1806 int32
	_ = v1806
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1813 int32
	_ = v1813
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1825 int32
	_ = v1825
	var v1826 int32
	_ = v1826
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1844 int32
	_ = v1844
	var v1848 int32
	_ = v1848
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1862 int32
	_ = v1862
	var v1865 int64
	_ = v1865
	var v1870 int32
	_ = v1870
	var v1871 int32
	_ = v1871
	var v1873 int32
	_ = v1873
	var v1874 int32
	_ = v1874
	var v1876 int32
	_ = v1876
	var v1879 int64
	_ = v1879
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1889 int32
	_ = v1889
	var v1890 int32
	_ = v1890
	var v1892 int32
	_ = v1892
	var v1896 int32
	_ = v1896
	var v1903 int64
	_ = v1903
	var v1907 int64
	_ = v1907
	var v1908 int32
	_ = v1908
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1915 int32
	_ = v1915
	var v1917 int32
	_ = v1917
	var v1925 int32
	_ = v1925
	var v1944 int32
	_ = v1944
	var v1945 int32
	_ = v1945
	var v1946 int32
	_ = v1946
	var v1949 int32
	_ = v1949
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1960 int32
	_ = v1960
	var v1963 int32
	_ = v1963
	var v1970 int32
	_ = v1970
	var v1971 int32
	_ = v1971
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1980 int32
	_ = v1980
	var v1987 int32
	_ = v1987
	var v1988 int32
	_ = v1988
	var v1994 int32
	_ = v1994
	var v1995 int32
	_ = v1995
	var v1996 int32
	_ = v1996
	var v1999 int32
	_ = v1999
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2007 int32
	_ = v2007
	var v2008 int32
	_ = v2008
	var v2010 int32
	_ = v2010
	var v2013 int32
	_ = v2013
	var v2020 int32
	_ = v2020
	var v2021 int32
	_ = v2021
	var v2023 int32
	_ = v2023
	var v2024 int32
	_ = v2024
	var v2026 int32
	_ = v2026
	var v2030 int32
	_ = v2030
	var v2037 int32
	_ = v2037
	var v2038 int32
	_ = v2038
	var v2044 int32
	_ = v2044
	var v2045 int32
	_ = v2045
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2053 int32
	_ = v2053
	var v2057 int32
	_ = v2057
	var v2063 int32
	_ = v2063
	var v2065 int32
	_ = v2065
	var v2066 int32
	_ = v2066
	var v2070 int32
	_ = v2070
	var v2075 int32
	_ = v2075
	var v2076 int32
	_ = v2076
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2081 int32
	_ = v2081
	var v2084 int32
	_ = v2084
	var v2088 int32
	_ = v2088
	var v2089 int32
	_ = v2089
	var v2090 int32
	_ = v2090
	var v2092 int32
	_ = v2092
	var v2093 int32
	_ = v2093
	var v2095 int32
	_ = v2095
	var v2101 int32
	_ = v2101
	var v2105 int32
	_ = v2105
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2119 int32
	_ = v2119
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2130 int32
	_ = v2130
	var v2133 int32
	_ = v2133
	var v2137 int32
	_ = v2137
	var v2138 int32
	_ = v2138
	var v2139 int32
	_ = v2139
	var v2141 int32
	_ = v2141
	var v2142 int32
	_ = v2142
	var v2144 int32
	_ = v2144
	var v2150 int32
	_ = v2150
	var v2154 int32
	_ = v2154
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2172 int32
	_ = v2172
	var v2176 int32
	_ = v2176
	var v2182 int32
	_ = v2182
	var v2186 int32
	_ = v2186
	var v2187 int32
	_ = v2187
	var v2195 int32
	_ = v2195
	var v2196 int32
	_ = v2196
	var v2204 int32
	_ = v2204
	var v2205 int32
	_ = v2205
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2237 int32
	_ = v2237
	var v2239 int32
	_ = v2239
	var v2240 int32
	_ = v2240
	var v2242 int32
	_ = v2242
	var v2244 int32
	_ = v2244
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2249 int32
	_ = v2249
	var v2254 int32
	_ = v2254
	var v2255 int32
	_ = v2255
	var v2257 int32
	_ = v2257
	var v2258 int32
	_ = v2258
	var v2260 int32
	_ = v2260
	var v2263 int32
	_ = v2263
	var v2270 int32
	_ = v2270
	var v2271 int32
	_ = v2271
	var v2273 int32
	_ = v2273
	var v2274 int32
	_ = v2274
	var v2276 int32
	_ = v2276
	var v2280 int32
	_ = v2280
	var v2287 int32
	_ = v2287
	var v2289 int32
	_ = v2289
	var v2294 int32
	_ = v2294
	var v2300 int32
	_ = v2300
	var v2301 int32
	_ = v2301
	var v2306 int32
	_ = v2306
	var v2307 int32
	_ = v2307
	var v2308 int32
	_ = v2308
	var v2309 int32
	_ = v2309
	var v2313 int32
	_ = v2313
	var v2317 int32
	_ = v2317
	var v2318 int32
	_ = v2318
	var v2328 int32
	_ = v2328
	var v2335 int32
	_ = v2335
	var v2336 int32
	_ = v2336
	var v2338 int32
	_ = v2338
	var v2339 int32
	_ = v2339
	var v2341 int32
	_ = v2341
	var v2344 int32
	_ = v2344
	var v2345 int32
	_ = v2345
	var v2346 int32
	_ = v2346
	var v2350 int32
	_ = v2350
	var v2354 int32
	_ = v2354
	var v2365 int32
	_ = v2365
	var v2372 int32
	_ = v2372
	var v2376 int32
	_ = v2376
	var v2402 int32
	_ = v2402
	var v2411 int32
	_ = v2411
	var v2439 int32
	_ = v2439
	var v2443 int32
	_ = v2443
	var v2446 int32
	_ = v2446
	var v2448 int32
	_ = v2448
	var v2449 int32
	_ = v2449
	var v2450 int32
	_ = v2450
	var v2456 int32
	_ = v2456
	var __phi2456 int32
	_ = __phi2456
	var v2459 int32
	_ = v2459
	var __phi2459 int32
	_ = __phi2459
	var v2483 int32
	_ = v2483
	var v2484 int32
	_ = v2484
	var v2488 int32
	_ = v2488
	var v2491 int32
	_ = v2491
	var v2495 int32
	_ = v2495
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2508 int32
	_ = v2508
	var v2513 int32
	_ = v2513
	var v2516 int32
	_ = v2516
	var __phi2516 int32
	_ = __phi2516
	var v2518 int32
	_ = v2518
	var __phi2518 int32
	_ = __phi2518
	var v2520 int32
	_ = v2520
	var __phi2520 int32
	_ = __phi2520
	var v2539 int32
	_ = v2539
	var v2547 int32
	_ = v2547
	var v2566 int32
	_ = v2566
	var v2568 int32
	_ = v2568
	var v2570 int32
	_ = v2570
	var v2571 int32
	_ = v2571
	var v2572 int32
	_ = v2572
	var v2575 int32
	_ = v2575
	var v2580 int32
	_ = v2580
	var v2581 int32
	_ = v2581
	var v2583 int32
	_ = v2583
	var v2584 int32
	_ = v2584
	var v2586 int32
	_ = v2586
	var v2589 int32
	_ = v2589
	var v2596 int32
	_ = v2596
	var v2597 int32
	_ = v2597
	var v2599 int32
	_ = v2599
	var v2600 int32
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2606 int32
	_ = v2606
	var v2613 int32
	_ = v2613
	var v2615 int32
	_ = v2615
	var v2623 int32
	_ = v2623
	var v2624 int32
	_ = v2624
	var v2629 int32
	_ = v2629
	var v2631 int32
	_ = v2631
	var v2633 int32
	_ = v2633
	var v2635 int32
	_ = v2635
	var v2636 int32
	_ = v2636
	var v2637 int32
	_ = v2637
	var v2645 int32
	_ = v2645
	var v2647 int32
	_ = v2647
	var v2650 int32
	_ = v2650
	var v2656 int32
	_ = v2656
	var v2663 int32
	_ = v2663
	var v2664 int32
	_ = v2664
	var v2666 int32
	_ = v2666
	var v2667 int32
	_ = v2667
	var v2669 int32
	_ = v2669
	var v2672 int32
	_ = v2672
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2682 int32
	_ = v2682
	var v2684 int32
	_ = v2684
	var v2693 int32
	_ = v2693
	var v2700 int32
	_ = v2700
	var v2704 int32
	_ = v2704
	var v2733 int32
	_ = v2733
	var v2739 int32
	_ = v2739
	var v2763 int32
	_ = v2763
	var v2766 int32
	_ = v2766
	var v2790 int32
	_ = v2790
	var v2815 int32
	_ = v2815
	var v2816 int32
	_ = v2816
	var v2817 int32
	_ = v2817
	var v2818 int32
	_ = v2818
	var v2819 int32
	_ = v2819
	var v2820 int32
	_ = v2820
	var v2821 int32
	_ = v2821
	var v2822 int32
	_ = v2822
	var v2823 int32
	_ = v2823
	var v2833 int32
	_ = v2833
	var v2852 int64
	_ = v2852
	var v2855 int64
	_ = v2855
	var v2858 int64
	_ = v2858
	var v2860 int32
	_ = v2860
	var v2866 int64
	_ = v2866
	var v2869 int32
	_ = v2869
	var v2873 int64
	_ = v2873
	var v2876 int32
	_ = v2876
	var v2877 int32
	_ = v2877
	var v2878 int32
	_ = v2878
	var v2881 int32
	_ = v2881
	var v2886 int32
	_ = v2886
	var v2896 int32
	_ = v2896
	var v2897 int32
	_ = v2897
	var v2898 int32
	_ = v2898
	var v2902 int32
	_ = v2902
	var v2905 int32
	_ = v2905
	var v2909 int32
	_ = v2909
	var v2911 int32
	_ = v2911
	var v2913 int32
	_ = v2913
	var v2944 int32
	_ = v2944
	var v2969 int32
	_ = v2969
	var v2981 int32
	_ = v2981
	var v2995 int32
	_ = v2995
	v4 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(1840)
	m.G0 = v26
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
	if v29 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v2981 + int32(1840)
	return v2995
L2:
	;
	v2969 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v2969)
	v2981 = v26
	v2995 = v2969
	goto L1
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v30 != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4)))
	if v31 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4059, 1))))
	if v35&int32(8) == int32(0) {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v40 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v40)
	v42 = l1 + l2
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 40, 4)))
	v47 = v45 + v40
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v48)), 0, 1))))
	if v50&int32(3) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 48, 4)))
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v291)), 0, 1))))
	switch v311 - int32(83) {
	case 0:
		goto L54
	default:
		goto L2
	case 4:
		goto L53
	}
L8:
	;
	v290 = l1
	v291 = v48
	v292 = v4
	goto L7
L9:
	;
	goto L10
L10:
	;
	if l2 == int32(0) {
		v290 = l1
		v291 = v48
		v292 = v4
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471312, 0, 4)))
	v62 = l1
	v63 = v4
	goto L13
L12:
	;
	v290 = v265
	v291 = v269 & int32(255)
	v292 = v267
	goto L7
L13:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	switch v80 - int32(9) {
	case 0, 1, 4, 23:
		goto L17
	default:
		v265 = v62
		v267 = v63
		v269 = v80
		goto L12
	case 26:
		v172 = v62
		goto L19
	case 31:
		goto L16
	case 36:
		goto L20
	case 38:
		goto L21
	}
L14:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
	v265 = v241
	v267 = v242
	v269 = v260
	goto L12
L15:
	;
	if base.Ui32(v241) < base.Ui32(v42) {
		v62 = v241
		v63 = v242
		goto L13
	} else {
		goto L51
	}
L16:
	;
	if v63 != 0 {
		goto L48
	} else {
		goto L49
	}
L17:
	;
	v241 = v62 + int32(1)
	v242 = v63
	goto L15
L18:
	;
	v241 = v211 + int32(1)
	v242 = v63
	goto L15
L19:
	;
	v175 = v172 + int32(1)
	if base.Ui32(v42) <= base.Ui32(v175) {
		v241 = v175
		v242 = v63
		goto L15
	} else {
		goto L43
	}
L20:
	;
	v161 = int32(45)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	if v162 != v161 {
		v265 = v62
		v267 = v63
		v269 = v161
		goto L12
	} else {
		goto L41
	}
L21:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	if v83 != int32(42) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v265 = v62
	v267 = v63
	v269 = int32(47)
	goto L12
L23:
	;
	goto L24
L24:
	;
	v88 = v62 + int32(2)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 1))))
	if v89 != int32(33) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v130 = v88
	goto L33
L26:
	;
	if base.Ui32(v88) < base.Ui32(v42) {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v100 = v88
	goto L30
L29:
	;
	v241 = v62 + int32(3)
	v242 = v63
	goto L15
L30:
	;
	v119 = v100 + int32(1)
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v120)), 0, 1))))
	if v122&int32(4) != 0 {
		v100 = v119
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v241 = v119
	v242 = v63
	goto L15
L32:
	;
	goto L31
L33:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))))
	if v148 == int32(42) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v241 = v130 + int32(2)
	v242 = v63
	goto L15
L35:
	;
	goto L34
L36:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(1))), 0, 1))))
	if v153 == int32(47) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v157 = v130 + int32(1)
	if base.Ui32(v157) < base.Ui32(v42) {
		v130 = v157
		goto L33
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v211 = v157
	goto L18
L41:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 1))))
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v165)), 0, 1))))
	if v167 != int32(26) {
		v265 = v62
		v267 = v63
		v269 = v161
		goto L12
	} else {
		goto L42
	}
L42:
	;
	v172 = v62 + int32(1)
	goto L19
L43:
	;
	v182 = v175
	goto L44
L44:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	if v200 == int32(10) {
		v211 = v182
		goto L18
	} else {
		goto L46
	}
L45:
	;
	v241 = v204
	v242 = v63
	goto L15
L46:
	;
	v204 = v182 + int32(1)
	if base.Ui32(v204) < base.Ui32(v42) {
		v182 = v204
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v265 = v62
	v267 = v63
	v269 = int32(40)
	goto L12
L49:
	;
	goto L50
L50:
	;
	v241 = v62 + int32(1)
	v242 = v62
	goto L15
L51:
	;
	goto L14
L52:
	;
	if int32(21) <= v42-v290 {
		goto L59
	} else {
		goto L60
	}
L53:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1, 1))))
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v324)), 0, 1))))
	if v326 != int32(73) {
		goto L2
	} else {
		goto L57
	}
L54:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 1, 1))))
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v314)), 0, 1))))
	if v316 != int32(69) {
		goto L2
	} else {
		goto L55
	}
L55:
	;
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 2, 1))))
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v319)), 0, 1))))
	if v321 == int32(76) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	goto L2
L57:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 2, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v329)), 0, 1))))
	if v331 != int32(84) {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	goto L52
L59:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471312, 0, 4)))
	v346 = v290 + int32(6)
	goto L62
L60:
	;
	goto L61
L61:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v488 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 2))))
	if v487 != v488 {
		goto L2
	} else {
		goto L81
	}
L62:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v366 = v346 + int32(1)
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v340)), 0, 1))))
	if v368 == int32(26) {
		v346 = v366
		goto L62
	} else {
		goto L64
	}
L63:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 48, 4)))
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v364)), 0, 1))))
	if v375 != int32(83) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L63
L65:
	;
	if v463 != 0 {
		goto L2
	} else {
		goto L80
	}
L66:
	;
	v463 = int32(0)
	goto L65
L67:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v378)), 0, 1))))
	if v380 != int32(81) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(2))), 0, 1))))
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v385)), 0, 1))))
	if v387 != int32(76) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(3))), 0, 1))))
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v392)), 0, 1))))
	if v394 != int32(95) {
		goto L66
	} else {
		goto L70
	}
L70:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(4))), 0, 1))))
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v399)), 0, 1))))
	if v401 != int32(78) {
		goto L66
	} else {
		goto L71
	}
L71:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(5))), 0, 1))))
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v406)), 0, 1))))
	if v408 != int32(79) {
		goto L66
	} else {
		goto L72
	}
L72:
	;
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(6))), 0, 1))))
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v413)), 0, 1))))
	if v415 != int32(95) {
		goto L66
	} else {
		goto L73
	}
L73:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(7))), 0, 1))))
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v420)), 0, 1))))
	if v422 != int32(67) {
		goto L66
	} else {
		goto L74
	}
L74:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(8))), 0, 1))))
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v427)), 0, 1))))
	if v429 != int32(65) {
		goto L66
	} else {
		goto L75
	}
L75:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(9))), 0, 1))))
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v434)), 0, 1))))
	if v436 != int32(67) {
		goto L66
	} else {
		goto L76
	}
L76:
	;
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(10))), 0, 1))))
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v441)), 0, 1))))
	if v443 != int32(72) {
		goto L66
	} else {
		goto L77
	}
L77:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(11))), 0, 1))))
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v448)), 0, 1))))
	if v450 != int32(69) {
		goto L66
	} else {
		goto L78
	}
L78:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 40, 4)))
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346+int32(12))), 0, 1))))
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v457)), 1, 1))))
	if v459&int32(8) != 0 {
		v463 = int32(1)
		goto L65
	} else {
		goto L79
	}
L79:
	;
	goto L66
L80:
	;
	goto L61
L81:
	;
	v491 = F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m, l0, int32(1))
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	return int32(0)
L83:
	;
	if v491 != 0 {
		goto L2
	} else {
		goto L84
	}
L84:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405228, 0, 4)))
	if v496 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	F__ZN11Query_cache6unlockEv(m)
	mBase = m.M
	v2944 = m.ExcPending
	if v2944 != 0 {
		goto L82
	} else {
		goto L569
	}
L86:
	;
	v499 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v499)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2451, 1))))
	if v501 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v870 = v848 + v869
	if v869 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L90:
	;
	if v292 != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))))
	if v833 == int32(1) {
		goto L158
	} else {
		goto L159
	}
L93:
	;
	v502 = v292
	goto L95
L94:
	;
	v502 = v290
	goto L95
L95:
	;
	v503 = int32(0)
	v505 = l0 + int32(76)
	v507 = l0 + int32(80)
	v508 = v42 - v502
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v512 = v508 + (v509 + int32(75))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 12, 4)))
	if v513 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v847 = v830
	v848 = v829
	goto L89
L97:
	;
	v536 = v502 + v508
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	if v508 != 0 {
		goto L108
	} else {
		goto L109
	}
L98:
	;
	v516 = base.B2i32(base.Ui32(v512) <= base.Ui32(v513))
	goto L100
L99:
	;
	v516 = v503
	goto L100
L100:
	;
	if v516 != 0 {
		goto L97
	} else {
		goto L101
	}
L101:
	;
	v517 = F__ZN13Binary_string10real_allocEm(m, v507, v512)
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L82
	} else {
		goto L102
	}
L102:
	;
	if v517 == int32(0) {
		goto L97
	} else {
		goto L103
	}
L103:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 20, 1))))
	if v523 == int32(1) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v526 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 20, 1))) = uint8(v526)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	F_my_free(m, v528)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L82
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 8, 4))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4))) = v522
	goto L96
L107:
	;
	goto L106
L108:
	;
	v541 = v502
	v544 = v537
	v547 = v503
	goto L111
L109:
	;
	v778 = v537
	v781 = v503
	goto L110
L110:
	;
	v798 = v778 - base.B2i32(v778 == v781)
	v799 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 1))) = uint8(v799)
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 8, 4))) = v798 - v801
	v804 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 1, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 1, 2))) = uint16(v804)
	goto L96
L111:
	;
	v564 = v541 + int32(1)
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))))
	switch v565 - int32(34) {
	case 0, 5:
		goto L122
	case 1:
		v677 = v564
		goto L119
	case 2, 3, 4, 6, 7, 8, 9, 10, 12:
		goto L118
	case 11:
		goto L120
	case 13:
		goto L121
	default:
		goto L123
	}
L112:
	;
	v778 = v754
	v781 = v757
	goto L110
L113:
	;
	if base.Ui32(v751) < base.Ui32(v536) {
		v541 = v751
		v544 = v754
		v547 = v757
		goto L111
	} else {
		goto L157
	}
L114:
	;
	v751 = v564
	v754 = v544 + int32(1)
	v757 = v547
	goto L113
L115:
	;
	if v544 == v547 {
		v751 = v741
		v754 = v544
		v757 = v547
		goto L113
	} else {
		goto L156
	}
L116:
	;
	v741 = v681 + int32(1)
	goto L115
L117:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 1))) = uint8(v565)
	goto L114
L118:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471312, 0, 4)))
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709+v565)), 0, 1))))
	if v711 != int32(26) {
		goto L117
	} else {
		goto L155
	}
L119:
	;
	if base.Ui32(v536) <= base.Ui32(v677) {
		goto L148
	} else {
		goto L149
	}
L120:
	;
	v665 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 1))))
	if v665 != int32(45) {
		goto L117
	} else {
		goto L146
	}
L121:
	;
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 1))))
	if v611 != int32(42) {
		goto L117
	} else {
		goto L131
	}
L122:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 1))) = uint8(v565)
	if base.Ui32(v536) <= base.Ui32(v564) {
		goto L114
	} else {
		goto L125
	}
L123:
	;
	if v565 != int32(96) {
		goto L118
	} else {
		goto L124
	}
L124:
	;
	goto L122
L125:
	;
	v575 = v544 + int32(2)
	v576 = v564
	goto L126
L126:
	;
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575-int32(1))), 0, 1))) = uint8(v599)
	if v599 == v565 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v751 = v576 + int32(1)
	v754 = v575
	v757 = v547
	goto L113
L128:
	;
	goto L127
L129:
	;
	v602 = int32(1)
	v605 = v576 + v602
	if base.Ui32(v605) < base.Ui32(v536) {
		v575 = v575 + v602
		v576 = v605
		goto L126
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 2, 1))))
	if v614 == int32(33) {
		goto L117
	} else {
		goto L132
	}
L132:
	;
	if v614 == int32(77) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 3, 1))))
	if v619 == int32(33) {
		goto L117
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v623 = v541 + int32(3)
	if base.Ui32(v536) <= base.Ui32(v623) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	goto L135
L137:
	;
	v751 = v623
	v754 = v544
	v757 = v547
	goto L113
L138:
	;
	goto L139
L139:
	;
	v629 = v536 - int32(3) - v541
	v630 = v541 + int32(5)
	goto L140
L140:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630-int32(2))), 0, 1))))
	if v653 != int32(42) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v751 = v536
	v754 = v544
	v757 = v547
	goto L113
L142:
	;
	v661 = int32(1)
	v664 = v629 - v661
	if v664 != 0 {
		v629 = v664
		v630 = v630 + v661
		goto L140
	} else {
		goto L145
	}
L143:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630-int32(1))), 0, 1))))
	if v658 != int32(47) {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v741 = v630
	goto L115
L145:
	;
	goto L141
L146:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471312, 0, 4)))
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 2, 1))))
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669+v670)), 0, 1))))
	if v672 != int32(26) {
		goto L117
	} else {
		goto L147
	}
L147:
	;
	v677 = v541 + int32(2)
	goto L119
L148:
	;
	v751 = v677
	v754 = v544
	v757 = v547
	goto L113
L149:
	;
	goto L150
L150:
	;
	v681 = v677
	goto L151
L151:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 1))))
	if v702 == int32(10) {
		goto L116
	} else {
		goto L153
	}
L152:
	;
	v751 = v706
	v754 = v544
	v757 = v547
	goto L113
L153:
	;
	v706 = v681 + int32(1)
	if base.Ui32(v706) < base.Ui32(v536) {
		v681 = v706
		goto L151
	} else {
		goto L154
	}
L154:
	;
	goto L152
L155:
	;
	v741 = v564
	goto L115
L156:
	;
	v743 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 1))) = uint8(v743)
	v746 = v544 + int32(1)
	v751 = v741
	v754 = v746
	v757 = v746
	goto L113
L157:
	;
	goto L112
L158:
	;
	v836 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v836)
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	F_my_free(m, v838)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L82
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v832
	v847 = l1
	v848 = l2
	goto L89
L161:
	;
	goto L160
L162:
	;
	v885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547260, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v885, int64(32))
	v889 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7192, 8)))
	v890 = base.I32_wrap_i64(v889)
	v891 = int32(2)
	v895 = int32(8)
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v911)), 0, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 120, 4)))
	v914 = m.T0[v913].(func(*base.Module, int32) int32)(m, v911)
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L82
	} else {
		goto L165
	}
L163:
	;
	if v869 == int32(0) {
		goto L162
	} else {
		goto L164
	}
L164:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	base.MemoryCopy(m, v847+v848+int32(3), v878, v869)
	goto L162
L165:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v923&int32(1) != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v926 = int32(128)
	goto L168
L167:
	;
	v926 = int32(0)
	goto L168
L168:
	;
	v937 = int32(base.Ui32(v890)>>(uint(v891)%32))&int32(1) | int32(base.Ui32(v890)>>(uint(v895)%32))&v891 | base.I32_wrap_i64(int64(base.Ui64(v889)>>(uint(int64(33))%64)))&int32(4) | int32(base.Ui32(v890)>>(uint(int32(21))%32))&v895 | v914<<(uint(int32(4))%32)&int32(48) | v926 | v923<<(uint(int32(3))%32)&int32(64) | v923<<(uint(int32(7))%32)&int32(256)
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 0, 4)))
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 4)))
	if v941 != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 0, 4)))
	v944 = v942
	goto L171
L170:
	;
	v944 = int32(-1)
	goto L171
L171:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 4)))
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 0, 4)))
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 4)))
	v948 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 8)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v950 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v951 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2152, 4))))
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2276, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2264, 4)))
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2520, 4)))
	v955 = v847 + (v870 + int32(3))
	v956 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 68, 4))) = v956
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 64, 4))) = v954
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 60, 4))) = v953
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 56, 4))) = v952
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 48, 8))) = v951
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 40, 8))) = v950
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 36, 4))) = v956
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 32, 4))) = v949
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 24, 8))) = v948
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 20, 4))) = v947
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 16, 4))) = v946
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 12, 4))) = v944
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 8, 4))) = v940
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 4, 4))) = v938
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 2, 2))) = uint16(v956)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 2))) = uint16(v937)
	v976 = F_my_hash_search(m, int32(27405388), v847, v870+int32(75))
	mBase = m.M
	v977 = m.ExcPending
	if v977 != 0 {
		goto L82
	} else {
		goto L172
	}
L172:
	;
	if v976 == int32(0) {
		goto L85
	} else {
		goto L173
	}
L173:
	;
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 28, 4)))
	v983 = v976 + v980<<(uint(int32(4))%32)
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v983+int32(76))), 0, 4)))
	if v986 == int32(0) {
		goto L85
	} else {
		goto L174
	}
L174:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 24, 4)))
	if v989 != int32(2) {
		goto L85
	} else {
		goto L175
	}
L175:
	;
	v993 = v983 + int32(40)
	v996 = F___pthread_rwlock_tryrdlock(m, v993)
	mBase = m.M
	if v996 != int32(10) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 28, 4)))
	v1067 = v976 + v1064<<(uint(int32(4))%32)
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067+int32(76))), 0, 4)))
	if v1070 != 0 {
		goto L202
	} else {
		goto L203
	}
L177:
	;
	goto L176
L178:
	;
	v1001 = int32(-100)
	goto L179
L179:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 4)))
	if v1003 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v1016 = F___pthread_rwlock_tryrdlock(m, v993)
	mBase = m.M
	if v1016 != int32(10) {
		goto L177
	} else {
		goto L187
	}
L181:
	;
	goto L180
L182:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 4, 4)))
	if v1006 != 0 {
		goto L181
	} else {
		goto L183
	}
L183:
	;
	v1007 = base.AtomicFence(m)
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 4)))
	if v1008 == int32(0) {
		goto L181
	} else {
		goto L184
	}
L184:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 4, 4)))
	if v1011 != 0 {
		goto L181
	} else {
		goto L185
	}
L185:
	;
	v1012 = base.AtomicFence(m)
	v1014 = v1001 + int32(2)
	if v1014 != 0 {
		v1001 = v1014
		goto L179
	} else {
		goto L186
	}
L186:
	;
	goto L181
L187:
	;
	goto L188
L188:
	;
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 4)))
	v1023 = int32(2147483647)
	if v1022&v1023 != v1023 {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	goto L177
L190:
	;
	v1058 = F___pthread_rwlock_tryrdlock(m, v993)
	mBase = m.M
	if v1058 == int32(10) {
		goto L188
	} else {
		goto L200
	}
L191:
	;
	goto L192
L192:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 4, 4)))
	v1034 = base.AtomicRmwCmpxchg32(m, v993, int32(4), v1030, v1030+int32(1))
	if v1030 != v1034 {
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v1036 = int32(-1)
	v1038 = base.AtomicRmwCmpxchg32(m, v993, int32(0), v1022, v1036)
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 8, 4)))
	v1041 = F___timedwait(m, v993, v1036)
	mBase = m.M
	goto L195
L194:
	;
	goto L193
L195:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 4, 4)))
	v1049 = base.AtomicRmwCmpxchg32(m, v993, int32(4), v1045, v1045-int32(1))
	if v1045 != v1049 {
		goto L195
	} else {
		goto L197
	}
L196:
	;
	if v1041 == int32(0) {
		goto L190
	} else {
		goto L198
	}
L197:
	;
	goto L196
L198:
	;
	if v1041 != int32(27) {
		goto L177
	} else {
		goto L199
	}
L199:
	;
	goto L190
L200:
	;
	goto L189
L201:
	;
	v1108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v1108&int32(24) == int32(0) {
		goto L219
	} else {
		goto L220
	}
L202:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 24, 4)))
	if v1071 == int32(2) {
		goto L201
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v1075 = v1067 + int32(40)
	goto L207
L205:
	;
	goto L204
L206:
	;
	goto L85
L207:
	;
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 4, 4)))
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 4)))
	v1087 = int32(1)
	v1091 = v1086 & int32(2147483647)
	if v1091 != v1087 {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	if v1098 != 0 {
		goto L216
	} else {
		goto L217
	}
L209:
	;
	v1094 = v1086 - v1087
	goto L211
L210:
	;
	v1094 = int32(0)
	goto L211
L211:
	;
	if v1091 != int32(2147483647) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1098 = v1094
	goto L214
L213:
	;
	v1098 = int32(0)
	goto L214
L214:
	;
	v1100 = base.AtomicRmwCmpxchg32(m, v1075, int32(0), v1086, v1098)
	if v1100 != v1086 {
		goto L207
	} else {
		goto L215
	}
L215:
	;
	goto L208
L216:
	;
	goto L206
L217:
	;
	v1102 = int32(0)
	if base.B2i32(v1085 == v1102)&base.B2i32(v1102 <= v1086) != 0 {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	F___wasilibc_futex_wake_wasix(m, v1075, v1091)
	mBase = m.M
	goto L216
L219:
	;
	v1155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547248, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v1155, int64(32))
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 28, 4)))
	if v1159 != 0 {
		goto L235
	} else {
		goto L236
	}
L220:
	;
	v1115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067+int32(92))), 0, 1))))
	if v1115&int32(4) == int32(0) {
		goto L219
	} else {
		goto L221
	}
L221:
	;
	v1121 = v1067 + int32(40)
	goto L223
L222:
	;
	goto L85
L223:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 4, 4)))
	v1132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1121)), 0, 4)))
	v1133 = int32(1)
	v1137 = v1132 & int32(2147483647)
	if v1137 != v1133 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	if v1144 != 0 {
		goto L232
	} else {
		goto L233
	}
L225:
	;
	v1140 = v1132 - v1133
	goto L227
L226:
	;
	v1140 = int32(0)
	goto L227
L227:
	;
	if v1137 != int32(2147483647) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1144 = v1140
	goto L230
L229:
	;
	v1144 = int32(0)
	goto L230
L230:
	;
	v1146 = base.AtomicRmwCmpxchg32(m, v1121, int32(0), v1132, v1144)
	if v1146 != v1132 {
		goto L223
	} else {
		goto L231
	}
L231:
	;
	goto L224
L232:
	;
	goto L222
L233:
	;
	v1148 = int32(0)
	if base.B2i32(v1131 == v1148)&base.B2i32(v1148 <= v1132) != 0 {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	F___wasilibc_futex_wake_wasix(m, v1121, v1137)
	mBase = m.M
	goto L232
L235:
	;
	v1169 = v26 + int32(1032)
	v1173 = v26 + int32(548)
	v1175 = v976 + int32(44)
	v1182 = v1159 << (uint(int32(4)) % 32)
	goto L238
L236:
	;
	goto L237
L237:
	;
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 16, 4)))
	if v1704 != v976 {
		goto L350
	} else {
		goto L351
	}
L238:
	;
	v1197 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 16, 8))) = v1197
	v1199, v1199__h = 0x0, 0x0
	v1200 = int32(0)
	base.Simd_p_v128_store(m, v1169, v1200, v1199, v1199__h)
	base.Simd_p_v128_store(m, v1173, v1200, v1199, v1199__h)
	base.Simd_p_v128_store(m, v1173, int32(16), v1199, v1199__h)
	base.Simd_p_v128_store(m, v26+int32(908), v1200, v1199, v1199__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1216, 4))) = v1200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1228, 4))) = v1200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1212, 4))) = v26 + int32(1208)
	v1216 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1208, 4))) = v1216
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1796, 8))) = v1197
	v1220 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1788, 8))) = v1220
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1780, 8))) = v1220
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1748, 8))) = v1197
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1740, 8))) = v1220
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1732, 8))) = v1220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1300, 4))) = v1200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1284, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1224, 4))) = v26 + int32(1220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1220, 4))) = v1216
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 4)))
	v1239 = v1237 + int32(32)
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 4, 4)))
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v1242 == v1200 {
		v1317 = v1200
		goto L240
	} else {
		goto L241
	}
L239:
	;
	goto L237
L240:
	;
	if v1317 != 0 {
		goto L261
	} else {
		goto L262
	}
L241:
	;
	v1245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 4)))
	if v1245 == int32(0) {
		v1317 = v1200
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v1254 = v1245
	v1259 = v1200
	goto L243
L243:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 848, 4)))
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 340, 4)))
	if v1240 == v1272-int32(8) {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	v1317 = v1305
	goto L240
L245:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 336, 4)))
	v1277 = int32(0)
	if v1240 == v1277 {
		v1301 = v1277
		goto L249
	} else {
		goto L250
	}
L246:
	;
	v1305 = v1259
	goto L247
L247:
	;
	if v1271 != 0 {
		v1254 = v1271
		v1259 = v1305
		goto L243
	} else {
		goto L260
	}
L248:
	;
	if v1301 != 0 {
		goto L257
	} else {
		goto L258
	}
L249:
	;
	goto L248
L250:
	;
	v1282 = v1276
	v1283 = v1239
	v1284 = v1240
	goto L251
L251:
	;
	v1288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 1))))
	v1289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 0, 1))))
	if v1288 == v1289 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v1301 = v1288 - v1289
	goto L249
L253:
	;
	v1291 = int32(1)
	v1296 = v1284 - v1291
	if v1296 != 0 {
		v1282 = v1282 + v1291
		v1283 = v1283 + v1291
		v1284 = v1296
		goto L251
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	goto L252
L256:
	;
	v1301 = v1277
	goto L249
L257:
	;
	v1304 = v1259
	goto L259
L258:
	;
	v1304 = v1254
	goto L259
L259:
	;
	v1305 = v1304
	goto L247
L260:
	;
	goto L244
L261:
	;
	F__ZN11Query_cache6unlockEv(m)
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L82
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v1379 = int32(0)
	base.MemoryFill(m, v26+int32(528), v1379, int32(1304))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 548, 4))) = v1239
	v1383 = F_strlen(m, v1239)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 552, 4))) = v1383
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 572, 4))) = v1385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 556, 4))) = v1385
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 4)))
	v1389 = F_strlen(m, v1388)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 576, 4))) = v1389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 560, 4))) = v1389
	v1392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1832, 8))) = v1392
	v1394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 12, 4)))
	if v1394 == v1379 {
		goto L278
	} else {
		goto L279
	}
L264:
	;
	v1331 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v1331)
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 4058, 4))) = v1334 & int32(-2049)
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 28, 4)))
	v1343 = v976 + v1338<<(uint(int32(4))%32) + int32(40)
	goto L266
L265:
	;
	v2981 = v26
	v2995 = int32(-1)
	goto L1
L266:
	;
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 4, 4)))
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 0, 4)))
	v1355 = int32(1)
	v1359 = v1354 & int32(2147483647)
	if v1359 != v1355 {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	if v1366 != 0 {
		goto L275
	} else {
		goto L276
	}
L268:
	;
	v1362 = v1354 - v1355
	goto L270
L269:
	;
	v1362 = int32(0)
	goto L270
L270:
	;
	if v1359 != int32(2147483647) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1366 = v1362
	goto L273
L272:
	;
	v1366 = int32(0)
	goto L273
L273:
	;
	v1368 = base.AtomicRmwCmpxchg32(m, v1343, int32(0), v1354, v1366)
	if v1368 != v1354 {
		goto L266
	} else {
		goto L274
	}
L274:
	;
	goto L267
L275:
	;
	goto L265
L276:
	;
	v1370 = int32(0)
	if base.B2i32(v1353 == v1370)&base.B2i32(v1370 <= v1354) != 0 {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	F___wasilibc_futex_wake_wasix(m, v1343, v1359)
	mBase = m.M
	goto L275
L278:
	;
	v1676 = int32(16)
	v1679 = v1182 - v1676
	if v1679 != 0 {
		v1175 = v1175 + v1676
		v1182 = v1679
		goto L238
	} else {
		goto L348
	}
L279:
	;
	v1397 = F_strlen(m, v1239)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1832, 8))) = v1392
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 4)))
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 4, 4)))
	v1401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 8, 1))))
	v1405 = v1400 - (v1397 + v1401) - int32(2)
	v1406 = m.G0
	v1408 = v1406 - int32(16)
	m.G0 = v1408
	v1410 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v1410)
	v1413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1416 = v26 + int32(1)
	v1420 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v1413, v1239, v1397, int32(18483584), v1416, int32(519), v1408+int32(12))
	mBase = m.M
	v1421 = m.ExcPending
	if v1421 != 0 {
		goto L82
	} else {
		goto L280
	}
L280:
	;
	v1422 = v1420 + v1416
	v1423 = int32(47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422)), 0, 1))) = uint8(v1423)
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v1429 = v1422 + int32(1)
	v1434 = F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m, v1426, v1399, v1405, int32(18483584), v1429, int32(520)-v1420, v1408+int32(12))
	mBase = m.M
	v1435 = m.ExcPending
	if v1435 != 0 {
		goto L82
	} else {
		goto L281
	}
L281:
	;
	v1436 = v1434 + v1429
	if base.Ui32(v1436+v1401) < base.Ui32(v26+int32(522)) {
		goto L282
	} else {
		goto L283
	}
L282:
	;
	if v1401 != 0 {
		goto L287
	} else {
		goto L288
	}
L283:
	;
	v1467 = v1436
	goto L284
L284:
	;
	m.G0 = v1408 + int32(16)
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 12, 4)))
	v1475 = m.T0[v1474].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v26, v1467-v26, v26+int32(1832))
	mBase = m.M
	v1476 = m.ExcPending
	if v1476 != 0 {
		goto L82
	} else {
		goto L294
	}
L285:
	;
	v1467 = v1463
	goto L284
L286:
	;
	goto L285
L287:
	;
	v1443 = v1436
	v1444 = v1399 + v1405
	v1445 = v1401
	goto L290
L288:
	;
	v1457 = v1436
	goto L289
L289:
	;
	v1461 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1457)), 0, 1))) = uint8(v1461)
	v1463 = v1457
	goto L286
L290:
	;
	v1447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1444)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 0, 1))) = uint8(v1447)
	if v1447 == int32(0) {
		v1463 = v1443
		goto L286
	} else {
		goto L292
	}
L291:
	;
	v1457 = v1452
	goto L289
L292:
	;
	v1451 = int32(1)
	v1452 = v1443 + v1451
	v1456 = v1445 - v1451
	if v1456 != 0 {
		v1443 = v1452
		v1444 = v1444 + v1451
		v1445 = v1456
		goto L290
	} else {
		goto L293
	}
L293:
	;
	goto L291
L294:
	;
	if v1475 != 0 {
		goto L278
	} else {
		goto L295
	}
L295:
	;
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 28, 4)))
	v1482 = v976 + v1477<<(uint(int32(4))%32) + int32(40)
	goto L297
L296:
	;
	v1515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1832, 8)))
	v1516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 16, 8)))
	if v1515 != v1516 {
		goto L309
	} else {
		goto L310
	}
L297:
	;
	v1492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 4, 4)))
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 4)))
	v1494 = int32(1)
	v1498 = v1493 & int32(2147483647)
	if v1498 != v1494 {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	if v1505 != 0 {
		goto L306
	} else {
		goto L307
	}
L299:
	;
	v1501 = v1493 - v1494
	goto L301
L300:
	;
	v1501 = int32(0)
	goto L301
L301:
	;
	if v1498 != int32(2147483647) {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	v1505 = v1501
	goto L304
L303:
	;
	v1505 = int32(0)
	goto L304
L304:
	;
	v1507 = base.AtomicRmwCmpxchg32(m, v1482, int32(0), v1493, v1505)
	if v1507 != v1493 {
		goto L297
	} else {
		goto L305
	}
L305:
	;
	goto L298
L306:
	;
	goto L296
L307:
	;
	v1509 = int32(0)
	if base.B2i32(v1492 == v1509)&base.B2i32(v1509 <= v1493) != 0 {
		goto L306
	} else {
		goto L308
	}
L308:
	;
	F___wasilibc_futex_wake_wasix(m, v1482, v1498)
	mBase = m.M
	goto L306
L309:
	;
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 4, 4)))
	v1520 = F_my_hash_search(m, int32(27405452), v1239, v1519)
	mBase = m.M
	v1521 = m.ExcPending
	if v1521 != 0 {
		goto L82
	} else {
		goto L313
	}
L310:
	;
	goto L311
L311:
	;
	v1666 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v1666)
	v1668 = F__Z19trans_rollback_stmtP3THD(m, l0)
	mBase = m.M
	v1669 = m.ExcPending
	if v1669 != 0 {
		goto L82
	} else {
		goto L347
	}
L312:
	;
	v1664 = F__Z19trans_rollback_stmtP3THD(m, l0)
	mBase = m.M
	v1665 = m.ExcPending
	if v1665 != 0 {
		goto L82
	} else {
		goto L346
	}
L313:
	;
	if v1520 == int32(0) {
		goto L312
	} else {
		goto L314
	}
L314:
	;
	v1524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 36, 4)))
	v1526 = v1520 + int32(32)
	if v1524 == v1526 {
		goto L312
	} else {
		goto L315
	}
L315:
	;
	v1529 = v1524
	goto L316
L316:
	;
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1529)), 0, 4)))
	v1552 = int32(4)
	v1554 = v1529 - v1551<<(uint(v1552)%32)
	v1556 = v1554 - int32(32)
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1554-v1552)), 0, 4)))
	v1564 = v1556 + v1559<<(uint(v1552)%32) + int32(40)
	v1567 = F___pthread_rwlock_trywrlock(m, v1564)
	mBase = m.M
	if v1567 != int32(10) {
		goto L319
	} else {
		goto L320
	}
L317:
	;
	goto L312
L318:
	;
	v1634 = F_my_hash_delete(m, int32(27405388), v1556)
	mBase = m.M
	v1635 = m.ExcPending
	if v1635 != 0 {
		goto L82
	} else {
		goto L343
	}
L319:
	;
	goto L318
L320:
	;
	v1572 = int32(-100)
	goto L321
L321:
	;
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 0, 4)))
	if v1574 == int32(0) {
		goto L323
	} else {
		goto L324
	}
L322:
	;
	v1587 = F___pthread_rwlock_trywrlock(m, v1564)
	mBase = m.M
	if v1587 != int32(10) {
		goto L319
	} else {
		goto L329
	}
L323:
	;
	goto L322
L324:
	;
	v1577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 4, 4)))
	if v1577 != 0 {
		goto L323
	} else {
		goto L325
	}
L325:
	;
	v1578 = base.AtomicFence(m)
	v1579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 0, 4)))
	if v1579 == int32(0) {
		goto L323
	} else {
		goto L326
	}
L326:
	;
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 4, 4)))
	if v1582 != 0 {
		goto L323
	} else {
		goto L327
	}
L327:
	;
	v1583 = base.AtomicFence(m)
	v1585 = v1572 + int32(2)
	if v1585 != 0 {
		v1572 = v1585
		goto L321
	} else {
		goto L328
	}
L328:
	;
	goto L323
L329:
	;
	goto L330
L330:
	;
	v1593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 0, 4)))
	if v1593 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L331:
	;
	goto L319
L332:
	;
	v1627 = F___pthread_rwlock_trywrlock(m, v1564)
	mBase = m.M
	if v1627 == int32(10) {
		goto L330
	} else {
		goto L342
	}
L333:
	;
	goto L334
L334:
	;
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 4, 4)))
	v1603 = base.AtomicRmwCmpxchg32(m, v1564, int32(4), v1599, v1599+int32(1))
	if v1599 != v1603 {
		goto L334
	} else {
		goto L336
	}
L335:
	;
	v1606 = v1593 | int32(-2147483648)
	v1608 = base.AtomicRmwCmpxchg32(m, v1564, int32(0), v1593, v1606)
	v1609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 8, 4)))
	v1610 = F___timedwait(m, v1564, v1606)
	mBase = m.M
	goto L337
L336:
	;
	goto L335
L337:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 4, 4)))
	v1618 = base.AtomicRmwCmpxchg32(m, v1564, int32(4), v1614, v1614-int32(1))
	if v1614 != v1618 {
		goto L337
	} else {
		goto L339
	}
L338:
	;
	if v1610 == int32(0) {
		goto L332
	} else {
		goto L340
	}
L339:
	;
	goto L338
L340:
	;
	if v1610 != int32(27) {
		goto L319
	} else {
		goto L341
	}
L341:
	;
	goto L332
L342:
	;
	goto L331
L343:
	;
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, int32(27405228), v1556)
	mBase = m.M
	v1638 = m.ExcPending
	if v1638 != 0 {
		goto L82
	} else {
		goto L344
	}
L344:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 36, 4)))
	if v1639 != v1526 {
		v1529 = v1639
		goto L316
	} else {
		goto L345
	}
L345:
	;
	goto L317
L346:
	;
	goto L85
L347:
	;
	goto L85
L348:
	;
	goto L239
L349:
	;
	if v1717 == int32(0) {
		goto L355
	} else {
		goto L356
	}
L350:
	;
	v1706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 20, 4))) = v1706
	v1708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1706)), 16, 4))) = v1708
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405372, 0, 4)))
	if v976 != v1711 {
		v1717 = v1711
		goto L349
	} else {
		goto L353
	}
L351:
	;
	v1714 = int32(0)
	goto L352
L352:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405372, 0, 4))) = v1714
	v1717 = v1714
	goto L349
L353:
	;
	v1714 = v1708
	goto L352
L354:
	;
	v1735 = int32(27405244)
	v1737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405244, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405244, 0, 4))) = v1737 + int32(1)
	v1742 = v1067 + int32(96)
	v1743 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 0, 8))) = v1743 + int64(1)
	F__ZN11Query_cache6unlockEv(m)
	mBase = m.M
	v1748 = m.ExcPending
	if v1748 != 0 {
		goto L82
	} else {
		goto L358
	}
L355:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 16, 4))) = v976
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 20, 4))) = v976
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405372, 0, 4))) = v976
	goto L354
L356:
	;
	goto L357
L357:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 16, 4))) = v1717
	v1726 = int32(27405372)
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405372, 0, 4)))
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 20, 4))) = v1728
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728)), 16, 4))) = v976
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405372, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 20, 4))) = v976
	goto L354
L358:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 536, 4))) = v1070
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 28, 4)))
	v1754 = v1750<<(uint(int32(4))%32) + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 540, 4))) = v1754
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 528, 4))) = v1754 + v1070
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1070)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 532, 4))) = v1070 + v1758
	v1762 = v26 + int32(528)
	v1764 = m.G0
	v1766 = v1764 - int32(16)
	m.G0 = v1766
	v1768 = m.G0
	v1770 = v1768 - int32(32)
	m.G0 = v1770
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 4, 4))) = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 12, 8))) = int64(560)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 0, 4))) = v1770 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 8, 4))) = v1770 + int32(24)
	v1783 = F_my_multi_malloc(m, int32(48), v1770)
	mBase = m.M
	v1784 = m.ExcPending
	if v1784 != 0 {
		goto L82
	} else {
		goto L359
	}
L359:
	;
	if v1783 != 0 {
		goto L360
	} else {
		goto L361
	}
L360:
	;
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 24, 4)))
	v1786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1785)), 0, 4))) = v1786
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = v1786
	v1789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1789)), 0, 4))) = v1786
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4))) = v1791 + int32(12)
	v1795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1795)), 4, 4))) = v1791
	v1798 = v1795
	goto L362
L361:
	;
	v1798 = int32(0)
	goto L362
L362:
	;
	m.G0 = v1770 + int32(32)
	if v1798 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L364
	}
L363:
	;
	m.G0 = v1766 + int32(16)
	v2852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067+int32(32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10056, 8))) = v2852
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8))) = v2852
	v2855 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10088, 8))) = v2855 + v2852
	v2858 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3880, 8))) = v2858
	v2860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10220, 4))) = v2860&int32(-385) | int32(128)
	v2866 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10080, 8)))
	if v2866 == v2858 {
		goto L551
	} else {
		goto L552
	}
L364:
	;
	v1804 = int32(0)
	v1806 = v1798 + int32(8)
	F_init_alloc_root(m, v1804, v1806, int32(8192), v1804, v1804)
	mBase = m.M
	v1811 = m.ExcPending
	if v1811 != 0 {
		goto L82
	} else {
		goto L365
	}
L365:
	;
	v1812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v1813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v1814 = v1812 - v1813
	if base.Ui32(int32(4)) <= base.Ui32(v1814) {
		goto L367
	} else {
		goto L368
	}
L366:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 56, 4))) = v1856
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v1862 = v1860 - v1861
	if base.Ui32(int32(8)) <= base.Ui32(v1862) {
		goto L380
	} else {
		goto L381
	}
L367:
	;
	v1817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1813)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1813 + int32(4)
	v1856 = v1817
	goto L366
L368:
	;
	goto L369
L369:
	;
	if v1813 == v1812 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v1823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1822)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v1823
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v1826 = v1823 + v1825
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1826
	v1828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v1823 + v1828
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1826)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1826 + int32(4)
	v1856 = v1831
	goto L366
L371:
	;
	goto L372
L372:
	;
	if v1814 != 0 {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	base.MemoryCopy(m, v1766+int32(8), v1813, v1814)
	goto L375
L374:
	;
	goto L375
L375:
	;
	v1838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1838)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v1839
	v1841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v1842 = v1839 + v1841
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1842
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1839)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v1839 + v1844
	v1848 = int32(4) - v1814
	if v1848 != 0 {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	base.MemoryCopy(m, v1766+int32(8)+v1814, v1842, v1848)
	goto L378
L377:
	;
	goto L378
L378:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1848 + v1842
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 8, 4)))
	v1856 = v1855
	goto L366
L379:
	;
	v1908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 56, 4)))
	v1911 = F_alloc_root(m, v1806, v1908*int32(84))
	mBase = m.M
	v1912 = m.ExcPending
	if v1912 != 0 {
		goto L82
	} else {
		goto L392
	}
L380:
	;
	v1865 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1861 + int32(8)
	v1907 = v1865
	goto L379
L381:
	;
	goto L382
L382:
	;
	if v1861 == v1860 {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v1871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1870)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v1871
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v1874 = v1871 + v1873
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1874
	v1876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1871)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v1871 + v1876
	v1879 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1874)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1874 + int32(8)
	v1907 = v1879
	goto L379
L384:
	;
	goto L385
L385:
	;
	if v1862 != 0 {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	base.MemoryCopy(m, v1766+int32(8), v1861, v1862)
	goto L388
L387:
	;
	goto L388
L388:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v1887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1886)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v1887
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v1890 = v1887 + v1889
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1890
	v1892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v1887 + v1892
	v1896 = int32(8) - v1862
	if v1896 != 0 {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	base.MemoryCopy(m, v1766+int32(8)+v1862, v1890, v1896)
	goto L391
L390:
	;
	goto L391
L391:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1896 + v1890
	v1903 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 8, 8)))
	v1907 = v1903
	goto L379
L392:
	;
	if v1911 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L393
	}
L393:
	;
	v1915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1915)), 544, 4))) = v1911
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 56, 4)))
	if v1917 != 0 {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v1925 = v1911
	goto L397
L395:
	;
	goto L396
L396:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 48, 8))) = v1907
	if v1907 != int64(0) {
		goto L490
	} else {
		goto L491
	}
L397:
	;
	v1944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v1946 = v1944 - v1945
	if base.Ui32(int32(4)) <= base.Ui32(v1946) {
		goto L400
	} else {
		goto L401
	}
L398:
	;
	goto L396
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(28))), 0, 4))) = v1988
	v1994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v1995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v1996 = v1994 - v1995
	if base.Ui32(int32(4)) <= base.Ui32(v1996) {
		goto L413
	} else {
		goto L414
	}
L400:
	;
	v1949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1945)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1945 + int32(4)
	v1988 = v1949
	goto L399
L401:
	;
	goto L402
L402:
	;
	if v1945 == v1944 {
		goto L403
	} else {
		goto L404
	}
L403:
	;
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1954)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v1955
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v1958 = v1955 + v1957
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1958
	v1960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1955)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v1955 + v1960
	v1963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1958)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1958 + int32(4)
	v1988 = v1963
	goto L399
L404:
	;
	goto L405
L405:
	;
	if v1946 != 0 {
		goto L406
	} else {
		goto L407
	}
L406:
	;
	base.MemoryCopy(m, v1766+int32(8), v1945, v1946)
	goto L408
L407:
	;
	goto L408
L408:
	;
	v1970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v1971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1970)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v1971
	v1973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v1974 = v1971 + v1973
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1974
	v1976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1971)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v1971 + v1976
	v1980 = int32(4) - v1946
	if v1980 != 0 {
		goto L409
	} else {
		goto L410
	}
L409:
	;
	base.MemoryCopy(m, v1766+int32(8)+v1946, v1974, v1980)
	goto L411
L410:
	;
	goto L411
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1980 + v1974
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 8, 4)))
	v1988 = v1987
	goto L399
L412:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(32))), 0, 4))) = v2038
	v2044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v2045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	if v2044 == v2045 {
		goto L425
	} else {
		goto L426
	}
L413:
	;
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1995)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v1995 + int32(4)
	v2038 = v1999
	goto L412
L414:
	;
	goto L415
L415:
	;
	if v1995 == v1994 {
		goto L416
	} else {
		goto L417
	}
L416:
	;
	v2004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2004)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2005
	v2007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2008 = v2005 + v2007
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2008
	v2010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2005)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2005 + v2010
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2008)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2008 + int32(4)
	v2038 = v2013
	goto L412
L417:
	;
	goto L418
L418:
	;
	if v1996 != 0 {
		goto L419
	} else {
		goto L420
	}
L419:
	;
	base.MemoryCopy(m, v1766+int32(8), v1995, v1996)
	goto L421
L420:
	;
	goto L421
L421:
	;
	v2020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2020)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2021
	v2023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2024 = v2021 + v2023
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2024
	v2026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2021)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2021 + v2026
	v2030 = int32(4) - v1996
	if v2030 != 0 {
		goto L422
	} else {
		goto L423
	}
L422:
	;
	base.MemoryCopy(m, v1766+int32(8)+v1996, v2024, v2030)
	goto L424
L423:
	;
	goto L424
L424:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2030 + v2024
	v2037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 8, 4)))
	v2038 = v2037
	goto L412
L425:
	;
	v2047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2047)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2048
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2051 = v2048 + v2050
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2051
	v2053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2048 + v2053
	v2057 = v2051
	goto L427
L426:
	;
	v2057 = v2044
	goto L427
L427:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2057 + int32(1)
	v2063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(76))), 0, 4))) = v2063
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v2066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	if int32(2) <= v2065-v2066 {
		goto L429
	} else {
		goto L430
	}
L428:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925-int32(-64))), 0, 4))) = v2105 & int32(65535)
	v2114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v2115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	if int32(2) <= v2114-v2115 {
		goto L436
	} else {
		goto L437
	}
L429:
	;
	v2070 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2066)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2066 + int32(2)
	v2105 = v2070
	goto L428
L430:
	;
	goto L431
L431:
	;
	if v2065 == v2066 {
		goto L432
	} else {
		goto L433
	}
L432:
	;
	v2075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2075)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2076
	v2078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2079 = v2076 + v2078
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2079
	v2081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2076)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2076 + v2081
	v2084 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2079)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2079 + int32(2)
	v2105 = v2084
	goto L428
L433:
	;
	goto L434
L434:
	;
	v2088 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2066)), 0, 1))))
	v2089 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2089)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2090
	v2092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2093 = v2090 + v2092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2093
	v2095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2090)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2093 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2090 + v2095
	v2101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2093)), 0, 1))))
	v2105 = v2088 | v2101<<(uint(int32(8))%32)
	goto L428
L435:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(72))), 0, 4))) = v2154 & int32(65535)
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v2164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	if v2163 == v2164 {
		goto L442
	} else {
		goto L443
	}
L436:
	;
	v2119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2115 + int32(2)
	v2154 = v2119
	goto L435
L437:
	;
	goto L438
L438:
	;
	if v2114 == v2115 {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2124)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2125
	v2127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2128 = v2125 + v2127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2128
	v2130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2125 + v2130
	v2133 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2128)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2128 + int32(2)
	v2154 = v2133
	goto L435
L440:
	;
	goto L441
L441:
	;
	v2137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 0, 1))))
	v2138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2138)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2139
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2142 = v2139 + v2141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2142
	v2144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2139)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2142 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2139 + v2144
	v2150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2142)), 0, 1))))
	v2154 = v2137 | v2150<<(uint(int32(8))%32)
	goto L435
L442:
	;
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2167
	v2169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2170 = v2167 + v2169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2170
	v2172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2167)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2167 + v2172
	v2176 = v2170
	goto L444
L443:
	;
	v2176 = v2163
	goto L444
L444:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2176 + int32(1)
	v2182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2176)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(68))), 0, 4))) = v2182
	v2186 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1925+int32(36))
	mBase = m.M
	v2187 = m.ExcPending
	if v2187 != 0 {
		goto L82
	} else {
		goto L445
	}
L445:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925)), 0, 4))) = v2186
	if v2186 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L446
	}
L446:
	;
	v2195 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1925+int32(44))
	mBase = m.M
	v2196 = m.ExcPending
	if v2196 != 0 {
		goto L82
	} else {
		goto L447
	}
L447:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(8))), 0, 4))) = v2195
	if v2195 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L448
	}
L448:
	;
	v2204 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1925+int32(40))
	mBase = m.M
	v2205 = m.ExcPending
	if v2205 != 0 {
		goto L82
	} else {
		goto L449
	}
L449:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(4))), 0, 4))) = v2204
	if v2204 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L450
	}
L450:
	;
	v2213 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1925+int32(48))
	mBase = m.M
	v2214 = m.ExcPending
	if v2214 != 0 {
		goto L82
	} else {
		goto L451
	}
L451:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(12))), 0, 4))) = v2213
	if v2213 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L452
	}
L452:
	;
	v2222 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1925+int32(52))
	mBase = m.M
	v2223 = m.ExcPending
	if v2223 != 0 {
		goto L82
	} else {
		goto L453
	}
L453:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(16))), 0, 4))) = v2222
	if v2222 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L454
	}
L454:
	;
	v2231 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1925+int32(56))
	mBase = m.M
	v2232 = m.ExcPending
	if v2232 != 0 {
		goto L82
	} else {
		goto L455
	}
L455:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(20))), 0, 4))) = v2231
	if v2231 == int32(0) {
		v2833 = v26
		goto L363
	} else {
		goto L456
	}
L456:
	;
	v2237 = v1925 + int32(24)
	v2239 = v1925 + int32(60)
	v2240 = m.G0
	v2242 = v2240 - int32(16)
	m.G0 = v2242
	v2244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v2245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v2246 = v2244 - v2245
	if base.Ui32(int32(4)) <= base.Ui32(v2246) {
		goto L458
	} else {
		goto L459
	}
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 4))) = v2289
	if v2289 == int32(0) {
		goto L471
	} else {
		goto L472
	}
L458:
	;
	v2249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2245)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2245 + int32(4)
	v2289 = v2249
	goto L457
L459:
	;
	goto L460
L460:
	;
	if v2245 == v2244 {
		goto L461
	} else {
		goto L462
	}
L461:
	;
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2254)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2255
	v2257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2258 = v2255 + v2257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2258
	v2260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2255)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2255 + v2260
	v2263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2258)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2258 + int32(4)
	v2289 = v2263
	goto L457
L462:
	;
	goto L463
L463:
	;
	if v2246 != 0 {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	base.MemoryCopy(m, v2242+int32(12), v2245, v2246)
	goto L466
L465:
	;
	goto L466
L466:
	;
	v2270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2270)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2271
	v2273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2274 = v2271 + v2273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2274
	v2276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2271 + v2276
	v2280 = int32(4) - v2246
	if v2280 != 0 {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	base.MemoryCopy(m, v2242+int32(12)+v2246, v2274, v2280)
	goto L469
L468:
	;
	goto L469
L469:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2280 + v2274
	v2287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2242)), 12, 4)))
	v2289 = v2287
	goto L457
L470:
	;
	m.G0 = v2242 + int32(16)
	if v2402 != 0 {
		v2833 = v26
		goto L363
	} else {
		goto L488
	}
L471:
	;
	v2294 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2237)), 0, 4))) = v2294
	v2402 = v2294
	goto L470
L472:
	;
	goto L473
L473:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 4))) = v2289 - int32(1)
	v2300 = F_alloc_root(m, v1806, v2289)
	mBase = m.M
	v2301 = m.ExcPending
	if v2301 != 0 {
		goto L82
	} else {
		goto L474
	}
L474:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2237)), 0, 4))) = v2300
	if v2300 == int32(0) {
		v2402 = int32(1)
		goto L470
	} else {
		goto L475
	}
L475:
	;
	v2306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v2307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v2308 = v2306 - v2307
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239)), 0, 4)))
	if base.Ui32(v2308) < base.Ui32(v2309) {
		goto L476
	} else {
		goto L477
	}
L476:
	;
	v2313 = v2300
	v2317 = v2309
	v2318 = v2308
	v2328 = v2307
	goto L479
L477:
	;
	v2350 = v2300
	v2354 = v2309
	v2365 = v2307
	goto L478
L478:
	;
	if v2354 != 0 {
		goto L485
	} else {
		goto L486
	}
L479:
	;
	if v2318 != 0 {
		goto L481
	} else {
		goto L482
	}
L480:
	;
	v2350 = v2345
	v2354 = v2344
	v2365 = v2339
	goto L478
L481:
	;
	base.MemoryCopy(m, v2313, v2328, v2318)
	goto L483
L482:
	;
	goto L483
L483:
	;
	v2335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2335)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2336
	v2338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2339 = v2336 + v2338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2339
	v2341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2336)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2336 + v2341
	v2344 = v2317 - v2318
	v2345 = v2313 + v2318
	v2346 = v2341 - v2338
	if base.Ui32(v2346) < base.Ui32(v2344) {
		v2313 = v2345
		v2317 = v2344
		v2318 = v2346
		v2328 = v2339
		goto L479
	} else {
		goto L484
	}
L484:
	;
	goto L480
L485:
	;
	base.MemoryCopy(m, v2350, v2365, v2354)
	goto L487
L486:
	;
	goto L487
L487:
	;
	v2372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2372 + v2354
	v2376 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2350+v2354)), 0, 1))) = uint8(v2376)
	v2402 = v2376
	goto L470
L488:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1925+int32(80))), 0, 4))) = int32(0)
	v2411 = v1925 + int32(84)
	if base.Ui32(v2411) < base.Ui32(v1911+v1917*int32(84)) {
		v1925 = v2411
		goto L397
	} else {
		goto L489
	}
L489:
	;
	goto L398
L490:
	;
	v2439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v2439 != l0+int32(1624) {
		goto L495
	} else {
		goto L496
	}
L491:
	;
	goto L492
L492:
	;
	v2815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	v2816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	v2817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v2818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2817)), 688, 4)))
	v2819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2818)), 60, 4)))
	v2820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2815)), 0, 4)))
	v2821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2820)), 124, 4)))
	v2822 = m.T0[v2821].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2815, l0, v2816, v2819)
	mBase = m.M
	v2823 = m.ExcPending
	if v2823 != 0 {
		goto L82
	} else {
		goto L549
	}
L493:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2766)), 0, 4))) = int32(0)
	v2790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2790)), 0, 4))) = v2766
	goto L492
L494:
	;
	v2495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 56, 4)))
	v2505 = F_alloc_root(m, v1806, base.I32_wrap_i64((base.I64_extend_i32_u(v2495<<(uint(int32(2))%32)+int32(4))+int64(12))*v1907))
	mBase = m.M
	v2506 = m.ExcPending
	if v2506 != 0 {
		goto L82
	} else {
		goto L505
	}
L495:
	;
	v2443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7404, 4)))
	if v2443 != int32(23) {
		goto L494
	} else {
		goto L498
	}
L496:
	;
	goto L497
L497:
	;
	v2446 = base.I32_wrap_i64(v1907)
	v2448 = v2446 * int32(12)
	v2449 = F_alloc_root(m, v1806, v2448)
	mBase = m.M
	v2450 = m.ExcPending
	if v2450 != 0 {
		goto L82
	} else {
		goto L499
	}
L498:
	;
	goto L497
L499:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 0, 4))) = v2449
	if v2446 == int32(0) {
		v2766 = v2449
		goto L493
	} else {
		goto L500
	}
L500:
	;
	__phi2456 = v2449
	__phi2459 = v2449
	v2456 = __phi2456
	v2459 = __phi2459
	goto L501
L501:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2456)), 0, 4))) = v2459
	v2483 = F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m, v1762, v1806, v1766+int32(8))
	mBase = m.M
	v2484 = m.ExcPending
	if v2484 != 0 {
		goto L82
	} else {
		goto L503
	}
L502:
	;
	v2766 = v2491 - int32(12)
	goto L493
L503:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2459+int32(4))), 0, 4))) = v2483
	v2488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2459+int32(8))), 0, 4))) = v2488
	v2491 = v2459 + int32(12)
	if base.Ui32(v2491) < base.Ui32(v2449+v2448) {
		__phi2456 = v2459
		__phi2459 = v2491
		v2456 = __phi2456
		v2459 = __phi2459
		goto L501
	} else {
		goto L504
	}
L504:
	;
	goto L502
L505:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 0, 4))) = v2505
	v2508 = base.I32_wrap_i64(v1907)
	if v2508 == int32(0) {
		goto L506
	} else {
		goto L507
	}
L506:
	;
	v2766 = v2505
	goto L493
L507:
	;
	goto L508
L508:
	;
	v2513 = v2505 + v2508*int32(12)
	__phi2516 = v2505
	__phi2518 = v2513
	__phi2520 = v2505
	v2516 = __phi2516
	v2518 = __phi2518
	v2520 = __phi2520
	goto L509
L509:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2516)), 0, 4))) = v2520
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2520)), 4, 4))) = v2518
	v2539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1798)), 56, 4)))
	if v2539 != 0 {
		goto L511
	} else {
		goto L512
	}
L510:
	;
	v2766 = v2520
	goto L493
L511:
	;
	v2547 = v2518
	goto L514
L512:
	;
	v2739 = v2518
	goto L513
L513:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2739)), 0, 4))) = int32(0)
	v2763 = v2520 + int32(12)
	if base.Ui32(v2763) < base.Ui32(v2513) {
		__phi2516 = v2520
		__phi2518 = v2739 + int32(4)
		__phi2520 = v2763
		v2516 = __phi2516
		v2518 = __phi2518
		v2520 = __phi2520
		goto L509
	} else {
		goto L548
	}
L514:
	;
	v2566 = m.G0
	v2568 = v2566 - int32(16)
	m.G0 = v2568
	v2570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v2572 = v2570 - v2571
	if base.Ui32(int32(4)) <= base.Ui32(v2572) {
		goto L517
	} else {
		goto L518
	}
L515:
	;
	v2739 = v2733
	goto L513
L516:
	;
	if v2615 == int32(0) {
		goto L530
	} else {
		goto L531
	}
L517:
	;
	v2575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2571)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2571 + int32(4)
	v2615 = v2575
	goto L516
L518:
	;
	goto L519
L519:
	;
	if v2571 == v2570 {
		goto L520
	} else {
		goto L521
	}
L520:
	;
	v2580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2580)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2581
	v2583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2584 = v2581 + v2583
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2584
	v2586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2581)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2581 + v2586
	v2589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2584)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2584 + int32(4)
	v2615 = v2589
	goto L516
L521:
	;
	goto L522
L522:
	;
	if v2572 != 0 {
		goto L523
	} else {
		goto L524
	}
L523:
	;
	base.MemoryCopy(m, v2568+int32(12), v2571, v2572)
	goto L525
L524:
	;
	goto L525
L525:
	;
	v2596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2596)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2597
	v2599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2600 = v2597 + v2599
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2600
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2597)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2597 + v2602
	v2606 = int32(4) - v2572
	if v2606 != 0 {
		goto L526
	} else {
		goto L527
	}
L526:
	;
	base.MemoryCopy(m, v2568+int32(12)+v2572, v2600, v2606)
	goto L528
L527:
	;
	goto L528
L528:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2606 + v2600
	v2613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2568)), 12, 4)))
	v2615 = v2613
	goto L516
L529:
	;
	m.G0 = v2568 + int32(16)
	v2733 = v2547 + int32(4)
	if base.Ui32(v2733) < base.Ui32(v2518+v2539<<(uint(int32(2))%32)) {
		v2547 = v2733
		goto L514
	} else {
		goto L547
	}
L530:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2547)), 0, 4))) = int32(0)
	goto L529
L531:
	;
	goto L532
L532:
	;
	v2623 = F_alloc_root(m, v1806, v2615+int32(4))
	mBase = m.M
	v2624 = m.ExcPending
	if v2624 != 0 {
		goto L82
	} else {
		goto L533
	}
L533:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2547)), 0, 4))) = v2623
	if v2623 == int32(0) {
		goto L529
	} else {
		goto L534
	}
L534:
	;
	v2629 = v2615 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2623)), 0, 4))) = v2629
	v2631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2547)), 0, 4)))
	v2633 = v2631 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2547)), 0, 4))) = v2633
	v2635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4)))
	v2636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	v2637 = v2635 - v2636
	if base.Ui32(v2637) < base.Ui32(v2629) {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v2645 = v2633
	v2647 = v2629
	v2650 = v2637
	v2656 = v2636
	goto L538
L536:
	;
	v2682 = v2633
	v2684 = v2629
	v2693 = v2636
	goto L537
L537:
	;
	if v2684 != 0 {
		goto L544
	} else {
		goto L545
	}
L538:
	;
	if v2650 != 0 {
		goto L540
	} else {
		goto L541
	}
L539:
	;
	v2682 = v2673
	v2684 = v2672
	v2693 = v2667
	goto L537
L540:
	;
	base.MemoryCopy(m, v2645, v2656, v2650)
	goto L542
L541:
	;
	goto L542
L542:
	;
	v2663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4)))
	v2664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2663)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 8, 4))) = v2664
	v2666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 12, 4)))
	v2667 = v2664 + v2666
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2667
	v2669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2664)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 4, 4))) = v2664 + v2669
	v2672 = v2647 - v2650
	v2673 = v2645 + v2650
	v2674 = v2669 - v2666
	if base.Ui32(v2674) < base.Ui32(v2672) {
		v2645 = v2673
		v2647 = v2672
		v2650 = v2674
		v2656 = v2667
		goto L538
	} else {
		goto L543
	}
L543:
	;
	goto L539
L544:
	;
	base.MemoryCopy(m, v2682, v2693, v2684)
	goto L546
L545:
	;
	goto L546
L546:
	;
	v2700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 4))) = v2700 + v2684
	v2704 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2682+v2684)), 0, 1))) = uint8(v2704)
	goto L529
L547:
	;
	goto L515
L548:
	;
	goto L510
L549:
	;
	v2833 = v26
	goto L363
L550:
	;
	v2876 = F__Z17trans_commit_stmtP3THD(m, l0)
	mBase = m.M
	v2877 = m.ExcPending
	if v2877 != 0 {
		goto L82
	} else {
		goto L554
	}
L551:
	;
	v2869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3760, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3760, 4))) = v2869 + int32(1)
	goto L550
L552:
	;
	goto L553
L553:
	;
	v2873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3808, 8))) = v2873 + v2866
	goto L550
L554:
	;
	v2878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2878)), 556, 4))) = int32(6)
	goto L555
L555:
	;
	v2881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 28, 4)))
	v2886 = v976 + v2881<<(uint(int32(4))%32) + int32(40)
	goto L557
L556:
	;
	v2981 = v2833
	v2995 = int32(1)
	goto L1
L557:
	;
	v2896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2886)), 4, 4)))
	v2897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2886)), 0, 4)))
	v2898 = int32(1)
	v2902 = v2897 & int32(2147483647)
	if v2902 != v2898 {
		goto L559
	} else {
		goto L560
	}
L558:
	;
	if v2909 != 0 {
		goto L566
	} else {
		goto L567
	}
L559:
	;
	v2905 = v2897 - v2898
	goto L561
L560:
	;
	v2905 = int32(0)
	goto L561
L561:
	;
	if v2902 != int32(2147483647) {
		goto L562
	} else {
		goto L563
	}
L562:
	;
	v2909 = v2905
	goto L564
L563:
	;
	v2909 = int32(0)
	goto L564
L564:
	;
	v2911 = base.AtomicRmwCmpxchg32(m, v2886, int32(0), v2897, v2909)
	if v2911 != v2897 {
		goto L557
	} else {
		goto L565
	}
L565:
	;
	goto L558
L566:
	;
	goto L556
L567:
	;
	v2913 = int32(0)
	if base.B2i32(v2896 == v2913)&base.B2i32(v2913 <= v2897) != 0 {
		goto L566
	} else {
		goto L568
	}
L568:
	;
	F___wasilibc_futex_wake_wasix(m, v2886, v2902)
	mBase = m.M
	goto L566
L569:
	;
	v2981 = v26
	v2995 = int32(0)
	goto L1
}
