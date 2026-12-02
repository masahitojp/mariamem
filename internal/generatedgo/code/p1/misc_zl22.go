package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL22binlog_checksum_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v11 != 0 {
		if v9 != 0 {
			F__Z21sql_print_informationPKcz(m, int32(8691453), int32(0))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4))) = int32(0)
				m.G0 = v7 + int32(16)
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4))) = int32(0)
			m.G0 = v7 + int32(16)
			return
		}
	} else {
		v20 = F___pthread_mutex_unlock(m, int32(27404240))
		mBase = m.M
		v22 = F___pthread_mutex_lock(m, int32(27464524))
		mBase = m.M
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
		if v24 != int32(1) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
			if v9 != v28 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4))) = v9
			} else {
			}
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
			v38 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, int32(1), v7+int32(15), int32(0))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				if v38 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4))) = int32(255)
					v76 = F___pthread_mutex_unlock(m, int32(27464524))
					mBase = m.M
					v82 = F___pthread_mutex_lock(m, int32(27404240))
					mBase = m.M
					m.G0 = v7 + int32(16)
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4))) = int32(255)
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))))
					v45 = F___pthread_mutex_unlock(m, int32(27464524))
					mBase = m.M
					if v43 != int32(1) {
						v82 = F___pthread_mutex_lock(m, int32(27404240))
						mBase = m.M
						m.G0 = v7 + int32(16)
						return
					} else {
						v49 = F___pthread_mutex_lock(m, int32(27465680))
						mBase = m.M
						v54 = int32(27467360)
						for {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
							if v58 != v33 {
								v54 = v55 + int32(8)
								continue
							} else {
								break
							}
							break
						}
						v61 = F___pthread_mutex_unlock(m, int32(27465680))
						mBase = m.M
						F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v55, int32(9371))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return
						} else {
							F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v33, int32(1))
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return
							} else {
								v82 = F___pthread_mutex_lock(m, int32(27404240))
								mBase = m.M
								m.G0 = v7 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467516, 0, 4))) = int32(255)
			v76 = F___pthread_mutex_unlock(m, int32(27464524))
			mBase = m.M
			v82 = F___pthread_mutex_lock(m, int32(27404240))
			mBase = m.M
			m.G0 = v7 + int32(16)
			return
		}
	}
}
func F__ZL22buf_flush_page_cleanerv(m *base.Module) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v40 int64
	_ = v40
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v51 int64
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v130 float64
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v163 int64
	_ = v163
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v174 int64
	_ = v174
	var v178 int64
	_ = v178
	var v180 int64
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v192 int64
	_ = v192
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int64
	_ = v208
	var v213 int64
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v224 int64
	_ = v224
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v296 int64
	_ = v296
	var v297 int64
	_ = v297
	var v299 int64
	_ = v299
	var v303 int64
	_ = v303
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 float64
	_ = v317
	var v319 float64
	_ = v319
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 float64
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int64
	_ = v368
	var v372 int64
	_ = v372
	var v377 float64
	_ = v377
	var v379 int64
	_ = v379
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int64
	_ = v413
	var v416 int64
	_ = v416
	var v419 int64
	_ = v419
	var v422 int64
	_ = v422
	var v424 float64
	_ = v424
	var v426 int64
	_ = v426
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v464 int64
	_ = v464
	var v467 int32
	_ = v467
	var v468 int64
	_ = v468
	var v470 int64
	_ = v470
	var v476 float64
	_ = v476
	var v478 int64
	_ = v478
	var v487 int32
	_ = v487
	var v492 float64
	_ = v492
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v517 int64
	_ = v517
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v537 int64
	_ = v537
	var v540 int64
	_ = v540
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v565 int64
	_ = v565
	var v568 int64
	_ = v568
	var v573 int64
	_ = v573
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v587 int64
	_ = v587
	var v590 int64
	_ = v590
	var v595 int64
	_ = v595
	var v601 int32
	_ = v601
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v622 int64
	_ = v622
	var v625 int64
	_ = v625
	var v630 int64
	_ = v630
	var v641 float64
	_ = v641
	var v644 float64
	_ = v644
	var v646 float64
	_ = v646
	var v649 float64
	_ = v649
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v661 int64
	_ = v661
	var v664 int64
	_ = v664
	var v669 int64
	_ = v669
	var v675 int64
	_ = v675
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v704 int64
	_ = v704
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v718 int32
	_ = v718
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v747 int64
	_ = v747
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v764 int64
	_ = v764
	var v766 int32
	_ = v766
	var v768 int64
	_ = v768
	var v773 int64
	_ = v773
	var v777 int32
	_ = v777
	var v779 int64
	_ = v779
	var v780 int64
	_ = v780
	var v783 int64
	_ = v783
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v816 int64
	_ = v816
	var v819 int64
	_ = v819
	var v824 int64
	_ = v824
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v837 int64
	_ = v837
	var v840 int64
	_ = v840
	var v845 int64
	_ = v845
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v859 int64
	_ = v859
	var v862 int64
	_ = v862
	var v867 int64
	_ = v867
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v881 int64
	_ = v881
	var v884 int64
	_ = v884
	var v889 int64
	_ = v889
	var v894 int32
	_ = v894
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v915 int64
	_ = v915
	var v917 int64
	_ = v917
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int64
	_ = v924
	var v926 int64
	_ = v926
	var v928 int32
	_ = v928
	var v930 int32
	_ = v930
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v942 int64
	_ = v942
	var v944 int32
	_ = v944
	var v946 int64
	_ = v946
	var v951 int64
	_ = v951
	var v955 int32
	_ = v955
	var v957 int64
	_ = v957
	var v958 int64
	_ = v958
	var v961 int64
	_ = v961
	var v967 int64
	_ = v967
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1025 int32
	_ = v1025
	var v1031 int32
	_ = v1031
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1091 int32
	_ = v1091
	var v1099 int32
	_ = v1099
	var v1105 int32
	_ = v1105
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1135 int32
	_ = v1135
	var v1149 int64
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1156 int64
	_ = v1156
	var v1163 int64
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1170 int32
	_ = v1170
	var v1176 int32
	_ = v1176
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1195 int32
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1225 int32
	_ = v1225
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1260 int32
	_ = v1260
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1286 int32
	_ = v1286
	var v1292 int32
	_ = v1292
	var v1296 int32
	_ = v1296
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1307 int32
	_ = v1307
	var v1311 int32
	_ = v1311
	var v1320 int32
	_ = v1320
	var v1331 int32
	_ = v1331
	var v1332 int64
	_ = v1332
	var v1335 int64
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1340 int64
	_ = v1340
	var v1341 int64
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1350 int32
	_ = v1350
	var v1352 int32
	_ = v1352
	var v1356 int32
	_ = v1356
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1378 int32
	_ = v1378
	var v1380 int64
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1388 int32
	_ = v1388
	var v1395 int32
	_ = v1395
	var v1401 int64
	_ = v1401
	var v1407 int64
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1416 int32
	_ = v1416
	var v1421 int32
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1428 int32
	_ = v1428
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1438 int32
	_ = v1438
	var v1442 int32
	_ = v1442
	var v1453 int32
	_ = v1453
	var v1454 int32
	_ = v1454
	var v1456 int32
	_ = v1456
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1464 int32
	_ = v1464
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1477 int32
	_ = v1477
	var v1479 int32
	_ = v1479
	var v1484 int32
	_ = v1484
	var v1486 int32
	_ = v1486
	var v1495 int64
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1504 int32
	_ = v1504
	var v1508 int32
	_ = v1508
	var v1511 int32
	_ = v1511
	var v1515 int32
	_ = v1515
	var v1519 int32
	_ = v1519
	var v1521 int32
	_ = v1521
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1531 int32
	_ = v1531
	var v1533 int32
	_ = v1533
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1543 int32
	_ = v1543
	var v1547 int32
	_ = v1547
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1581 int32
	_ = v1581
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1596 int32
	_ = v1596
	var v1600 int32
	_ = v1600
	var v1615 int32
	_ = v1615
	var v1617 int32
	_ = v1617
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1637 int32
	_ = v1637
	var v1639 int32
	_ = v1639
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1649 int32
	_ = v1649
	var v1653 int32
	_ = v1653
	var v1667 int32
	_ = v1667
	var v1673 int32
	_ = v1673
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1685 int32
	_ = v1685
	var v1687 int32
	_ = v1687
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1698 int64
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1702 int64
	_ = v1702
	var v1707 int64
	_ = v1707
	var v1711 int32
	_ = v1711
	var v1713 int64
	_ = v1713
	var v1714 int64
	_ = v1714
	var v1717 int64
	_ = v1717
	var v1724 int32
	_ = v1724
	var v1726 int32
	_ = v1726
	var v1728 int32
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1732 int32
	_ = v1732
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1758 int32
	_ = v1758
	var v1764 int32
	_ = v1764
	var v1768 int32
	_ = v1768
	var v1771 int32
	_ = v1771
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1779 int32
	_ = v1779
	var v1783 int32
	_ = v1783
	var v1792 int32
	_ = v1792
	var v1802 int32
	_ = v1802
	var v1803 int64
	_ = v1803
	var v1806 int64
	_ = v1806
	var v1808 int32
	_ = v1808
	var v1811 int64
	_ = v1811
	var v1813 int64
	_ = v1813
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1820 int64
	_ = v1820
	var v1822 int32
	_ = v1822
	var v1823 int64
	_ = v1823
	var v1827 int32
	_ = v1827
	var v1830 int64
	_ = v1830
	var v1836 int32
	_ = v1836
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1842 int32
	_ = v1842
	var v1847 int32
	_ = v1847
	var v1849 int32
	_ = v1849
	var v1852 int32
	_ = v1852
	var v1853 int32
	_ = v1853
	var v1854 int32
	_ = v1854
	var v1857 int32
	_ = v1857
	var v1858 int32
	_ = v1858
	var v1860 int32
	_ = v1860
	var v1862 int32
	_ = v1862
	var v1868 int32
	_ = v1868
	var v1874 int32
	_ = v1874
	var v1878 int32
	_ = v1878
	var v1881 int32
	_ = v1881
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1889 int32
	_ = v1889
	var v1893 int32
	_ = v1893
	var v1902 int32
	_ = v1902
	var v1912 int32
	_ = v1912
	var v1914 int64
	_ = v1914
	var v1915 int32
	_ = v1915
	var v1916 int64
	_ = v1916
	var v1921 int32
	_ = v1921
	var v1925 int32
	_ = v1925
	var v1926 int64
	_ = v1926
	var v1929 int64
	_ = v1929
	var v1935 int64
	_ = v1935
	var v1939 int32
	_ = v1939
	var v1942 int64
	_ = v1942
	var v1952 int64
	_ = v1952
	var v1956 int64
	_ = v1956
	var v1963 int64
	_ = v1963
	var v1966 int64
	_ = v1966
	var v1968 int64
	_ = v1968
	var v1972 int32
	_ = v1972
	var v1982 int32
	_ = v1982
	var v1983 int32
	_ = v1983
	var v1984 int32
	_ = v1984
	var v1988 int32
	_ = v1988
	var v1991 int32
	_ = v1991
	var v1995 int32
	_ = v1995
	var v1997 int32
	_ = v1997
	var v1999 int32
	_ = v1999
	var v2008 int32
	_ = v2008
	var v2010 int32
	_ = v2010
	var v2014 int32
	_ = v2014
	var v2015 int32
	_ = v2015
	var v2017 int32
	_ = v2017
	var v2020 int32
	_ = v2020
	var v2024 int32
	_ = v2024
	var v2035 int32
	_ = v2035
	var v2048 int32
	_ = v2048
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2054 int32
	_ = v2054
	var v2057 int32
	_ = v2057
	var v2058 int64
	_ = v2058
	var v2059 int64
	_ = v2059
	var v2066 int64
	_ = v2066
	var v2070 int64
	_ = v2070
	var v2071 int64
	_ = v2071
	var v2073 int64
	_ = v2073
	var v2077 int64
	_ = v2077
	var v2084 int32
	_ = v2084
	var v2100 int32
	_ = v2100
	v17 = m.G0
	v19 = v17 - int32(32)
	m.G0 = v19
	goto L1
L1:
	;
	v21 = F_my_thread_init(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		v2084 = v19
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v2084
	F__ZSt9terminatev(m)
	mBase = m.M
	v2100 = m.ExcPending
	if v2100 != 0 {
		goto L567
	} else {
		goto L568
	}
L4:
	;
	v26 = m.G0
	v27 = int32(16)
	v28 = v26 - v27
	m.G0 = v28
	v31 = F___clock_gettime(m, int32(0), v28)
	mBase = m.M
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	v33 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))))
	m.G0 = v28 + v27
	v40 = base.I64_div_u_s(v33, int64(1000))
	goto L5
L5:
	;
	v44 = int64(1000000000)
	v45 = (v32*int64(1000000)+v40)*int64(1000) + v44
	v47 = base.I64_div_u_s(v45, v44)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 8))) = v47
	v51 = v45 - v47*v44
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = uint32(v51)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741056, 0, 4)))
	v60 = v19
	v67 = v54
	goto L6
L6:
	;
	v77 = v60
	v78 = int32(0)
	v84 = v67
	goto L11
L8:
	;
	v1508 = m.G0
	goto L386
L9:
	;
	v1423 = int32(0)
	base.AtomicStore32_8(m, int32(27616740), v1423, v1423)
	v1426 = int32(18740520)
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 0, 4)))
	if v1428 == v1423 {
		goto L370
	} else {
		goto L371
	}
L10:
	;
	v1421 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	v1495 = v1407
	v1497 = v1409
	v1504 = v1416
	goto L8
L11:
	;
	v90 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8)))))
	if v90 != int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v1401 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8)))))
	if v1401 == int64(0) {
		goto L9
	} else {
		goto L368
	}
L13:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619113, 0, 1))))
	if v94 != 0 {
		v1495 = v90
		v1497 = v77
		v1504 = v84
		goto L8
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v96 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v99 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v99 != int32(1) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L15
L17:
	;
	goto L12
L18:
	;
	v149 = m.G0
	v150 = int32(16)
	v151 = v149 - v150
	m.G0 = v151
	v154 = F___clock_gettime(m, int32(0), v151)
	mBase = m.M
	v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 8)))
	v156 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4))))
	m.G0 = v151 + v150
	v163 = base.I64_div_u_s(v156, int64(1000))
	goto L33
L19:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(int32(257)) <= base.Ui32(v103) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(v107) < base.Ui32(int32(base.Ui32(v109)>>(uint(int32(1))%32))) {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if int32(2) < v114 {
		v1388 = v77
		v1395 = v84
		goto L17
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v119 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8)))))
	if v119 != int64(0) {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v124 = base.AtomicLoad32_8u(m, int32(18740416), int32(0))
	if v124 != int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v145 = F___pthread_cond_timedwait(m, int32(18740424), int32(18740352), v77+int32(8))
	mBase = m.M
	goto L18
L27:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	if v128 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v130 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8)))
	if base.F64_ne(v130, float64(0)) != 0 {
		goto L26
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v134 = int32(0)
	base.AtomicStore32_8(m, int32(18740576), v134, v134)
	v140 = F___pthread_cond_timedwait(m, int32(18740424), int32(18740352), v134)
	mBase = m.M
	goto L32
L31:
	;
	goto L30
L32:
	;
	goto L18
L33:
	;
	v167 = int64(1000000000)
	v168 = (v155*int64(1000000)+v163)*int64(1000) + v167
	v170 = base.I64_div_u_s(v168, v167)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 8))) = v170
	v174 = v168 - v170*v167
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = uint32(v174)
	v178 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8)))))
	v180 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L34
	}
L34:
	;
	v185 = base.B2i32(v180 != int64(0))
	v190 = v78
	v192 = v180
	v196 = v84
	goto L35
L35:
	;
	if v185 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if int32(3) <= v1356 {
		goto L359
	} else {
		goto L360
	}
L38:
	;
	v1331 = int32(0)
	v1332 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v1335 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	goto L353
L39:
	;
	v185 = int32(0)
	v190 = v1099
	v196 = v1105
	goto L35
L40:
	;
	v1181 = int32(0)
	base.AtomicStore32_8(m, int32(18740416), v1181, v1165)
	v1183 = int32(18740472)
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740472, 0, 4)))
	if v1185 == v1181 {
		goto L297
	} else {
		goto L298
	}
L41:
	;
	v202 = int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v202 < v204 {
		v1165 = v202
		v1170 = v190
		v1176 = v196
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v213 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616752), int32(0), 8)))))
	if v178 != int64(0) {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	v208 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8))), uint64(v208))
	v1165 = v202
	v1170 = v190
	v1176 = v196
	goto L40
L45:
	;
	v1110 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1111 = int32(18740412)
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	v1115 = v1113 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4))) = v1115
	if base.Ui32(v1115) <= base.Ui32(int32(1)) {
		goto L277
	} else {
		goto L278
	}
L46:
	;
	F__ZL16buf_do_LRU_batchmP16flush_counters_t(m, v1020, v77+int32(24))
	mBase = m.M
	v1038 = m.ExcPending
	if v1038 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L252
	}
L47:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740392, 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v317 = base.F64_div(base.F64_mul(base.F64_convert_i32_u(v307), float64(100)), base.F64_convert_i32_u(v312+v314))
	v319 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619168, 0, 8)))
	if base.F64_ne(v319, float64(0)) != 0 {
		goto L91
	} else {
		goto L92
	}
L48:
	;
	if base.Ui64(v192) < base.Ui64(v297) {
		goto L80
	} else {
		goto L81
	}
L49:
	;
	if base.Ui64(v213) < base.Ui64(v178) {
		goto L77
	} else {
		goto L78
	}
L50:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619113, 0, 1))))
	if v217 != 0 {
		v1407 = v178
		v1409 = v77
		v1416 = v196
		goto L10
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if v213 != int64(0) {
		v297 = v213
		goto L48
	} else {
		goto L68
	}
L53:
	;
	if base.Ui64(v192) < base.Ui64(v178) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v220 <= int32(1) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v224 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8))), uint64(v224))
	goto L57
L56:
	;
	goto L57
L57:
	;
	v227 = int32(18740520)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 0, 4)))
	if v229 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L52
L59:
	;
	v233 = F___private_cond_signal(m, v227, int32(-1))
	mBase = m.M
	goto L58
L60:
	;
	goto L61
L61:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 12, 4)))
	if v234 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v236 = int32(18740528)
	goto L65
L63:
	;
	goto L64
L64:
	;
	goto L58
L65:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740528, 0, 4)))
	v243 = base.AtomicRmwCmpxchg32(m, v236, int32(0), v239, v239+int32(1))
	if v239 != v243 {
		goto L65
	} else {
		goto L67
	}
L66:
	;
	F___wasilibc_futex_wake_wasix(m, v236, int32(2147483647))
	mBase = m.M
	goto L64
L67:
	;
	goto L66
L68:
	;
	v257 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v257 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if int32(2) < v292 {
		v1388 = v77
		v1395 = v196
		goto L17
	} else {
		goto L76
	}
L70:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v261) < base.Ui32(int32(257)) {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v272 = int32(0)
	base.AtomicStore32_8(m, int32(18740416), v272, v272)
	v275 = int32(18740412)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4))) = v277 + int32(2)
	v282 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	F__Z35os_aio_wait_until_no_pending_writesb(m, v272)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L75
	}
L73:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(int32(base.Ui32(v267)>>(uint(int32(1))%32))) <= base.Ui32(v265) {
		goto L69
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	v289 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v1020 = v284
	v1025 = v190
	v1031 = v196
	goto L46
L76:
	;
	v304 = int64(0)
	goto L47
L77:
	;
	v296 = v178
	goto L79
L78:
	;
	v296 = v213
	goto L79
L79:
	;
	v297 = v296
	goto L48
L80:
	;
	v304 = v297
	goto L47
L81:
	;
	goto L82
L82:
	;
	v299 = int64(0)
	v303 = base.AtomicRmwCmpxchg64(m, int32(0), int32(27616752), v297, v299)
	v304 = v299
	goto L47
L83:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	v1009 = v1008 - v993
	if base.Ui32(v1009) <= base.Ui32(v1008) {
		goto L243
	} else {
		goto L244
	}
L84:
	;
	v909 = int32(27616764)
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616764, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616764, 0, 4))) = v911 + int32(1)
	if v894 != 0 {
		goto L222
	} else {
		goto L223
	}
L85:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619148, 0, 4)))
	v793 = int32(3)
	v794 = base.I32_div_u_s(v718, v793)
	if base.Ui32(v718) < base.Ui32(v793) {
		goto L193
	} else {
		goto L194
	}
L86:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 4)))
	v753 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v754 = F__ZL28buf_flush_list_holding_mutexmy(m, v751, v747)
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L187
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740420, 0, 4))) = v196
	v737 = int32(18740412)
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4))) = v739 + int32(2)
	v746 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	v747 = int64(-1)
	v749 = int32(27619148)
	v750 = v196
	goto L86
L88:
	;
	v390 = int32(0)
	base.AtomicStore32_8(m, int32(18740416), v390, v390)
	v393 = int32(18740412)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4))) = v395 + int32(2)
	v400 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	if v304 != int64(0) {
		v747 = v304
		v749 = int32(27619152)
		v750 = v388
		goto L86
	} else {
		goto L112
	}
L89:
	;
	v367 = int32(0)
	v368 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v372 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v377 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619176, 0, 8)))
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744240, 0, 8)))
	if base.Ui64(v368-v192+v372&int64(8589934591)) <= base.Ui64(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(v377, base.F64_convert_i64_u(v379)), float64(100)))) {
		v1165 = v363
		v1170 = v190
		v1176 = v365
		goto L40
	} else {
		goto L111
	}
L90:
	;
	v360 = int32(1)
	if v304 != int64(0) {
		v386 = v360
		v388 = v351
		goto L88
	} else {
		goto L110
	}
L91:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741056, 0, 4)))
	if v323 == v196 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	v354 = int32(1)
	if v304 != int64(0) {
		v386 = v354
		v388 = v196
		goto L88
	} else {
		goto L108
	}
L94:
	;
	v327 = base.AtomicLoad32_8u(m, int32(18740416), int32(0))
	if v327 == int32(1) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v351 = v323
	goto L96
L96:
	;
	if base.F64_gt(v319, v317) != 0 {
		goto L90
	} else {
		goto L107
	}
L97:
	;
	v330 = m.G0
	goto L100
L98:
	;
	goto L99
L99:
	;
	v351 = v196
	goto L96
L100:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	F__ZNSt3__25mutex4lockEv(m, v332)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616680, 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 100, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v332)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L105
	}
L102:
	;
	m.ExcPending = 0
	m.G0 = v330
	F__ZSt9terminatev(m)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L104
	}
L103:
	;
	goto L101
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	if v343 == int32(0) {
		goto L87
	} else {
		goto L106
	}
L106:
	;
	goto L99
L107:
	;
	v386 = int32(0)
	v388 = v351
	goto L88
L108:
	;
	v358 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619160, 0, 8)))
	if base.F64_lt(v317, v358) != 0 {
		v363 = v354
		v365 = v196
		goto L89
	} else {
		goto L109
	}
L109:
	;
	v386 = v354
	v388 = v196
	goto L88
L110:
	;
	v363 = v360
	v365 = v351
	goto L89
L111:
	;
	v386 = v363
	v388 = v365
	goto L88
L112:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619112, 0, 1))))
	if v407 == int32(0) {
		v747 = int64(-1)
		v749 = int32(27619148)
		v750 = v388
		goto L86
	} else {
		goto L113
	}
L113:
	;
	v410 = int32(0)
	v413 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v416 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v419 = v413 + v416&int64(8589934591)
	if base.Ui64(v419) < base.Ui64(v192) {
		v453 = v410
		goto L114
	} else {
		goto L115
	}
L114:
	;
	goto L117
L115:
	;
	v422 = v419 - v192
	v424 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619176, 0, 8)))
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744240, 0, 8)))
	if base.Ui64(v422) < base.Ui64(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(v424, base.F64_convert_i64_u(v426)), float64(100)))) {
		v453 = int32(0)
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v436 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744248, 0, 8)))
	v437 = base.I64_div_u_s(v422*int64(100), v436)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619148, 0, 4)))
	v444 = base.I32_div_u_s(v441, v443)
	v453 = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_mul(base.F64_sqrt(base.F64_convert_i64_u(v437)), base.F64_convert_i64_u(v437*base.I64_extend_i32_u(v444))), float64(7.5)))
	goto L114
L117:
	;
	v457 = m.G0
	v459 = v457 - int32(16)
	m.G0 = v459
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 8))) = int64(0)
	v464 = int64(1000000000)
	v467 = F___wasi_clock_time_get(m, int32(0), v464, v459+int32(8))
	mBase = m.M
	v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 8)))
	v470 = base.I64_div_u_s(v468, v464)
	goto L122
L120:
	;
	v476 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27619160, 0, 8)))
	if v453 != 0 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	goto L123
L123:
	;
	m.G0 = v459 + int32(16)
	goto L120
L124:
	;
	v501 = int32(27616776)
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616776, 0, 4)))
	v504 = v503 + v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616776, 0, 4))) = v504
	v506 = int32(27616784)
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616784, 0, 4)))
	v509 = int32(1)
	v510 = v508 + v509
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616784, 0, 4))) = v510
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619184, 0, 4)))
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616792, 0, 8)))
	v519 = base.I32_wrap_i64(v470 - v517)
	if base.Ui32(v519) <= base.Ui32(v509) {
		goto L139
	} else {
		goto L140
	}
L125:
	;
	v478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616768, 0, 8)))
	if v478 != int64(0) {
		goto L124
	} else {
		goto L128
	}
L126:
	;
	goto L127
L127:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616768, 0, 8))) = v419
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616792, 0, 8))) = v470
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619148, 0, 4)))
	if base.Ui32(v307) <= base.Ui32(v487) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L127
L129:
	;
	v894 = v307
	goto L84
L130:
	;
	goto L131
L131:
	;
	if base.F64_gt(v476, float64(1)) != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v492 = base.F64_div(v317, v476)
	goto L134
L133:
	;
	v492 = v317
	goto L134
L134:
	;
	if base.Ui32(base.I32_trunc_sat_f64_u(base.F64_mul(v492, base.F64_convert_i32_u(v487)))) < base.Ui32(v307) {
		v894 = v487
		goto L84
	} else {
		goto L135
	}
L135:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	if base.Ui32(v307) < base.Ui32(v498) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v500 = v307
	goto L138
L137:
	;
	v500 = v498
	goto L138
L138:
	;
	v894 = v500
	goto L84
L139:
	;
	v522 = v509
	goto L141
L140:
	;
	v522 = v519
	goto L141
L141:
	;
	if base.B2i32(base.Ui32(v510) < base.Ui32(v513))&base.B2i32(base.Ui32(v522) < base.Ui32(v513)) == int32(0) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v527 = int32(27616780)
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616780, 0, 4)))
	v530 = base.I32_div_u_s(v504, v522)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616780, 0, 4))) = int32(base.Ui32(v529+v530) >> (uint(int32(1)) % 32))
	v535 = int32(27616800)
	v537 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616800, 0, 8)))
	v540 = base.I64_div_u_s(v419-v478, base.I64_extend_i32_u(v522))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616800, 0, 8))) = int64(base.Ui64(v537+v540) >> (uint(int64(1)) % 64))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616764, 0, 4)))
	if v546 != 0 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	goto L144
L144:
	;
	v615 = int32(0)
	v616 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v616&int32(33554432) == v615 {
		goto L160
	} else {
		goto L161
	}
L145:
	;
	v547 = int32(27616760)
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616760, 0, 4)))
	v550 = base.I32_div_u_s(v549, v546)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616760, 0, 4))) = v550
	goto L147
L146:
	;
	goto L147
L147:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616792, 0, 8))) = v470
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616768, 0, 8))) = v419
	v557 = int32(0)
	v558 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v558&int32(524288) == v557 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v579 = int32(0)
	v580 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v580&int32(1048576) == v579 {
		goto L154
	} else {
		goto L155
	}
L149:
	;
	v565 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27616760, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553384, 0, 8))) = v565
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553392, 0, 8)))
	if v568 < v565 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553392, 0, 8))) = v565
	goto L152
L151:
	;
	goto L152
L152:
	;
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553400, 0, 8)))
	if v573 <= v565 {
		goto L148
	} else {
		goto L153
	}
L153:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553400, 0, 8))) = v565
	goto L148
L154:
	;
	v601 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616764, 0, 4))) = v601
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616760, 0, 4))) = v601
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616784, 0, 4))) = v601
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616776, 0, 4))) = v601
	goto L144
L155:
	;
	v587 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27616764, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553480, 0, 8))) = v587
	v590 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553488, 0, 8)))
	if v590 < v587 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553488, 0, 8))) = v587
	goto L158
L157:
	;
	goto L158
L158:
	;
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553496, 0, 8)))
	if v595 <= v587 {
		goto L154
	} else {
		goto L159
	}
L159:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553496, 0, 8))) = v587
	goto L154
L160:
	;
	if v386|base.F64_eq(v476, float64(0)) == int32(0) {
		goto L166
	} else {
		goto L167
	}
L161:
	;
	v622 = base.I64_extend_i32_u(v453)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553960, 0, 8))) = v622
	v625 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553968, 0, 8)))
	if v625 < v622 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553968, 0, 8))) = v622
	goto L164
L163:
	;
	goto L164
L164:
	;
	v630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553976, 0, 8)))
	if v630 <= v622 {
		goto L160
	} else {
		goto L165
	}
L165:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553976, 0, 8))) = v622
	goto L160
L166:
	;
	v641 = base.F64_div(v317, v476)
	v644 = base.F64_div(base.F64_convert_i32_u(v453), float64(100))
	if base.F64_lt(v644, v641) != 0 {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v649 = float64(1)
	goto L168
L168:
	;
	v651 = int32(0)
	v652 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v652&int32(16777216) == v651 {
		goto L172
	} else {
		goto L173
	}
L169:
	;
	v646 = v641
	goto L171
L170:
	;
	v646 = v644
	goto L171
L171:
	;
	v649 = v646
	goto L168
L172:
	;
	v675 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616800, 0, 8)))
	v677 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v678 = int32(0)
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740400, 0, 4)))
	if v680 == v678 {
		v718 = v678
		goto L178
	} else {
		goto L179
	}
L173:
	;
	v661 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(v649, float64(100))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553864, 0, 8))) = v661
	v664 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553872, 0, 8)))
	if v664 < v661 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553872, 0, 8))) = v661
	goto L176
L175:
	;
	goto L176
L176:
	;
	v669 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553880, 0, 8)))
	if v669 <= v661 {
		goto L172
	} else {
		goto L177
	}
L177:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553880, 0, 8))) = v661
	goto L172
L178:
	;
	v731 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L85
L179:
	;
	v688 = v680
	v689 = int32(0)
	goto L180
L180:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v704 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v688, int32(16), 8)))))
	if base.Ui64(v675*int64(3)+v192) < base.Ui64(v704) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v718 = v707
	goto L178
L182:
	;
	v718 = v689
	goto L178
L183:
	;
	goto L184
L184:
	;
	v707 = v689 + int32(1)
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	if base.Ui32(v709) <= base.Ui32(v707) {
		v718 = v707
		goto L178
	} else {
		goto L185
	}
L185:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 184, 4)))
	if v713 != 0 {
		v688 = v713
		v689 = v689 + int32(1)
		goto L180
	} else {
		goto L186
	}
L186:
	;
	goto L181
L187:
	;
	v757 = int32(0)
	v758 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567288), int32(0), 4)))))
	if v758&int32(2) == v757 {
		v993 = v754
		v997 = v190
		v1003 = v750
		goto L83
	} else {
		goto L188
	}
L188:
	;
	v764 = base.I64_extend_i32_u(v754)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554920, 0, 8))) = v764
	v766 = int32(27554824)
	v768 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554824, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554824, 0, 8))) = v768 + int64(1)
	v773 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554928, 0, 8)))
	if v773 < v764 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554928, 0, 8))) = v764
	goto L191
L190:
	;
	goto L191
L191:
	;
	v777 = int32(27554728)
	v779 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554728, 0, 8)))
	v780 = v779 + v764
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554728, 0, 8))) = v780
	v783 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554736, 0, 8)))
	if v780 <= v783 {
		v993 = v754
		v997 = v190
		v1003 = v750
		goto L83
	} else {
		goto L192
	}
L192:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554736, 0, 8))) = v780
	v993 = v754
	v997 = v190
	v1003 = v750
	goto L83
L193:
	;
	v797 = int32(1)
	goto L195
L194:
	;
	v797 = v794
	goto L195
L195:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616780, 0, 4)))
	v803 = base.I32_div_u_s(base.I32_trunc_sat_f64_u(base.F64_mul(v649, base.F64_convert_i32_u(v788)))+(v797+v799), int32(3))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	if base.Ui32(v803) < base.Ui32(v805) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v807 = v803
	goto L198
L197:
	;
	v807 = v805
	goto L198
L198:
	;
	v809 = int32(0)
	v810 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v810&int32(131072) == v809 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v830 = int32(0)
	v831 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v831&int32(262144) == v830 {
		goto L205
	} else {
		goto L206
	}
L200:
	;
	v816 = base.I64_extend_i32_u(v807)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553192, 0, 8))) = v816
	v819 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553200, 0, 8)))
	if v819 < v816 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553200, 0, 8))) = v816
	goto L203
L202:
	;
	goto L203
L203:
	;
	v824 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553208, 0, 8)))
	if v824 <= v816 {
		goto L199
	} else {
		goto L204
	}
L204:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553208, 0, 8))) = v816
	goto L199
L205:
	;
	v851 = int32(0)
	v852 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v852&int32(4194304) == v851 {
		goto L211
	} else {
		goto L212
	}
L206:
	;
	v837 = base.I64_extend_i32_u(v797)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553288, 0, 8))) = v837
	v840 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553296, 0, 8)))
	if v840 < v837 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553296, 0, 8))) = v837
	goto L209
L208:
	;
	goto L209
L209:
	;
	v845 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553304, 0, 8)))
	if v845 <= v837 {
		goto L205
	} else {
		goto L210
	}
L210:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553304, 0, 8))) = v837
	goto L205
L211:
	;
	v873 = int32(0)
	v874 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v874&int32(8388608) == v873 {
		v894 = v807
		goto L84
	} else {
		goto L217
	}
L212:
	;
	v859 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27616780, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553672, 0, 8))) = v859
	v862 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553680, 0, 8)))
	if v862 < v859 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553680, 0, 8))) = v859
	goto L215
L214:
	;
	goto L215
L215:
	;
	v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553688, 0, 8)))
	if v867 <= v859 {
		goto L211
	} else {
		goto L216
	}
L216:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553688, 0, 8))) = v859
	goto L211
L217:
	;
	v881 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616800, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553768, 0, 8))) = v881
	v884 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553776, 0, 8)))
	if v884 < v881 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553776, 0, 8))) = v881
	goto L220
L219:
	;
	goto L220
L220:
	;
	v889 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553784, 0, 8)))
	if v889 <= v881 {
		v894 = v807
		goto L84
	} else {
		goto L221
	}
L221:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553784, 0, 8))) = v881
	v894 = v807
	goto L84
L222:
	;
	v915 = F_my_interval_timer(m)
	mBase = m.M
	v917 = base.I64_div_u_s(v915, int64(1000000))
	goto L225
L223:
	;
	goto L224
L224:
	;
	v967 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616752), int32(0), 8)))))
	if base.Ui64(v192) < base.Ui64(v967) {
		goto L237
	} else {
		goto L238
	}
L225:
	;
	v920 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v922 = F__ZL28buf_flush_list_holding_mutexmy(m, v894, int64(-1))
	mBase = m.M
	v923 = m.ExcPending
	if v923 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L226
	}
L226:
	;
	v924 = F_my_interval_timer(m)
	mBase = m.M
	v926 = base.I64_div_u_s(v924, int64(1000000))
	goto L227
L227:
	;
	v928 = int32(27616760)
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616760, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616760, 0, 4))) = v930 + (base.I32_wrap_i64(v926) - base.I32_wrap_i64(v917))
	v935 = int32(0)
	v936 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v936&int32(134217728) == v935 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v993 = v922
	v997 = v922
	v1003 = v388
	goto L83
L229:
	;
	goto L230
L230:
	;
	v942 = base.I64_extend_i32_u(v922)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554344, 0, 8))) = v942
	v944 = int32(27554248)
	v946 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554248, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554248, 0, 8))) = v946 + int64(1)
	v951 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554352, 0, 8)))
	if v951 < v942 {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554352, 0, 8))) = v942
	goto L233
L232:
	;
	goto L233
L233:
	;
	v955 = int32(27554152)
	v957 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554152, 0, 8)))
	v958 = v957 + v942
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554152, 0, 8))) = v958
	v961 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554160, 0, 8)))
	if v958 <= v961 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v993 = v922
	v997 = v922
	v1003 = v388
	goto L83
L235:
	;
	goto L236
L236:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554160, 0, 8))) = v958
	v993 = v922
	v997 = v922
	v1003 = v388
	goto L83
L237:
	;
	v985 = int32(0)
	F__Z35os_aio_wait_until_no_pending_writesb(m, v985)
	mBase = m.M
	v988 = m.ExcPending
	if v988 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L242
	}
L238:
	;
	v971 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v971 != int32(1) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v975) < base.Ui32(int32(257)) {
		v1099 = v190
		v1105 = v388
		goto L45
	} else {
		goto L240
	}
L240:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(int32(base.Ui32(v981)>>(uint(int32(1))%32))) <= base.Ui32(v979) {
		v1099 = v190
		v1105 = v388
		goto L45
	} else {
		goto L241
	}
L241:
	;
	goto L237
L242:
	;
	v990 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v993 = v985
	v997 = v190
	v1003 = v388
	goto L83
L243:
	;
	v1012 = v1009
	goto L245
L244:
	;
	v1012 = int32(0)
	goto L245
L245:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(v1014) < base.Ui32(v1008) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1016 = v1014
	goto L248
L247:
	;
	v1016 = v1008
	goto L248
L248:
	;
	if base.Ui32(v1016) < base.Ui32(v1012) {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1018 = v1012
	goto L251
L250:
	;
	v1018 = v1016
	goto L251
L251:
	;
	v1020 = v1018
	v1025 = v997
	v1031 = v1003
	goto L46
L252:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 28, 4)))
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
	if base.Ui32(v1020) <= base.Ui32(v1041) {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	v1091 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v1099 = v1041 + v1025
	v1105 = v1031
	goto L45
L254:
	;
	F__ZL16buf_do_LRU_batchmP16flush_counters_t(m, int32(0), v77+int32(24))
	mBase = m.M
	v1047 = m.ExcPending
	if v1047 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L257
	}
L255:
	;
	v1049 = v1039
	goto L256
L256:
	;
	if int32(0)-v1049 != v1039 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 28, 4)))
	v1049 = v1048
	goto L256
L258:
	;
	v1053 = int32(1)
	base.AtomicStore32_8(m, int32(18740568), int32(0), v1053)
	goto L261
L259:
	;
	goto L260
L260:
	;
	if v1041 != 0 {
		goto L253
	} else {
		goto L274
	}
L261:
	;
	v1056 = int32(18740612)
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740612, 0, 4)))
	if v1058 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	goto L253
L265:
	;
	v1062 = F___private_cond_signal(m, v1056, int32(-1))
	mBase = m.M
	goto L264
L266:
	;
	goto L267
L267:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740612, 12, 4)))
	if v1063 != 0 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1065 = int32(18740620)
	goto L271
L269:
	;
	goto L270
L270:
	;
	goto L264
L271:
	;
	v1068 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740620, 0, 4)))
	v1072 = base.AtomicRmwCmpxchg32(m, v1065, int32(0), v1068, v1068+int32(1))
	if v1068 != v1072 {
		goto L271
	} else {
		goto L273
	}
L272:
	;
	F___wasilibc_futex_wake_wasix(m, v1065, int32(2147483647))
	mBase = m.M
	goto L270
L273:
	;
	goto L272
L274:
	;
	v1087 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v1087 != 0 {
		goto L253
	} else {
		goto L275
	}
L275:
	;
	F__ZN10buf_pool_t8LRU_warnEv(m)
	mBase = m.M
	v1089 = m.ExcPending
	if v1089 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L276
	}
L276:
	;
	goto L253
L277:
	;
	goto L280
L278:
	;
	goto L279
L279:
	;
	v1149 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v1150 = m.ExcPending
	if v1150 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L293
	}
L280:
	;
	v1119 = int32(18740472)
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740472, 0, 4)))
	if v1121 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L281:
	;
	goto L279
L283:
	;
	goto L281
L284:
	;
	v1125 = F___private_cond_signal(m, v1119, int32(-1))
	mBase = m.M
	goto L283
L285:
	;
	goto L286
L286:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740472, 12, 4)))
	if v1126 != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1128 = int32(18740480)
	goto L290
L288:
	;
	goto L289
L289:
	;
	goto L283
L290:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740480, 0, 4)))
	v1135 = base.AtomicRmwCmpxchg32(m, v1128, int32(0), v1131, v1131+int32(1))
	if v1131 != v1135 {
		goto L290
	} else {
		goto L292
	}
L291:
	;
	F___wasilibc_futex_wake_wasix(m, v1128, int32(2147483647))
	mBase = m.M
	goto L289
L292:
	;
	goto L291
L293:
	;
	if v1149 == int64(0) {
		goto L39
	} else {
		goto L294
	}
L294:
	;
	v1153 = int32(0)
	v1156 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616752), int32(0), 8)))))
	if base.Ui64(v1149) <= base.Ui64(v1156-int64(1)) {
		v1165 = v1153
		v1170 = v1099
		v1176 = v1105
		goto L40
	} else {
		goto L295
	}
L295:
	;
	v1163 = base.AtomicRmwCmpxchg64(m, int32(0), int32(27616752), v1156, int64(0))
	v1165 = v1153
	v1170 = v1099
	v1176 = v1105
	goto L40
L296:
	;
	v1209 = int32(18740520)
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 0, 4)))
	if v1211 == int32(0) {
		goto L307
	} else {
		goto L308
	}
L297:
	;
	v1189 = F___private_cond_signal(m, v1183, int32(-1))
	mBase = m.M
	goto L296
L298:
	;
	goto L299
L299:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740472, 12, 4)))
	if v1190 != 0 {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v1192 = int32(18740480)
	goto L303
L301:
	;
	goto L302
L302:
	;
	goto L296
L303:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740480, 0, 4)))
	v1199 = base.AtomicRmwCmpxchg32(m, v1192, int32(0), v1195, v1195+int32(1))
	if v1195 != v1199 {
		goto L303
	} else {
		goto L305
	}
L304:
	;
	F___wasilibc_futex_wake_wasix(m, v1192, int32(2147483647))
	mBase = m.M
	goto L302
L305:
	;
	goto L304
L306:
	;
	v1236 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v1238 = m.ExcPending
	if v1238 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L316
	}
L307:
	;
	v1215 = F___private_cond_signal(m, v1209, int32(-1))
	mBase = m.M
	goto L306
L308:
	;
	goto L309
L309:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 12, 4)))
	if v1216 != 0 {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1218 = int32(18740528)
	goto L313
L311:
	;
	goto L312
L312:
	;
	goto L306
L313:
	;
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740528, 0, 4)))
	v1225 = base.AtomicRmwCmpxchg32(m, v1218, int32(0), v1221, v1221+int32(1))
	if v1221 != v1225 {
		goto L313
	} else {
		goto L315
	}
L314:
	;
	F___wasilibc_futex_wake_wasix(m, v1218, int32(2147483647))
	mBase = m.M
	goto L312
L315:
	;
	goto L314
L316:
	;
	v1241 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v1241 != 0 {
		goto L37
	} else {
		goto L317
	}
L317:
	;
	v1243 = int32(0)
	v1244 = base.AtomicLoad32_8u(m, int32(27744028), v1243)
	if v1244 == v1243 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744380, 0, 1))))
	if v1248 != 0 {
		goto L37
	} else {
		goto L321
	}
L319:
	;
	goto L320
L320:
	;
	F__Z21fil_flush_file_spacesv(m)
	mBase = m.M
	v1254 = m.ExcPending
	if v1254 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L323
	}
L321:
	;
	v1250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if int32(1) < v1250 {
		goto L37
	} else {
		goto L322
	}
L322:
	;
	goto L320
L323:
	;
	F__Z22binlog_write_up_to_nowv(m)
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L324
	}
L324:
	;
	goto L325
L325:
	;
	v1257 = int32(27744040)
	v1260 = F___pthread_rwlock_trywrlock(m, v1257)
	mBase = m.M
	if v1260 != int32(10) {
		goto L329
	} else {
		goto L330
	}
L328:
	;
	goto L38
L329:
	;
	goto L328
L330:
	;
	v1265 = int32(-100)
	goto L331
L331:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1267 == int32(0) {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	v1280 = F___pthread_rwlock_trywrlock(m, v1257)
	mBase = m.M
	if v1280 != int32(10) {
		goto L329
	} else {
		goto L339
	}
L333:
	;
	goto L332
L334:
	;
	v1270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1270 != 0 {
		goto L333
	} else {
		goto L335
	}
L335:
	;
	v1271 = base.AtomicFence(m)
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1272 == int32(0) {
		goto L333
	} else {
		goto L336
	}
L336:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1275 != 0 {
		goto L333
	} else {
		goto L337
	}
L337:
	;
	v1276 = base.AtomicFence(m)
	v1278 = v1265 + int32(2)
	if v1278 != 0 {
		v1265 = v1278
		goto L331
	} else {
		goto L338
	}
L338:
	;
	goto L333
L339:
	;
	goto L340
L340:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1286 == int32(0) {
		goto L342
	} else {
		goto L343
	}
L341:
	;
	goto L329
L342:
	;
	v1320 = F___pthread_rwlock_trywrlock(m, v1257)
	mBase = m.M
	if v1320 == int32(10) {
		goto L340
	} else {
		goto L352
	}
L343:
	;
	goto L344
L344:
	;
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1296 = base.AtomicRmwCmpxchg32(m, v1257, int32(4), v1292, v1292+int32(1))
	if v1292 != v1296 {
		goto L344
	} else {
		goto L346
	}
L345:
	;
	v1299 = v1286 | int32(-2147483648)
	v1301 = base.AtomicRmwCmpxchg32(m, v1257, int32(0), v1286, v1299)
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v1303 = F___timedwait(m, v1257, v1299)
	mBase = m.M
	goto L347
L346:
	;
	goto L345
L347:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1311 = base.AtomicRmwCmpxchg32(m, v1257, int32(4), v1307, v1307-int32(1))
	if v1307 != v1311 {
		goto L347
	} else {
		goto L349
	}
L348:
	;
	if v1303 == int32(0) {
		goto L342
	} else {
		goto L350
	}
L349:
	;
	goto L348
L350:
	;
	if v1303 != int32(27) {
		goto L329
	} else {
		goto L351
	}
L351:
	;
	goto L342
L352:
	;
	goto L341
L353:
	;
	v1337 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1340 = v1335&int64(8589934591) + v1332
	v1341 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, v1340)
	mBase = m.M
	v1342 = m.ExcPending
	if v1342 != 0 {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	F__ZL18log_checkpoint_lowyy(m, v1341, v1340)
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L358
	}
L355:
	;
	m.ExcPending = 0
	m.G0 = v77
	F__ZSt9terminatev(m)
	mBase = m.M
	v1350 = m.ExcPending
	if v1350 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L357
	}
L356:
	;
	v1344 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L354
L357:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L358:
	;
	goto L37
L359:
	;
	v1360 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1388 = v77
	v1395 = v1176
	goto L17
L360:
	;
	goto L361
L361:
	;
	v1363 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v1363 == int32(1) {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v1367) < base.Ui32(int32(257)) {
		v78 = v1170
		v84 = v1176
		goto L11
	} else {
		goto L365
	}
L363:
	;
	goto L364
L364:
	;
	v1378 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1380 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v1381 = m.ExcPending
	if v1381 != 0 {
		v2084 = v77
		goto L3
	} else {
		goto L367
	}
L365:
	;
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(int32(base.Ui32(v1373)>>(uint(int32(1))%32))) <= base.Ui32(v1371) {
		v78 = v1170
		v84 = v1176
		goto L11
	} else {
		goto L366
	}
L366:
	;
	goto L364
L367:
	;
	v185 = int32(1)
	v190 = v1170
	v192 = v1380
	v196 = v1176
	goto L35
L368:
	;
	v1407 = v1401
	v1409 = v1388
	v1416 = v1395
	goto L10
L369:
	;
	v1453 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	v1454 = int32(0)
	v1456 = m.G1
	v1458 = v1456 + int32(368)
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1458)), 0, 4))) = v1454
	if v1459 == v1454 {
		goto L380
	} else {
		goto L381
	}
L370:
	;
	v1432 = F___private_cond_signal(m, v1426, int32(-1))
	mBase = m.M
	goto L369
L371:
	;
	goto L372
L372:
	;
	v1433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 12, 4)))
	if v1433 != 0 {
		goto L373
	} else {
		goto L374
	}
L373:
	;
	v1435 = int32(18740528)
	goto L376
L374:
	;
	goto L375
L375:
	;
	goto L369
L376:
	;
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740528, 0, 4)))
	v1442 = base.AtomicRmwCmpxchg32(m, v1435, int32(0), v1438, v1438+int32(1))
	if v1438 != v1442 {
		goto L376
	} else {
		goto L378
	}
L377:
	;
	F___wasilibc_futex_wake_wasix(m, v1435, int32(2147483647))
	mBase = m.M
	goto L375
L378:
	;
	goto L377
L379:
	;
	m.G0 = v1388 + int32(32)
	return
L380:
	;
	goto L379
L381:
	;
	v1464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459)), 144, 1))))
	if v1464 == int32(0) {
		goto L380
	} else {
		goto L382
	}
L382:
	;
	v1469 = F_pthread_mutex_destroy(m, v1459+int32(56))
	mBase = m.M
	v1472 = F_pthread_cond_destroy(m, v1459+int32(4))
	mBase = m.M
	v1474 = F___pthread_mutex_lock(m, int32(18966624))
	mBase = m.M
	v1475 = int32(18966424)
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4)))
	v1479 = v1477 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966424, 0, 4))) = v1479
	if v1479 == int32(0) {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1484 = F_pthread_cond_signal(m, int32(18966680))
	mBase = m.M
	goto L385
L384:
	;
	goto L385
L385:
	;
	v1486 = F___pthread_mutex_unlock(m, int32(18966624))
	mBase = m.M
	F___wrap_free(m, v1459)
	mBase = m.M
	goto L380
L386:
	;
	v1511 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v1511 == int32(1) {
		goto L390
	} else {
		goto L391
	}
L387:
	;
	v2052 = m.G0
	v2053 = int32(16)
	v2054 = v2052 - v2053
	m.G0 = v2054
	v2057 = F___clock_gettime(m, int32(0), v2054)
	mBase = m.M
	v2058 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2054)), 0, 8)))
	v2059 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2054)), 8, 4))))
	m.G0 = v2054 + v2053
	v2066 = base.I64_div_u_s(v2059, int64(1000))
	goto L566
L388:
	;
	m.ExcPending = 0
	m.G0 = v1508
	F__ZSt9terminatev(m)
	mBase = m.M
	v2048 = m.ExcPending
	if v2048 != 0 {
		v2084 = v1497
		goto L3
	} else {
		goto L565
	}
L389:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619152, 0, 4)))
	goto L442
L390:
	;
	v1515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v1515) < base.Ui32(int32(257)) {
		goto L389
	} else {
		goto L393
	}
L391:
	;
	goto L392
L392:
	;
	v1525 = int32(18740352)
	v1526 = F___pthread_mutex_lock(m, v1525)
	mBase = m.M
	v1528 = int32(0)
	base.AtomicStore32_8(m, int32(18740416), v1528, v1528)
	v1531 = int32(18740412)
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4))) = v1533 + int32(2)
	v1538 = F___pthread_mutex_unlock(m, v1525)
	mBase = m.M
	v1540 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v1543 = base.AtomicLoad32_8u(m, int32(18740568), v1528)
	if v1543 == int32(1) {
		goto L396
	} else {
		goto L397
	}
L393:
	;
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(int32(base.Ui32(v1521)>>(uint(int32(1))%32))) <= base.Ui32(v1519) {
		goto L389
	} else {
		goto L394
	}
L394:
	;
	goto L392
L395:
	;
	v1626 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v1628 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1629 = int32(18740412)
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4)))
	v1633 = v1631 - int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740412, 0, 4))) = v1633
	if base.Ui32(v1633) <= base.Ui32(int32(1)) {
		goto L426
	} else {
		goto L427
	}
L396:
	;
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	if base.Ui32(v1547) < base.Ui32(int32(257)) {
		goto L395
	} else {
		goto L399
	}
L397:
	;
	goto L398
L398:
	;
	v1558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619148, 0, 4)))
	v1559 = m.G0
	v1561 = v1559 - int32(16)
	m.G0 = v1561
	F__ZL16buf_do_LRU_batchmP16flush_counters_t(m, v1558, v1561+int32(8))
	mBase = m.M
	v1566 = m.ExcPending
	if v1566 != 0 {
		goto L388
	} else {
		goto L401
	}
L399:
	;
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740596, 0, 4)))
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740124, 0, 4)))
	if base.Ui32(int32(base.Ui32(v1553)>>(uint(int32(1))%32))) <= base.Ui32(v1551) {
		goto L395
	} else {
		goto L400
	}
L400:
	;
	goto L398
L401:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 12, 4)))
	v1569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 8, 4)))
	if base.Ui32(v1558) <= base.Ui32(v1569) {
		goto L403
	} else {
		goto L404
	}
L402:
	;
	m.G0 = v1561 + int32(16)
	goto L395
L403:
	;
	F__ZL16buf_do_LRU_batchmP16flush_counters_t(m, int32(0), v1561+int32(8))
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L388
	} else {
		goto L406
	}
L404:
	;
	v1577 = v1567
	goto L405
L405:
	;
	if v1567 != int32(0)-v1577 {
		goto L407
	} else {
		goto L408
	}
L406:
	;
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1561)), 12, 4)))
	v1577 = v1576
	goto L405
L407:
	;
	v1581 = int32(1)
	base.AtomicStore32_8(m, int32(18740568), int32(0), v1581)
	goto L410
L408:
	;
	goto L409
L409:
	;
	if v1569 != 0 {
		goto L402
	} else {
		goto L423
	}
L410:
	;
	v1584 = int32(18740612)
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740612, 0, 4)))
	if v1586 == int32(0) {
		goto L414
	} else {
		goto L415
	}
L413:
	;
	goto L402
L414:
	;
	v1590 = F___private_cond_signal(m, v1584, int32(-1))
	mBase = m.M
	goto L413
L415:
	;
	goto L416
L416:
	;
	v1591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740612, 12, 4)))
	if v1591 != 0 {
		goto L417
	} else {
		goto L418
	}
L417:
	;
	v1593 = int32(18740620)
	goto L420
L418:
	;
	goto L419
L419:
	;
	goto L413
L420:
	;
	v1596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740620, 0, 4)))
	v1600 = base.AtomicRmwCmpxchg32(m, v1593, int32(0), v1596, v1596+int32(1))
	if v1596 != v1600 {
		goto L420
	} else {
		goto L422
	}
L421:
	;
	F___wasilibc_futex_wake_wasix(m, v1593, int32(2147483647))
	mBase = m.M
	goto L419
L422:
	;
	goto L421
L423:
	;
	v1615 = base.AtomicLoad32_8u(m, int32(18740568), int32(0))
	if v1615 != 0 {
		goto L402
	} else {
		goto L424
	}
L424:
	;
	F__ZN10buf_pool_t8LRU_warnEv(m)
	mBase = m.M
	v1617 = m.ExcPending
	if v1617 != 0 {
		goto L388
	} else {
		goto L425
	}
L425:
	;
	goto L402
L426:
	;
	goto L429
L427:
	;
	goto L428
L428:
	;
	v1667 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L389
L429:
	;
	v1637 = int32(18740472)
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740472, 0, 4)))
	if v1639 == int32(0) {
		goto L433
	} else {
		goto L434
	}
L430:
	;
	goto L428
L432:
	;
	goto L430
L433:
	;
	v1643 = F___private_cond_signal(m, v1637, int32(-1))
	mBase = m.M
	goto L432
L434:
	;
	goto L435
L435:
	;
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740472, 12, 4)))
	if v1644 != 0 {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v1646 = int32(18740480)
	goto L439
L437:
	;
	goto L438
L438:
	;
	goto L432
L439:
	;
	v1649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740480, 0, 4)))
	v1653 = base.AtomicRmwCmpxchg32(m, v1646, int32(0), v1649, v1649+int32(1))
	if v1649 != v1653 {
		goto L439
	} else {
		goto L441
	}
L440:
	;
	F___wasilibc_futex_wake_wasix(m, v1646, int32(2147483647))
	mBase = m.M
	goto L438
L441:
	;
	goto L440
L442:
	;
	v1675 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v1676 = F__ZL28buf_flush_list_holding_mutexmy(m, v1673, v1495)
	mBase = m.M
	v1677 = m.ExcPending
	if v1677 != 0 {
		goto L444
	} else {
		goto L445
	}
L443:
	;
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v1687 = m.ExcPending
	if v1687 != 0 {
		goto L388
	} else {
		goto L447
	}
L444:
	;
	m.ExcPending = 0
	m.G0 = v1508
	F__ZSt9terminatev(m)
	mBase = m.M
	v1685 = m.ExcPending
	if v1685 != 0 {
		goto L388
	} else {
		goto L446
	}
L445:
	;
	v1679 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	goto L443
L446:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L447:
	;
	if v1676 == int32(0) {
		goto L448
	} else {
		goto L449
	}
L448:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(0))
	mBase = m.M
	v1724 = m.ExcPending
	if v1724 != 0 {
		goto L388
	} else {
		goto L455
	}
L449:
	;
	v1691 = int32(0)
	v1692 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v1692&int32(1073741824) == v1691 {
		goto L448
	} else {
		goto L450
	}
L450:
	;
	v1698 = base.I64_extend_i32_u(v1676)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554632, 0, 8))) = v1698
	v1700 = int32(27554536)
	v1702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554536, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554536, 0, 8))) = v1702 + int64(1)
	v1707 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554640, 0, 8)))
	if v1707 < v1698 {
		goto L451
	} else {
		goto L452
	}
L451:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554640, 0, 8))) = v1698
	goto L453
L452:
	;
	goto L453
L453:
	;
	v1711 = int32(27554440)
	v1713 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554440, 0, 8)))
	v1714 = v1713 + v1698
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554440, 0, 8))) = v1714
	v1717 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554448, 0, 8)))
	if v1714 <= v1717 {
		goto L448
	} else {
		goto L454
	}
L454:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554448, 0, 8))) = v1714
	goto L448
L455:
	;
	F__Z21fil_flush_file_spacesv(m)
	mBase = m.M
	v1726 = m.ExcPending
	if v1726 != 0 {
		goto L388
	} else {
		goto L456
	}
L456:
	;
	F__Z22binlog_write_up_to_nowv(m)
	mBase = m.M
	v1728 = m.ExcPending
	if v1728 != 0 {
		goto L388
	} else {
		goto L457
	}
L457:
	;
	goto L458
L458:
	;
	v1729 = int32(27744040)
	v1732 = F___pthread_rwlock_trywrlock(m, v1729)
	mBase = m.M
	if v1732 != int32(10) {
		goto L462
	} else {
		goto L463
	}
L459:
	;
	v1802 = int32(0)
	v1803 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v1806 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v1808 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1811 = v1806&int64(8589934591) + v1803
	v1813 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v1814 = m.ExcPending
	if v1814 != 0 {
		goto L388
	} else {
		goto L486
	}
L461:
	;
	goto L459
L462:
	;
	goto L461
L463:
	;
	v1737 = int32(-100)
	goto L464
L464:
	;
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1739 == int32(0) {
		goto L466
	} else {
		goto L467
	}
L465:
	;
	v1752 = F___pthread_rwlock_trywrlock(m, v1729)
	mBase = m.M
	if v1752 != int32(10) {
		goto L462
	} else {
		goto L472
	}
L466:
	;
	goto L465
L467:
	;
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1742 != 0 {
		goto L466
	} else {
		goto L468
	}
L468:
	;
	v1743 = base.AtomicFence(m)
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1744 == int32(0) {
		goto L466
	} else {
		goto L469
	}
L469:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1747 != 0 {
		goto L466
	} else {
		goto L470
	}
L470:
	;
	v1748 = base.AtomicFence(m)
	v1750 = v1737 + int32(2)
	if v1750 != 0 {
		v1737 = v1750
		goto L464
	} else {
		goto L471
	}
L471:
	;
	goto L466
L472:
	;
	goto L473
L473:
	;
	v1758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1758 == int32(0) {
		goto L475
	} else {
		goto L476
	}
L474:
	;
	goto L462
L475:
	;
	v1792 = F___pthread_rwlock_trywrlock(m, v1729)
	mBase = m.M
	if v1792 == int32(10) {
		goto L473
	} else {
		goto L485
	}
L476:
	;
	goto L477
L477:
	;
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1768 = base.AtomicRmwCmpxchg32(m, v1729, int32(4), v1764, v1764+int32(1))
	if v1764 != v1768 {
		goto L477
	} else {
		goto L479
	}
L478:
	;
	v1771 = v1758 | int32(-2147483648)
	v1773 = base.AtomicRmwCmpxchg32(m, v1729, int32(0), v1758, v1771)
	v1774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v1775 = F___timedwait(m, v1729, v1771)
	mBase = m.M
	goto L480
L479:
	;
	goto L478
L480:
	;
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1783 = base.AtomicRmwCmpxchg32(m, v1729, int32(4), v1779, v1779-int32(1))
	if v1779 != v1783 {
		goto L480
	} else {
		goto L482
	}
L481:
	;
	if v1775 == int32(0) {
		goto L475
	} else {
		goto L483
	}
L482:
	;
	goto L481
L483:
	;
	if v1775 != int32(27) {
		goto L462
	} else {
		goto L484
	}
L484:
	;
	goto L475
L485:
	;
	goto L474
L486:
	;
	v1817 = base.AtomicLoad32_8u(m, int32(18737182), int32(0))
	if v1817 != 0 {
		v1916 = v1813
		goto L487
	} else {
		goto L488
	}
L487:
	;
	if v1916 == int64(0) {
		goto L529
	} else {
		goto L530
	}
L488:
	;
	if v1813 == int64(0) {
		goto L489
	} else {
		goto L490
	}
L489:
	;
	v1820 = v1811
	goto L491
L490:
	;
	v1820 = v1813
	goto L491
L491:
	;
	v1822 = int32(0)
	v1823 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v1827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	if v1827 < v1822 {
		goto L492
	} else {
		goto L493
	}
L492:
	;
	v1830 = int64(8)
	goto L494
L493:
	;
	v1830 = int64(0)
	goto L494
L494:
	;
	if base.Ui64(v1820) <= base.Ui64(v1823+v1830+int64(16)) {
		v1916 = v1813
		goto L487
	} else {
		goto L495
	}
L495:
	;
	v1836 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	F__ZL18log_checkpoint_lowyy(m, v1820, v1811)
	mBase = m.M
	v1838 = m.ExcPending
	if v1838 != 0 {
		goto L388
	} else {
		goto L496
	}
L496:
	;
	goto L497
L497:
	;
	v1839 = int32(27744040)
	v1842 = F___pthread_rwlock_trywrlock(m, v1839)
	mBase = m.M
	if v1842 != int32(10) {
		goto L501
	} else {
		goto L502
	}
L498:
	;
	v1912 = F___pthread_mutex_lock(m, int32(18740352))
	mBase = m.M
	v1914 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v1915 = m.ExcPending
	if v1915 != 0 {
		goto L388
	} else {
		goto L525
	}
L500:
	;
	goto L498
L501:
	;
	goto L500
L502:
	;
	v1847 = int32(-100)
	goto L503
L503:
	;
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1849 == int32(0) {
		goto L505
	} else {
		goto L506
	}
L504:
	;
	v1862 = F___pthread_rwlock_trywrlock(m, v1839)
	mBase = m.M
	if v1862 != int32(10) {
		goto L501
	} else {
		goto L511
	}
L505:
	;
	goto L504
L506:
	;
	v1852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1852 != 0 {
		goto L505
	} else {
		goto L507
	}
L507:
	;
	v1853 = base.AtomicFence(m)
	v1854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1854 == int32(0) {
		goto L505
	} else {
		goto L508
	}
L508:
	;
	v1857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1857 != 0 {
		goto L505
	} else {
		goto L509
	}
L509:
	;
	v1858 = base.AtomicFence(m)
	v1860 = v1847 + int32(2)
	if v1860 != 0 {
		v1847 = v1860
		goto L503
	} else {
		goto L510
	}
L510:
	;
	goto L505
L511:
	;
	goto L512
L512:
	;
	v1868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1868 == int32(0) {
		goto L514
	} else {
		goto L515
	}
L513:
	;
	goto L501
L514:
	;
	v1902 = F___pthread_rwlock_trywrlock(m, v1839)
	mBase = m.M
	if v1902 == int32(10) {
		goto L512
	} else {
		goto L524
	}
L515:
	;
	goto L516
L516:
	;
	v1874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1878 = base.AtomicRmwCmpxchg32(m, v1839, int32(4), v1874, v1874+int32(1))
	if v1874 != v1878 {
		goto L516
	} else {
		goto L518
	}
L517:
	;
	v1881 = v1868 | int32(-2147483648)
	v1883 = base.AtomicRmwCmpxchg32(m, v1839, int32(0), v1868, v1881)
	v1884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v1885 = F___timedwait(m, v1839, v1881)
	mBase = m.M
	goto L519
L518:
	;
	goto L517
L519:
	;
	v1889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1893 = base.AtomicRmwCmpxchg32(m, v1839, int32(4), v1889, v1889-int32(1))
	if v1889 != v1893 {
		goto L519
	} else {
		goto L521
	}
L520:
	;
	if v1885 == int32(0) {
		goto L514
	} else {
		goto L522
	}
L521:
	;
	goto L520
L522:
	;
	if v1885 != int32(27) {
		goto L501
	} else {
		goto L523
	}
L523:
	;
	goto L514
L524:
	;
	goto L513
L525:
	;
	v1916 = v1914
	goto L487
L526:
	;
	goto L539
L527:
	;
	v1968 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8))), uint64(v1968))
	goto L526
L528:
	;
	v1966 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8)))))
	goto L527
L529:
	;
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v1921 < int32(2) {
		goto L528
	} else {
		goto L532
	}
L530:
	;
	goto L531
L531:
	;
	v1952 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8)))))
	if base.Ui64(v1952) <= base.Ui64(v1916) {
		goto L527
	} else {
		goto L537
	}
L532:
	;
	v1925 = int32(0)
	v1926 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v1929 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v1935 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v1939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	if v1939 < v1925 {
		goto L533
	} else {
		goto L534
	}
L533:
	;
	v1942 = int64(8)
	goto L535
L534:
	;
	v1942 = int64(0)
	goto L535
L535:
	;
	if v1926+v1929&int64(8589934591) == v1935+v1942+int64(16) {
		goto L528
	} else {
		goto L536
	}
L536:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616744), int32(0), 8))), uint64(v1811))
	goto L531
L537:
	;
	v1956 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616752), int32(0), 8)))))
	if base.Ui64(v1916) <= base.Ui64(v1956-int64(1)) {
		goto L526
	} else {
		goto L538
	}
L538:
	;
	v1963 = base.AtomicRmwCmpxchg64(m, int32(0), int32(27616752), v1956, int64(0))
	goto L526
L539:
	;
	v1972 = int32(27744040)
	goto L543
L540:
	;
	v2008 = int32(18740520)
	v2010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 0, 4)))
	if v2010 == int32(0) {
		goto L556
	} else {
		goto L557
	}
L542:
	;
	goto L540
L543:
	;
	v1982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v1984 = int32(1)
	v1988 = v1983 & int32(2147483647)
	if v1988 != v1984 {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	if v1995 != 0 {
		goto L552
	} else {
		goto L553
	}
L545:
	;
	v1991 = v1983 - v1984
	goto L547
L546:
	;
	v1991 = int32(0)
	goto L547
L547:
	;
	if v1988 != int32(2147483647) {
		goto L548
	} else {
		goto L549
	}
L548:
	;
	v1995 = v1991
	goto L550
L549:
	;
	v1995 = int32(0)
	goto L550
L550:
	;
	v1997 = base.AtomicRmwCmpxchg32(m, v1972, int32(0), v1983, v1995)
	if v1997 != v1983 {
		goto L543
	} else {
		goto L551
	}
L551:
	;
	goto L544
L552:
	;
	goto L542
L553:
	;
	v1999 = int32(0)
	if base.B2i32(v1982 == v1999)&base.B2i32(v1999 <= v1983) != 0 {
		goto L552
	} else {
		goto L554
	}
L554:
	;
	F___wasilibc_futex_wake_wasix(m, v1972, v1988)
	mBase = m.M
	goto L552
L555:
	;
	v2035 = F___pthread_mutex_unlock(m, int32(18740352))
	mBase = m.M
	goto L387
L556:
	;
	v2014 = F___private_cond_signal(m, v2008, int32(-1))
	mBase = m.M
	goto L555
L557:
	;
	goto L558
L558:
	;
	v2015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740520, 12, 4)))
	if v2015 != 0 {
		goto L559
	} else {
		goto L560
	}
L559:
	;
	v2017 = int32(18740528)
	goto L562
L560:
	;
	goto L561
L561:
	;
	goto L555
L562:
	;
	v2020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740528, 0, 4)))
	v2024 = base.AtomicRmwCmpxchg32(m, v2017, int32(0), v2020, v2020+int32(1))
	if v2020 != v2024 {
		goto L562
	} else {
		goto L564
	}
L563:
	;
	F___wasilibc_futex_wake_wasix(m, v2017, int32(2147483647))
	mBase = m.M
	goto L561
L564:
	;
	goto L563
L565:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L566:
	;
	v2070 = int64(1000000000)
	v2071 = (v2058*int64(1000000)+v2066)*int64(1000) + v2070
	v2073 = base.I64_div_u_s(v2071, v2070)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1497)), 8, 8))) = v2073
	v2077 = v2071 - v2073*v2070
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1497)), 16, 4))) = uint32(v2077)
	v60 = v1497
	v67 = v1504
	goto L6
L567:
	;
	return
L568:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL22innodb_sys_fields_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12612)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18751232)
	return int32(0)
}
func F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v60 int64
	_ = v60
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v117 int32
	_ = v117
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v167 int64
	_ = v167
	var v169 int32
	_ = v169
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 float64
	_ = v194
	var v195 int32
	_ = v195
	var v196 float64
	_ = v196
	var v198 float64
	_ = v198
	var v199 float64
	_ = v199
	var v201 float64
	_ = v201
	var v202 float64
	_ = v202
	var v204 float64
	_ = v204
	var v205 float64
	_ = v205
	var v209 int64
	_ = v209
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 float64
	_ = v245
	var v248 int32
	_ = v248
	var v249 float64
	_ = v249
	var v252 float64
	_ = v252
	var v253 float64
	_ = v253
	var v256 float64
	_ = v256
	var v257 float64
	_ = v257
	var v260 float64
	_ = v260
	var v261 float64
	_ = v261
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v287 int64
	_ = v287
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if l0&int32(256) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v280 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, int32(16872520), l0, v12, v278, int32(0), l2, l3, l5)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L72
	} else {
		goto L73
	}
L3:
	;
	if l0&int32(24576) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if l0&int32(8192) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v23 = int32(168)
	goto L6
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(27585344))), 4, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 27585344, 4)))
	v35 = base.I32_rem_u_s(base.I32_wrap_i64(v12)+base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64)))*int32(1048577), v34)
	v36 = int32(2)
	v40 = base.I32_div_u_s(v35, int32(15))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v35<<(uint(v36)%32)+v40<<(uint(v36)%32)+int32(4))), 0, 4)))
	if v46 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v22 = int32(176)
	goto L9
L8:
	;
	v22 = int32(184)
	goto L9
L9:
	;
	v23 = v22
	goto L6
L10:
	;
	v117 = int32(0)
	if l0&int32(24576) != 0 {
		goto L30
	} else {
		goto L31
	}
L11:
	;
	v55 = v46
	goto L12
L12:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 8)))
	if v12 == v60 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L10
L14:
	;
	v68 = v55
	goto L17
L15:
	;
	goto L16
L16:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	if v105 != 0 {
		v55 = v105
		goto L12
	} else {
		goto L28
	}
L17:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 56, 4)))
	if v73&int32(256) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 40, 8)))
	v95 = v68
	goto L24
L20:
	;
	if v73&int32(24576) == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 48, 4)))
	if v82 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 64, 1))))
	if v85&int32(1) != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
	if v100 == int32(0) {
		goto L10
	} else {
		goto L26
	}
L25:
	;
	v68 = v100
	goto L17
L26:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 40, 8)))
	if v88 != v103 {
		v95 = v100
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	goto L13
L29:
	;
	if v234 == int32(0) {
		goto L2
	} else {
		goto L60
	}
L30:
	;
	if l0&int32(8192) != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v131 = int32(168)
	goto L32
L32:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(27585344))), 4, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 27585344, 4)))
	v143 = base.I32_rem_u_s(base.I32_wrap_i64(v12)+base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64)))*int32(1048577), v142)
	v144 = int32(2)
	v148 = base.I32_div_u_s(v143, int32(15))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v143<<(uint(v144)%32)+v148<<(uint(v144)%32)+int32(4))), 0, 4)))
	if v154 == int32(0) {
		v234 = v117
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v130 = int32(176)
	goto L35
L34:
	;
	v130 = int32(184)
	goto L35
L35:
	;
	v131 = v130
	goto L32
L36:
	;
	goto L29
L37:
	;
	v161 = v154
	goto L38
L38:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 40, 8)))
	if v12 != v167 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v178 = v161
	goto L44
L40:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4)))
	if v169 != 0 {
		v161 = v169
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	v234 = v117
	goto L36
L44:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	if v184 != l3 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v234 = v178
	goto L36
L46:
	;
	goto L45
L47:
	;
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 40, 8)))
	v214 = v178
	goto L56
L48:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 56, 4)))
	if v186 != l0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	if l0&int32(16384) != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178+int32(72))), 0, 2))))
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(4))), 0, 2))))
	if v190 != v191 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v194 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 8)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 68, 4)))
	v196 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 8)))
	if base.F64_ne(v194, v196) != 0 {
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v198 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 8, 8)))
	v199 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 8)))
	if base.F64_ne(v198, v199) != 0 {
		goto L47
	} else {
		goto L53
	}
L53:
	;
	v201 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 8)))
	v202 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 8)))
	if base.F64_ne(v201, v202) != 0 {
		goto L47
	} else {
		goto L54
	}
L54:
	;
	v204 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 24, 8)))
	v205 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 24, 8)))
	if base.F64_eq(v204, v205) != 0 {
		goto L46
	} else {
		goto L55
	}
L55:
	;
	goto L47
L56:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	if v220 == int32(0) {
		v234 = v117
		goto L36
	} else {
		goto L58
	}
L57:
	;
	v178 = v220
	goto L44
L58:
	;
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 40, 8)))
	if v209 != v223 {
		v214 = v220
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 57, 1))))
	if v239&int32(32) == int32(0) {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v245 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(68))), 0, 4)))
	v249 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 8)))
	if base.F64_lt(v245, v249) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 8))) = v245
	goto L64
L63:
	;
	goto L64
L64:
	;
	v252 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 8)))
	v253 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 8)))
	if base.F64_lt(v252, v253) != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 8))) = v252
	goto L67
L66:
	;
	goto L67
L67:
	;
	v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8)))
	v257 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 8)))
	if base.F64_gt(v256, v257) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 8))) = v256
	goto L70
L69:
	;
	goto L70
L70:
	;
	v260 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 24, 8)))
	v261 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 24, 8)))
	if base.F64_gt(v260, v261) == int32(0) {
		goto L1
	} else {
		goto L71
	}
L71:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 24, 8))) = v260
	return
L72:
	;
	return
L73:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 57, 1))))
	if v282&int32(32) == int32(0) {
		goto L1
	} else {
		goto L74
	}
L74:
	;
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 68, 8))) = v287
	goto L1
}
func F__ZL22my_xpath_parse_AndExprP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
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
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int64
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int64
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v146 int64
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int64
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int64
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v237 int32
	_ = v237
	var v239 int64
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int64
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(16)
	return v279
L2:
	;
	return int32(0)
L3:
	;
	if v17 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v279 = int32(0)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v24 = l0 + int32(20)
	v26 = l0 + int32(32)
	goto L7
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v40
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v44 == int32(33) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v279 = int32(0)
	goto L1
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v259
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v262 = F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st(m, l0)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L2
	} else {
		goto L69
	}
L10:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v246 != 0 {
		v279 = v74
		goto L1
	} else {
		goto L67
	}
L11:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v237
	v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v239
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v241, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L2
	} else {
		goto L66
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v72 = v44
	goto L14
L14:
	;
	v74 = int32(1)
	if v72 == int32(61) {
		goto L10
	} else {
		goto L23
	}
L15:
	;
	v279 = int32(1)
	goto L1
L16:
	;
	goto L17
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v49
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v57 == int32(61) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v60 == int32(0) {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v63
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v65
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v69
	v72 = base.I32_wrap_i64(v65)
	goto L14
L22:
	;
	goto L21
L23:
	;
	if v72 != int32(67) {
		v279 = v74
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L25
L25:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v93 != 0 {
		v279 = v74
		goto L1
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	v279 = int32(0)
	goto L1
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v94
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v96
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v98, v99)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v103 = F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L2
	} else {
		goto L30
	}
L29:
	;
	goto L26
L30:
	;
	if v103 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	goto L32
L32:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v120
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v124 == int32(33) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	goto L29
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v211
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v214 = F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st(m, l0)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L2
	} else {
		goto L62
	}
L35:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v201
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v203
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v205, v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L2
	} else {
		goto L61
	}
L36:
	;
	goto L49
L37:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v127 != 0 {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	v152 = v124
	goto L39
L39:
	;
	if v152 != int32(61) {
		goto L36
	} else {
		goto L46
	}
L40:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v128
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v130
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v132, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L2
	} else {
		goto L41
	}
L41:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v136 == int32(61) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v139 == int32(0) {
		goto L35
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v142
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v144
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v146
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v148
	v152 = base.I32_wrap_i64(v144)
	goto L39
L45:
	;
	goto L44
L46:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v155 != 0 {
		goto L36
	} else {
		goto L47
	}
L47:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v156
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v160, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L2
	} else {
		goto L48
	}
L48:
	;
	v211 = int32(61)
	goto L34
L49:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 20, 4)))
	v169 = F_alloc_root(m, v167, int32(176))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v169 != 0 {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L2
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v178 = F__ZL12nodeset2boolP11my_xpath_stP4Item(m, l0, v102)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L2
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v169
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v198 == int32(67) {
		goto L25
	} else {
		goto L60
	}
L57:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v181 = F__ZL12nodeset2boolP11my_xpath_stP4Item(m, l0, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	v183 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v169, v177, v178, v181)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L2
	} else {
		goto L59
	}
L59:
	;
	v185 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 168, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 128, 4))) = int32(16250380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4))) = int32(16249480)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 160, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 156, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 164, 4))) = v183 + int32(160)
	goto L56
L60:
	;
	v279 = v74
	goto L1
L61:
	;
	v211 = int32(33)
	goto L34
L62:
	;
	if v214 == int32(0) {
		goto L29
	} else {
		goto L63
	}
L63:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v219 = F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_(m, l0, v211, v119, v213, v218)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L2
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v219
	if v219 != 0 {
		goto L32
	} else {
		goto L65
	}
L65:
	;
	goto L33
L66:
	;
	v259 = int32(33)
	goto L9
L67:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v247
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8))) = v249
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v24, v251, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L2
	} else {
		goto L68
	}
L68:
	;
	v259 = int32(61)
	goto L9
L69:
	;
	if v262 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	v279 = int32(0)
	goto L1
L71:
	;
	goto L72
L72:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v270 = F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_(m, l0, v259, v39, v261, v269)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L2
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v270
	if v270 != 0 {
		goto L7
	} else {
		goto L74
	}
L74:
	;
	goto L8
}
