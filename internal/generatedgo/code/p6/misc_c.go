package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_casemap(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	if base.Ui32(int32(131071)) < base.Ui32(l0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	v12 = int32(255)
	v13 = l0 & v12
	v14 = int32(3)
	v15 = base.I32_div_u_s(v13, v14)
	v21 = int32(2)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((l0-v15*v14)&v12<<(uint(v21)%32))), 16489312, 4)))
	v24 = int32(8)
	v25 = int32(base.Ui32(l0) >> (uint(v24) % 32))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16490688, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26*int32(86)+v15)), 16490688, 1))))
	v35 = base.I32_rem_u_s(int32(base.Ui32(v23*v30)>>(uint(int32(11))%32)), int32(6))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16493360, 1))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v35+v36)<<(uint(v21)%32))), 16489328, 4)))
	v42 = v40 >> (uint(v24) % 32)
	v44 = v40 & v12
	if base.Ui32(v44) <= base.Ui32(int32(1)) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return v42&(int32(0)-(l1^v44)) + l0
L4:
	;
	goto L5
L5:
	;
	v54 = v42 & int32(255)
	if v54 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v61 = v54
	v62 = int32(base.Ui32(v42) >> (uint(int32(8)) % 32))
	goto L7
L7:
	;
	v68 = int32(1)
	v69 = int32(base.Ui32(v61) >> (uint(v68) % 32))
	v70 = v69 + v62
	v72 = v70 << (uint(v68) % 32)
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16490288, 1))))
	if v73 == v13 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L1
L9:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(16490288))), 1, 1))))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(2))%32))), 16489328, 4)))
	v82 = v80 & int32(255)
	if base.Ui32(v82) <= base.Ui32(int32(1)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v98 = base.B2i32(base.Ui32(v13) < base.Ui32(v73))
	if base.Ui32(v13) < base.Ui32(v73) {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	return (int32(0)-(l1^v82))&(v80>>(uint(int32(8))%32)) + l0
L13:
	;
	goto L14
L14:
	;
	if l1 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v95 = int32(-1)
	goto L17
L16:
	;
	v95 = int32(1)
	goto L17
L17:
	;
	return v95 + l0
L18:
	;
	v99 = v62
	goto L20
L19:
	;
	v99 = v70
	goto L20
L20:
	;
	if base.Ui32(v13) < base.Ui32(v73) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v101 = v69
	goto L23
L22:
	;
	v101 = v61 - v69
	goto L23
L23:
	;
	if v101 != 0 {
		v61 = v101
		v62 = v99
		goto L7
	} else {
		goto L24
	}
L24:
	;
	goto L8
}
func F_chk_index_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v138 int64
	_ = v138
	var v146 int64
	_ = v146
	var v152 int64
	_ = v152
	var v160 int64
	_ = v160
	var v170 int64
	_ = v170
	var v181 int64
	_ = v181
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v211 int64
	_ = v211
	var v215 int64
	_ = v215
	var v218 int64
	_ = v218
	var v222 int64
	_ = v222
	var v226 int64
	_ = v226
	var v230 int64
	_ = v230
	var v233 int64
	_ = v233
	var v237 int64
	_ = v237
	var v241 int64
	_ = v241
	var v244 int64
	_ = v244
	var v248 int64
	_ = v248
	var v251 int64
	_ = v251
	var v254 int64
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v283 int64
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v313 int32
	_ = v313
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v486 int32
	_ = v486
	var v487, v487__h uint64
	_, _ = v487, v487__h
	var v489, v489__h uint64
	_, _ = v489, v489__h
	var v495 int32
	_ = v495
	var v507 int32
	_ = v507
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v551 int64
	_ = v551
	var v558 int32
	_ = v558
	var v584 int32
	_ = v584
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int64
	_ = v615
	var v621 int32
	_ = v621
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v749 int32
	_ = v749
	var v750, v750__h uint64
	_, _ = v750, v750__h
	var v752, v752__h uint64
	_, _ = v752, v752__h
	var v758 int32
	_ = v758
	var v770 int32
	_ = v770
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v814 int64
	_ = v814
	var v821 int32
	_ = v821
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v983 int32
	_ = v983
	var v1001 int32
	_ = v1001
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1016 int64
	_ = v1016
	var v1017 int64
	_ = v1017
	var v1019 int64
	_ = v1019
	var v1021 int64
	_ = v1021
	var v1024 int64
	_ = v1024
	var v1026 int64
	_ = v1026
	var v1028 int64
	_ = v1028
	var v1030 int64
	_ = v1030
	var v1052 int64
	_ = v1052
	var v1061 int64
	_ = v1061
	var v1069 int64
	_ = v1069
	var v1075 int64
	_ = v1075
	var v1081 int64
	_ = v1081
	var v1091 int64
	_ = v1091
	var v1102 int64
	_ = v1102
	var v1114 int64
	_ = v1114
	var v1119 int32
	_ = v1119
	var v1125 int32
	_ = v1125
	var v1132 int64
	_ = v1132
	var v1133 int64
	_ = v1133
	var v1137 int64
	_ = v1137
	var v1141 int64
	_ = v1141
	var v1145 int64
	_ = v1145
	var v1146 int64
	_ = v1146
	var v1150 int64
	_ = v1150
	var v1154 int64
	_ = v1154
	var v1155 int64
	_ = v1155
	var v1160 int64
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int64
	_ = v1164
	var v1166 int64
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1204 int64
	_ = v1204
	var v1217 int32
	_ = v1217
	var v1219 int32
	_ = v1219
	var v1227 int32
	_ = v1227
	var v1228 int64
	_ = v1228
	var v1235 int32
	_ = v1235
	var v1236 int64
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1241 int32
	_ = v1241
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1252 int32
	_ = v1252
	var v1257 int32
	_ = v1257
	var v1260 int64
	_ = v1260
	var v1262 int64
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1266 int64
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1270 int32
	_ = v1270
	var v1271 int64
	_ = v1271
	var v1275 int64
	_ = v1275
	var v1285 int32
	_ = v1285
	var v1286 int32
	_ = v1286
	var v1287 int32
	_ = v1287
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1316 int32
	_ = v1316
	var v1320 int32
	_ = v1320
	var v1355 int32
	_ = v1355
	v9 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(1216)
	m.G0 = v28
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	if v30 == int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v28 + int32(1216)
	return v1355
L2:
	;
	v1355 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	v39 = v28 - (v34+int32(15))&int32(131056)
	m.G0 = v39
	v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v41 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 300, 4)))
	v48 = v47
	goto L7
L6:
	;
	v48 = v9
	goto L7
L7:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8)))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
	v56 = v51 | v41&int32(255)<<(uint(int32(8))%32)&int32(32512)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 8))) = v50 + base.I64_extend_i32_u(v56)
	v60 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8))) = v61 + int64(1)
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v60 + v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 172, 4))) = l4 + v48 + int32(2)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100828, 4)))
	if base.Ui32(v72) < base.Ui32(l7) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100828, 4))) = l7
	goto L10
L9:
	;
	goto L10
L10:
	;
	v75 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	if base.Ui32(v56) <= base.Ui32(v75) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v1355 = int32(1)
	goto L1
L12:
	;
	v77 = F_killed_ptr(m, l0)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v1314 = v28 + int32(144)
	v1316 = F_longlong10_to_str(m, l3, v1314, int32(-10))
	mBase = m.M
	goto L209
L15:
	;
	return int32(0)
L16:
	;
	if v77 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if v49&int32(1) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v85 = int32(131137)
	goto L20
L19:
	;
	v85 = int32(4)
	goto L20
L20:
	;
	v86 = l4 + v56
	v88 = l0 + int32(320)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8965744, 0, 4)))
	v108 = v9
	goto L21
L21:
	;
	if v108 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v1300 = v28 + int32(144)
	v1302 = F_longlong10_to_str(m, l3, v1300, int32(-10))
	mBase = m.M
	goto L207
L23:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	base.MemoryCopy(m, v120, v28+int32(176), v108)
	goto L25
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 4))) = v108
	if v48 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 172, 4)))
	v127 = v125 - v48
	switch v48 - int32(1) {
	case 0:
		goto L31
	case 1:
		goto L32
	case 2:
		goto L33
	case 3:
		goto L34
	case 4:
		goto L35
	case 5:
		goto L36
	case 6:
		goto L37
	default:
		v251 = int64(-1)
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 172, 4)))
	if base.Ui32(v257) < base.Ui32(v86) {
		goto L42
	} else {
		goto L43
	}
L29:
	;
	v255 = F_chk_index_down_1(m, l0, l1, l2, v254, v39, l5, l6, l7+int32(1))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L15
	} else {
		goto L38
	}
L30:
	;
	v254 = v251
	goto L29
L31:
	;
	v248 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v251 = v248 << (uint(int64(10)) % 64)
	goto L30
L32:
	;
	v241 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v244 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1, 1))))
	v254 = v241<<(uint(int64(18))%64) | v244<<(uint(int64(10))%64)
	goto L29
L33:
	;
	v230 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1, 1))))
	v233 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2, 1))))
	v237 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v254 = v230<<(uint(int64(18))%64) | v233<<(uint(int64(10))%64) | v237<<(uint(int64(26))%64)
	goto L29
L34:
	;
	v215 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2, 1))))
	v218 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 3, 1))))
	v222 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1, 1))))
	v226 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v254 = v215<<(uint(int64(18))%64) | v218<<(uint(int64(10))%64) | v222<<(uint(int64(26))%64) | v226<<(uint(int64(34))%64)
	goto L29
L35:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(1))), 0, 4)))
	v203 = int32(8)
	v211 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	v254 = base.I64_extend_i32_u(int32(base.Ui32((v197^base.I32_rotr(v197, int32(16)))&int32(-16711936))>>(uint(v203)%32))^base.I32_rotr(v197, v203))<<(uint(int64(10))%64) | v211<<(uint(int64(42))%64)
	goto L29
L36:
	;
	v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))))
	v170 = int64(8)
	v181 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(4))), 0, 2))))
	v254 = (v160<<(uint(int64(40))%64)&int64(280375465082880) | v160<<(uint(int64(24))%64)&int64(1095216660480) | (v160<<(uint(v170)%64)&int64(4278190080) | int64(base.Ui64(v160)>>(uint(v170)%64))&int64(16711680) | (v181<<(uint(v170)%64)&int64(65280) | int64(base.Ui64(v181<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L29
L37:
	;
	v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))))
	v138 = int64(16)
	v146 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 2))))
	v152 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 6, 1))))
	v254 = (v131<<(uint(int64(48))%64) | (v131<<(uint(int64(32))%64)&int64(280375465082880) | v131<<(uint(v138)%64)&int64(1095216660480)) | (v131&int64(4278190080) | v146<<(uint(v138)%64)&int64(16711680) | (v152 | v146&int64(65280)))) << (uint(int64(10)) % 64)
	goto L29
L38:
	;
	if v255 != 0 {
		goto L11
	} else {
		goto L39
	}
L39:
	;
	goto L28
L40:
	;
	goto L22
L41:
	;
	if base.Ui32(v86) < base.Ui32(v266) {
		goto L48
	} else {
		goto L49
	}
L42:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v48, v28+int32(172), v28+int32(176))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L15
	} else {
		goto L45
	}
L43:
	;
	v269 = v257
	goto L44
L44:
	;
	if v269 != v86 {
		goto L40
	} else {
		goto L47
	}
L45:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 172, 4)))
	if v264 != 0 {
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v269 = v266
	goto L44
L47:
	;
	v1355 = int32(0)
	goto L1
L48:
	;
	v274 = v28 + int32(144)
	v276 = F_longlong10_to_str(m, l3, v274, int32(-10))
	mBase = m.M
	goto L51
L49:
	;
	goto L50
L50:
	;
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v283 + int64(1)
	if v283 == int64(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = v274
	F_mi_check_print_error(m, l0, int32(8515527), v28+int32(32))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L15
	} else {
		goto L52
	}
L52:
	;
	goto L11
L53:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v322&int32(2) == int32(0) {
		goto L63
	} else {
		goto L64
	}
L54:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v295 = F_ha_key_cmp(m, v289, v290, v28+int32(176), v264, v85, v28+int32(136))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L15
	} else {
		goto L55
	}
L55:
	;
	if v295 < int32(0) {
		goto L53
	} else {
		goto L56
	}
L56:
	;
	v300 = v28 + int32(144)
	v302 = F_longlong10_to_str(m, l3, v300, int32(-10))
	mBase = m.M
	goto L57
L57:
	;
	if v295 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 112, 4))) = v300
	F_mi_check_print_error(m, l0, int32(8511265), v28+int32(112))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L15
	} else {
		goto L62
	}
L59:
	;
	v303 = int32(1)
	if v85&v303 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 4))) = v300
	F_mi_check_print_error(m, l0, int32(8511196), v28+int32(96))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L15
	} else {
		goto L61
	}
L61:
	;
	v1355 = v303
	goto L1
L62:
	;
	goto L11
L63:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 576, 4)))
	if v264 == v849 {
		v983 = int32(0)
		goto L151
	} else {
		goto L152
	}
L64:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101548, 4)))
	v328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	if v328 != int64(1) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	switch v327 {
	case 0:
		goto L70
	default:
		goto L68
	case 2:
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	if v327 != int32(2) {
		goto L63
	} else {
		goto L112
	}
L68:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4)))
	v614 = l0 + int32(48) + v611<<(uint(int32(3))%32)
	v615 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 8))) = v615 + int64(1)
	goto L63
L69:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v349 = F_ha_key_cmp(m, v341, v342, v28+int32(176), int32(2416), int32(65537), v28+int32(144))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L15
	} else {
		goto L72
	}
L70:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v339 = F_ha_key_cmp(m, v331, v332, v28+int32(176), int32(2416), int32(65537), v28+int32(136))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L15
	} else {
		goto L71
	}
L71:
	;
	goto L68
L72:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 4)))
	v352 = int32(24)
	v356 = v341 + v351*v352 - v352
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 148, 4)))
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 20, 1))))
	if v364 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4))) = v584
	goto L68
L74:
	;
	if v341 == v451 {
		goto L73
	} else {
		goto L101
	}
L75:
	;
	v365 = v356
	v366 = v357 + (v28 + int32(176))
	v367 = v364
	goto L78
L76:
	;
	v441 = v356
	goto L77
L77:
	;
	v451 = v441
	goto L74
L78:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(21))), 0, 1))))
	if v372 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v441 = v437
	goto L77
L80:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(16))), 0, 2))))
	v385 = v380 + v384
	switch v367 - int32(1) {
	case 0, 1, 18:
		goto L91
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto L88
	case 6:
		goto L89
	case 14, 15, 16, 17:
		goto L90
	default:
		v434 = v381
		goto L87
	}
L81:
	;
	v380 = v366
	v381 = v366
	goto L80
L82:
	;
	goto L83
L83:
	;
	v375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	if v375 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v451 = v365
	goto L74
L85:
	;
	goto L86
L86:
	;
	v379 = v366 + int32(1)
	v380 = v379
	v381 = v379
	goto L80
L87:
	;
	v437 = v365 + int32(24)
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(44))), 0, 1))))
	if v440 != 0 {
		v365 = v437
		v366 = v434
		v367 = v440
		goto L78
	} else {
		goto L100
	}
L88:
	;
	v434 = v385
	goto L87
L89:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(14))), 0, 1))))
	if v425&int32(1) == int32(0) {
		v434 = v385
		goto L87
	} else {
		goto L99
	}
L90:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	if v409 != int32(255) {
		goto L96
	} else {
		goto L97
	}
L91:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(14))), 0, 1))))
	if v390&int32(1) == int32(0) {
		v434 = v385
		goto L87
	} else {
		goto L92
	}
L92:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	if v395 != int32(255) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v405 = v395
	v406 = int32(1)
	goto L95
L94:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 2, 1))))
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 1, 1))))
	v405 = v399 | v400<<(uint(int32(8))%32)
	v406 = int32(3)
	goto L95
L95:
	;
	v434 = v380 + v406 + v405
	goto L87
L96:
	;
	v419 = v409
	v420 = int32(1)
	goto L98
L97:
	;
	v413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 2, 1))))
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 1, 1))))
	v419 = v413 | v414<<(uint(int32(8))%32)
	v420 = int32(3)
	goto L98
L98:
	;
	v434 = v380 + v420 + v419
	goto L87
L99:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	v434 = v380 + v430 + int32(1)
	goto L87
L100:
	;
	goto L79
L101:
	;
	v456 = base.I32_div_s(v451-v341, int32(24))
	if base.Ui32(int32(2)) <= base.Ui32(v456) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v460 = v456 & int32(-2)
	v468 = v460
	v469 = v88
	goto L105
L103:
	;
	v507 = int32(0)
	goto L104
L104:
	;
	v533 = v456 - v507
	v534 = v88 + v507<<(uint(int32(3))%32)
	goto L109
L105:
	;
	v486 = int32(0)
	base.Simd_p_fx101(m, v469, 0x1, 0x1)
	v495 = v468 - int32(2)
	if v495 != 0 {
		v468 = v495
		v469 = v469 + int32(16)
		goto L105
	} else {
		goto L107
	}
L106:
	;
	if v460 == v456 {
		goto L73
	} else {
		goto L108
	}
L107:
	;
	goto L106
L108:
	;
	v507 = v460
	goto L104
L109:
	;
	v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 8))) = v551 + int64(1)
	v558 = v533 - int32(1)
	if v558 != 0 {
		v533 = v558
		v534 = v534 + int32(8)
		goto L109
	} else {
		goto L111
	}
L110:
	;
	goto L73
L111:
	;
	goto L110
L112:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 20, 1))))
	if v627 != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	if v714 == v621 {
		goto L63
	} else {
		goto L140
	}
L114:
	;
	v628 = v621
	v629 = v28 + int32(176)
	v630 = v627
	goto L117
L115:
	;
	v704 = v621
	goto L116
L116:
	;
	v714 = v704
	goto L113
L117:
	;
	v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(21))), 0, 1))))
	if v635 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	v704 = v700
	goto L116
L119:
	;
	v647 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(16))), 0, 2))))
	v648 = v643 + v647
	switch v630 - int32(1) {
	case 0, 1, 18:
		goto L130
	case 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13:
		goto L127
	case 6:
		goto L128
	case 14, 15, 16, 17:
		goto L129
	default:
		v697 = v644
		goto L126
	}
L120:
	;
	v643 = v629
	v644 = v629
	goto L119
L121:
	;
	goto L122
L122:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 1))))
	if v638 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v714 = v628
	goto L113
L124:
	;
	goto L125
L125:
	;
	v642 = v629 + int32(1)
	v643 = v642
	v644 = v642
	goto L119
L126:
	;
	v700 = v628 + int32(24)
	v703 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(44))), 0, 1))))
	if v703 != 0 {
		v628 = v700
		v629 = v697
		v630 = v703
		goto L117
	} else {
		goto L139
	}
L127:
	;
	v697 = v648
	goto L126
L128:
	;
	v688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(14))), 0, 1))))
	if v688&int32(1) == int32(0) {
		v697 = v648
		goto L126
	} else {
		goto L138
	}
L129:
	;
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 1))))
	if v672 != int32(255) {
		goto L135
	} else {
		goto L136
	}
L130:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628+int32(14))), 0, 1))))
	if v653&int32(1) == int32(0) {
		v697 = v648
		goto L126
	} else {
		goto L131
	}
L131:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 1))))
	if v658 != int32(255) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v668 = v658
	v669 = int32(1)
	goto L134
L133:
	;
	v662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 2, 1))))
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 1, 1))))
	v668 = v662 | v663<<(uint(int32(8))%32)
	v669 = int32(3)
	goto L134
L134:
	;
	v697 = v643 + v669 + v668
	goto L126
L135:
	;
	v682 = v672
	v683 = int32(1)
	goto L137
L136:
	;
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 2, 1))))
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 1, 1))))
	v682 = v676 | v677<<(uint(int32(8))%32)
	v683 = int32(3)
	goto L137
L137:
	;
	v697 = v643 + v683 + v682
	goto L126
L138:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 1))))
	v697 = v643 + v693 + int32(1)
	goto L126
L139:
	;
	goto L118
L140:
	;
	v719 = base.I32_div_s(v714-v621, int32(24))
	if base.Ui32(int32(2)) <= base.Ui32(v719) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v723 = v719 & int32(-2)
	v731 = v723
	v732 = v88
	goto L144
L142:
	;
	v770 = int32(0)
	goto L143
L143:
	;
	v796 = v719 - v770
	v797 = v88 + v770<<(uint(int32(3))%32)
	goto L148
L144:
	;
	v749 = int32(0)
	base.Simd_p_fx101(m, v732, 0x1, 0x1)
	v758 = v731 - int32(2)
	if v758 != 0 {
		v731 = v758
		v732 = v732 + int32(16)
		goto L144
	} else {
		goto L146
	}
L145:
	;
	if v723 == v719 {
		goto L63
	} else {
		goto L147
	}
L146:
	;
	goto L145
L147:
	;
	v770 = v723
	goto L143
L148:
	;
	v814 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 8))) = v814 + int64(1)
	v821 = v796 - int32(1)
	if v821 != 0 {
		v796 = v821
		v797 = v797 + int32(8)
		goto L148
	} else {
		goto L150
	}
L149:
	;
	goto L63
L150:
	;
	goto L149
L151:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v1001 + v983
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 576, 4)))
	v1013 = v28 + int32(176) + v264 - (int32(0) + v1011)
	switch v1011 - int32(2) {
	case 0:
		goto L166
	case 1:
		goto L167
	case 2:
		goto L168
	case 3:
		goto L169
	case 4:
		goto L170
	case 5:
		goto L171
	case 6:
		goto L172
	default:
		v1160 = int64(0)
		goto L165
	}
L152:
	;
	v851 = v264 - v849
	v853 = v851 & int32(3)
	if base.Ui32(int32(-4)) < base.Ui32(v849-v264) {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v950 = v925
	v951 = v926
	v953 = v853
	goto L161
L154:
	;
	v925 = int32(0)
	v926 = v28 + int32(176)
	goto L153
L155:
	;
	goto L156
L156:
	;
	v872 = int32(0)
	v873 = v28 + int32(176)
	v877 = v851 & int32(-4)
	goto L157
L157:
	;
	v892 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(3))), 0, 1))))
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+int32(2))), 0, 1))))
	v896 = int32(1)
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+v896)), 0, 1))))
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 0, 1))))
	v911 = v892 + base.I32_rotl(v895+base.I32_rotl(v898+base.I32_rotl(v899+base.I32_rotl(v872, v896), v896), v896), v896)
	v912 = int32(4)
	v913 = v873 + v912
	v915 = v877 - v912
	if v915 != 0 {
		v872 = v911
		v873 = v913
		v877 = v915
		goto L157
	} else {
		goto L159
	}
L158:
	;
	if v853 == int32(0) {
		v983 = v911
		goto L151
	} else {
		goto L160
	}
L159:
	;
	goto L158
L160:
	;
	v925 = v911
	v926 = v913
	goto L153
L161:
	;
	v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 0, 1))))
	v969 = int32(1)
	v971 = v968 + base.I32_rotl(v950, v969)
	v975 = v953 - v969
	if v975 != 0 {
		v950 = v971
		v951 = v951 + v969
		v953 = v975
		goto L161
	} else {
		goto L163
	}
L162:
	;
	v983 = v971
	goto L151
L163:
	;
	goto L162
L164:
	;
	v1167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	if v1167 != int32(4) {
		goto L177
	} else {
		goto L178
	}
L165:
	;
	v1161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 560, 1))))
	if v1161&int32(5) != 0 {
		goto L173
	} else {
		goto L174
	}
L166:
	;
	v1154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 1, 1))))
	v1155 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 1))))
	v1160 = v1154 | v1155<<(uint(int64(8))%64)
	goto L165
L167:
	;
	v1145 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 2, 1))))
	v1146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 1, 1))))
	v1150 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 1))))
	v1160 = v1145 | v1146<<(uint(int64(8))%64) | v1150<<(uint(int64(16))%64)
	goto L165
L168:
	;
	v1132 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 3, 1))))
	v1133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 2, 1))))
	v1137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 1, 1))))
	v1141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 1))))
	v1160 = v1132 | v1133<<(uint(int64(8))%64) | v1137<<(uint(int64(16))%64) | v1141<<(uint(int64(24))%64)
	goto L165
L169:
	;
	v1114 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 1))))
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013+int32(1))), 0, 4)))
	v1125 = int32(8)
	v1160 = v1114<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v1119^base.I32_rotr(v1119, int32(16)))&int32(-16711936))>>(uint(v1125)%32))^base.I32_rotr(v1119, v1125))
	goto L165
L170:
	;
	v1081 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 4))))
	v1091 = int64(8)
	v1102 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013+int32(4))), 0, 2))))
	v1160 = v1081<<(uint(int64(40))%64)&int64(280375465082880) | v1081<<(uint(int64(24))%64)&int64(1095216660480) | (v1081<<(uint(v1091)%64)&int64(4278190080) | int64(base.Ui64(v1081)>>(uint(v1091)%64))&int64(16711680) | (v1102<<(uint(v1091)%64)&int64(65280) | int64(base.Ui64(v1102<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L165
L171:
	;
	v1052 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 4))))
	v1061 = int64(16)
	v1069 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 4, 2))))
	v1075 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 6, 1))))
	v1160 = v1052<<(uint(int64(48))%64)&int64(71776119061217280) | (v1052<<(uint(int64(32))%64)&int64(280375465082880) | v1052<<(uint(v1061)%64)&int64(1095216660480)) | (v1052&int64(4278190080) | v1069<<(uint(v1061)%64)&int64(16711680) | (v1075 | v1069&int64(65280)))
	goto L165
L172:
	;
	v1016 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1013)), 0, 8)))
	v1017 = int64(56)
	v1019 = int64(65280)
	v1021 = int64(40)
	v1024 = int64(16711680)
	v1026 = int64(24)
	v1028 = int64(4278190080)
	v1030 = int64(8)
	v1160 = v1016<<(uint(v1017)%64) | v1016&v1019<<(uint(v1021)%64) | (v1016&v1024<<(uint(v1026)%64) | v1016&v1028<<(uint(v1030)%64)) | (int64(base.Ui64(v1016)>>(uint(v1030)%64))&v1028 | int64(base.Ui64(v1016)>>(uint(v1026)%64))&v1024 | (int64(base.Ui64(v1016)>>(uint(v1021)%64))&v1019 | int64(base.Ui64(v1016)>>(uint(v1017)%64))))
	goto L165
L173:
	;
	v1166 = v1160
	goto L175
L174:
	;
	v1164 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 272, 4))))
	v1166 = v1160 * v1164
	goto L175
L175:
	;
	goto L164
L176:
	;
	v1295 = F_killed_ptr(m, l0)
	mBase = m.M
	v1296 = m.ExcPending
	if v1296 != 0 {
		goto L15
	} else {
		goto L205
	}
L177:
	;
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 40, 8)))
	if base.Ui64(v1236) <= base.Ui64(v1166) {
		goto L191
	} else {
		goto L192
	}
L178:
	;
	v1170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 176, 1))))
	if v1170 != int32(255) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v1185 = v1182 + (v28 + int32(176))
	v1186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 0, 1))))
	v1188 = v1186 << (uint(int32(24)) % 32)
	if int32(0) <= v1188 {
		goto L177
	} else {
		goto L183
	}
L180:
	;
	v1182 = v1170 + int32(1)
	goto L179
L181:
	;
	goto L182
L182:
	;
	v1175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 178, 1))))
	v1176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 177, 1))))
	v1182 = v1175 | v1176<<(uint(int32(8))%32) + int32(3)
	goto L179
L183:
	;
	v1191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 1, 1))))
	v1192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 2, 1))))
	v1193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 3, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 8))) = int64(0)
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v1202 = F_chk_index_down_1(m, l0, l1, v1196+int32(352), v1166, v39, v28+int32(128), l6, int32(1))
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L15
	} else {
		goto L184
	}
L184:
	;
	if v1202 != 0 {
		goto L11
	} else {
		goto L185
	}
L185:
	;
	v1204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 8)))
	if v1204 != int64(0)-base.I64_extend_i32_s(v1192<<(uint(int32(8))%32)|v1193|v1191<<(uint(int32(16))%32)|v1188) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v1217 = v28 + int32(144)
	v1219 = F_longlong10_to_str(m, l3, v1217, int32(-10))
	mBase = m.M
	goto L189
L187:
	;
	goto L188
L188:
	;
	v1228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v1204 + v1228 - int64(1)
	goto L176
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 4))) = v257 - l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4))) = v1217
	F_mi_check_print_error(m, l0, int32(8429793), v28+int32(48))
	mBase = m.M
	v1227 = m.ExcPending
	if v1227 != 0 {
		goto L15
	} else {
		goto L190
	}
L190:
	;
	goto L11
L191:
	;
	v1239 = v28 + int32(144)
	v1241 = F_longlong10_to_str(m, l3, v1239, int32(-10))
	mBase = m.M
	goto L194
L192:
	;
	goto L193
L193:
	;
	v1248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v1248 + base.I32_wrap_i64(v1166)
	v1252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2811, 1))))
	if v1252&int32(128) == int32(0) {
		goto L176
	} else {
		goto L196
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v1239
	F_mi_check_print_error(m, l0, int32(8638873), v28+int32(80))
	mBase = m.M
	v1247 = m.ExcPending
	if v1247 != 0 {
		goto L15
	} else {
		goto L195
	}
L195:
	;
	goto L11
L196:
	;
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100816, 4)))
	if v1257 == int32(0) {
		goto L176
	} else {
		goto L197
	}
L197:
	;
	v1260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v1262 = base.I64_rem_u_s(v1260, int64(100000))
	if v1262 != int64(0) {
		goto L176
	} else {
		goto L198
	}
L198:
	;
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v1266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1265)), 0, 8)))
	v1268 = v28 + int32(144)
	v1270 = F_longlong10_to_str(m, v1260, v1268, int32(-10))
	mBase = m.M
	goto L199
L199:
	;
	v1271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4))) = v1268
	if base.Ui64(v1271) < base.Ui64(v1266) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1275 = v1266
	goto L202
L201:
	;
	v1275 = v1271
	goto L202
L202:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8))) = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v1271), base.F64_convert_i64_u(v1275)), float64(100))
	F_printf(m, int32(8931094), v28-int32(-64))
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L15
	} else {
		goto L203
	}
L203:
	;
	v1286 = F_fflush(m, v94)
	mBase = m.M
	v1287 = m.ExcPending
	if v1287 != 0 {
		goto L15
	} else {
		goto L204
	}
L204:
	;
	goto L176
L205:
	;
	if v1295 == int32(0) {
		v108 = v264
		goto L21
	} else {
		goto L206
	}
L206:
	;
	v1355 = int32(1)
	goto L1
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v1300
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v56
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v1305 - l4
	F_mi_check_print_error(m, l0, int32(8697890), v28+int32(16))
	mBase = m.M
	v1312 = m.ExcPending
	if v1312 != 0 {
		goto L15
	} else {
		goto L208
	}
L208:
	;
	goto L11
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v1314
	F_mi_check_print_error(m, l0, int32(8515500), v28)
	mBase = m.M
	v1320 = m.ExcPending
	if v1320 != 0 {
		goto L15
	} else {
		goto L210
	}
L210:
	;
	goto L11
}
func F_chk_index_down_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v141 int32
	_ = v141
	v15 = m.G0
	v17 = v15 - int32(192)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
	v21 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	if base.Ui64(v20) < base.Ui64(l3+v21) {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1396, 4)))
		v28 = F_my_seek(m, v24, int64(0), int32(2), int32(2048))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v33 = v17 + int32(144)
			v35 = F_longlong10_to_str(m, l3, v33, int32(-10))
			mBase = m.M
			v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
			v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
			v39 = v17 + int32(112)
			v41 = F_longlong10_to_str(m, v37, v39, int32(-10))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v39
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 48, 4))) = v33
			F__ma_check_print_error(m, l0, int32(8514602), v17+int32(48))
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				v50 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
				if base.Ui64(v28) < base.Ui64(l3+v50) {
					v141 = int32(1)
					m.G0 = v17 + int32(192)
					return v141
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = v28 & (int64(0) - v50)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v62 = v57
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1464, 4)))
					if l3&base.I64_extend_i32_u(v63-int32(1)) != int64(0) {
						v71 = v17 + int32(144)
						v73 = F_longlong10_to_str(m, l3, v71, int32(-10))
						mBase = m.M
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1464, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v75
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v71
						F__ma_check_print_error(m, l0, int32(8431670), v17+int32(32))
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							v141 = int32(1)
							m.G0 = v17 + int32(192)
							return v141
						}
					} else {
						v83 = int32(0)
						v87 = F__ma_fetch_keypage(m, v17-int32(-64), l1, l2, l3, v83, l4)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							return int32(0)
						} else {
							if v87 != 0 {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(1464))), 0, 4))))
								v93 = m.G1
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(368))), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
								v98 = base.I64_div_u_s(l3, v92)
								v100 = v17 + int32(181)
								v102 = F_longlong10_to_str(m, v98, v100, int32(-10))
								mBase = m.M
								if v97 == int32(126) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v100
									F__ma_check_print_error(m, l0, int32(8515617), v17)
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										return int32(0)
									} else {
										v141 = int32(1)
										m.G0 = v17 + int32(192)
										return v141
									}
								} else {
									v109 = m.G1
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(368))), 0, 4)))
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v113
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v100
									F__ma_check_print_error(m, l0, int32(8697417), v17+int32(16))
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										return int32(0)
									} else {
										v141 = int32(1)
										m.G0 = v17 + int32(192)
										return v141
									}
								}
							} else {
								v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
								v122 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v121 + v122
								v127 = F_chk_index_2(m, l0, l1, l2, v17-int32(-64), l5, l6, l7)
								mBase = m.M
								v128 = m.ExcPending
								if v128 != 0 {
									return int32(0)
								} else {
									if v127 == int32(0) {
										v141 = v83
									} else {
										v141 = int32(1)
									}
									m.G0 = v17 + int32(192)
									return v141
								}
							}
						}
					}
				}
			}
		}
	} else {
		v62 = v19
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1464, 4)))
		if l3&base.I64_extend_i32_u(v63-int32(1)) != int64(0) {
			v71 = v17 + int32(144)
			v73 = F_longlong10_to_str(m, l3, v71, int32(-10))
			mBase = m.M
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1464, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v75
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v71
			F__ma_check_print_error(m, l0, int32(8431670), v17+int32(32))
			mBase = m.M
			v82 = m.ExcPending
			if v82 != 0 {
				return int32(0)
			} else {
				v141 = int32(1)
				m.G0 = v17 + int32(192)
				return v141
			}
		} else {
			v83 = int32(0)
			v87 = F__ma_fetch_keypage(m, v17-int32(-64), l1, l2, l3, v83, l4)
			mBase = m.M
			v88 = m.ExcPending
			if v88 != 0 {
				return int32(0)
			} else {
				if v87 != 0 {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(1464))), 0, 4))))
					v93 = m.G1
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(368))), 0, 4)))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
					v98 = base.I64_div_u_s(l3, v92)
					v100 = v17 + int32(181)
					v102 = F_longlong10_to_str(m, v98, v100, int32(-10))
					mBase = m.M
					if v97 == int32(126) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v100
						F__ma_check_print_error(m, l0, int32(8515617), v17)
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							return int32(0)
						} else {
							v141 = int32(1)
							m.G0 = v17 + int32(192)
							return v141
						}
					} else {
						v109 = m.G1
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(368))), 0, 4)))
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v113
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v100
						F__ma_check_print_error(m, l0, int32(8697417), v17+int32(16))
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							v141 = int32(1)
							m.G0 = v17 + int32(192)
							return v141
						}
					}
				} else {
					v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8)))
					v122 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 608, 8))) = v121 + v122
					v127 = F_chk_index_2(m, l0, l1, l2, v17-int32(-64), l5, l6, l7)
					mBase = m.M
					v128 = m.ExcPending
					if v128 != 0 {
						return int32(0)
					} else {
						if v127 == int32(0) {
							v141 = v83
						} else {
							v141 = int32(1)
						}
						m.G0 = v17 + int32(192)
						return v141
					}
				}
			}
		}
	}
}
func F_chown(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = int32(1)
	if base.Ui32(int32(2)) <= base.Ui32(l1+v3|(l0+v3)) {
		v10 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(52)
		v15 = int32(-1)
	} else {
		v15 = int32(0)
	}
	return v15
}
func F_closedir(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v4 == int32(0) {
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v8 == int32(0) {
		} else {
			v12 = F_malloc_usable_size(m, v4)
			mBase = m.M
			v15 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v12))
		}
	}
	F_dlfree(m, v4)
	mBase = m.M
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v17 == int32(0) {
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v21 == int32(0) {
		} else {
			v25 = F_malloc_usable_size(m, v17)
			mBase = m.M
			v28 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v25))
		}
	}
	F_dlfree(m, v17)
	mBase = m.M
	if l0 == int32(0) {
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v33 == int32(0) {
		} else {
			v37 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v40 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v37))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	v42 = F___wrap_close(m, v3)
	mBase = m.M
	return
}
func F_cmdfunc_cipherstring(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 == int32(0) {
			return int32(-3)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v12 != 0 {
				v13 = F_AllocateCtxSuites(m, v12)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					if v13 != 0 {
						return int32(0)
					} else {
						v19 = int32(0)
						v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
						v21 = F_wolfSSL_parse_cipher_list(m, v12, v19, v20, l1)
						mBase = m.M
						v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v22 == v19 {
							v46 = v21
							return v46
						} else {
							if v21 == int32(0) {
								v46 = v21
								return v46
							} else {
								v30 = int32(1)
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v31 == int32(0) {
									v46 = v30
									return v46
								} else {
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
									if v34 == int32(0) {
										return int32(0)
									} else {
										v40 = F_AllocateSuites(m, v31)
										mBase = m.M
										v41 = m.ExcPending
										if v41 != 0 {
											return int32(0)
										} else {
											if v40 != 0 {
												v46 = int32(0)
											} else {
												v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
												v44 = F_wolfSSL_parse_cipher_list(m, int32(0), v31, v43, l1)
												mBase = m.M
												v46 = v44
											}
											return v46
										}
									}
								}
							}
						}
					}
				}
			} else {
				v30 = int32(-3)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v31 == int32(0) {
					v46 = v30
					return v46
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					if v34 == int32(0) {
						return int32(0)
					} else {
						v40 = F_AllocateSuites(m, v31)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40 != 0 {
								v46 = int32(0)
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
								v44 = F_wolfSSL_parse_cipher_list(m, int32(0), v31, v43, l1)
								mBase = m.M
								v46 = v44
							}
							return v46
						}
					}
				}
			}
		}
	}
}
func F_cmp_sec_link_2(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 8)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 8)))
	return base.B2i32(base.Ui64(v10) < base.Ui64(v7)) - base.B2i32(base.Ui64(v7) < base.Ui64(v10))
}
func F_comp_names(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v8 == int32(0) {
		v31 = v7
		v32 = v8
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v32 - v31
L2:
	;
	goto L1
L3:
	;
	if v7 != v8 {
		v31 = v7
		v32 = v8
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v12 = int32(1)
	v16 = v3 + v12
	v17 = v4 + v12
	goto L5
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v21 == int32(0) {
		v31 = v20
		v32 = v21
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v31 = v20
	v32 = v21
	goto L2
L7:
	;
	v24 = int32(1)
	if v20 == v21 {
		v16 = v16 + v24
		v17 = v17 + v24
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
}
func F_compare_columns(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v9 != int32(9) {
		v13 = v9
	} else {
		v13 = int32(0)
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v15 != int32(9) {
		v19 = v15
	} else {
		v19 = int32(0)
	}
	if v19 != 0 {
		if v13 != 0 {
			if v19 == v13 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				return base.B2i32(v34 < v33) - base.B2i32(v33 < v34)
			} else {
				if v19 != 0 {
					v41 = int32(1)
				} else {
					v41 = int32(-1)
				}
				if v19 == int32(0) {
					v77 = v41
					return v77
				} else {
					if v13 == int32(0) {
						v77 = v41
						return v77
					} else {
						if v19 == int32(3) {
							v77 = int32(-1)
							return v77
						} else {
							v49 = int32(1)
							if v13 == int32(3) {
								v77 = v49
								return v77
							} else {
								if v15 == int32(4) {
									if v19 == int32(4) {
										v77 = v49
									} else {
										if v13 == int32(4) {
											v77 = int32(-1)
										} else {
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
											v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
										}
									}
									return v77
								} else {
									if v9 == int32(4) {
										if v19 == int32(4) {
											v77 = v49
										} else {
											if v13 == int32(4) {
												v77 = int32(-1)
											} else {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
												v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
											}
										}
										return v77
									} else {
										v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))))
										v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 2))))
										if v56 == v57 {
											if v19 == int32(4) {
												v77 = v49
											} else {
												if v13 == int32(4) {
													v77 = int32(-1)
												} else {
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
													v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
												}
											}
											return v77
										} else {
											return base.B2i32(v57 < v56) - base.B2i32(v56 < v57)
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 18, 1))))
			if v29 != 0 {
				if v19 == v13 {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					return base.B2i32(v34 < v33) - base.B2i32(v33 < v34)
				} else {
					if v19 != 0 {
						v41 = int32(1)
					} else {
						v41 = int32(-1)
					}
					if v19 == int32(0) {
						v77 = v41
						return v77
					} else {
						if v13 == int32(0) {
							v77 = v41
							return v77
						} else {
							if v19 == int32(3) {
								v77 = int32(-1)
								return v77
							} else {
								v49 = int32(1)
								if v13 == int32(3) {
									v77 = v49
									return v77
								} else {
									if v15 == int32(4) {
										if v19 == int32(4) {
											v77 = v49
										} else {
											if v13 == int32(4) {
												v77 = int32(-1)
											} else {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
												v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
											}
										}
										return v77
									} else {
										if v9 == int32(4) {
											if v19 == int32(4) {
												v77 = v49
											} else {
												if v13 == int32(4) {
													v77 = int32(-1)
												} else {
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
													v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
												}
											}
											return v77
										} else {
											v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))))
											v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 2))))
											if v56 == v57 {
												if v19 == int32(4) {
													v77 = v49
												} else {
													if v13 == int32(4) {
														v77 = int32(-1)
													} else {
														v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
														v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
													}
												}
												return v77
											} else {
												return base.B2i32(v57 < v56) - base.B2i32(v56 < v57)
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				return int32(1)
			}
		}
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
		if v20 != 0 {
			if v13 != 0 {
				if v19 == v13 {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					return base.B2i32(v34 < v33) - base.B2i32(v33 < v34)
				} else {
					if v19 != 0 {
						v41 = int32(1)
					} else {
						v41 = int32(-1)
					}
					if v19 == int32(0) {
						v77 = v41
						return v77
					} else {
						if v13 == int32(0) {
							v77 = v41
							return v77
						} else {
							if v19 == int32(3) {
								v77 = int32(-1)
								return v77
							} else {
								v49 = int32(1)
								if v13 == int32(3) {
									v77 = v49
									return v77
								} else {
									if v15 == int32(4) {
										if v19 == int32(4) {
											v77 = v49
										} else {
											if v13 == int32(4) {
												v77 = int32(-1)
											} else {
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
												v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
												v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
											}
										}
										return v77
									} else {
										if v9 == int32(4) {
											if v19 == int32(4) {
												v77 = v49
											} else {
												if v13 == int32(4) {
													v77 = int32(-1)
												} else {
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
													v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
												}
											}
											return v77
										} else {
											v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))))
											v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 2))))
											if v56 == v57 {
												if v19 == int32(4) {
													v77 = v49
												} else {
													if v13 == int32(4) {
														v77 = int32(-1)
													} else {
														v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
														v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
													}
												}
												return v77
											} else {
												return base.B2i32(v57 < v56) - base.B2i32(v56 < v57)
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 18, 1))))
				if v29 != 0 {
					if v19 == v13 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						return base.B2i32(v34 < v33) - base.B2i32(v33 < v34)
					} else {
						if v19 != 0 {
							v41 = int32(1)
						} else {
							v41 = int32(-1)
						}
						if v19 == int32(0) {
							v77 = v41
							return v77
						} else {
							if v13 == int32(0) {
								v77 = v41
								return v77
							} else {
								if v19 == int32(3) {
									v77 = int32(-1)
									return v77
								} else {
									v49 = int32(1)
									if v13 == int32(3) {
										v77 = v49
										return v77
									} else {
										if v15 == int32(4) {
											if v19 == int32(4) {
												v77 = v49
											} else {
												if v13 == int32(4) {
													v77 = int32(-1)
												} else {
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
													v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
												}
											}
											return v77
										} else {
											if v9 == int32(4) {
												if v19 == int32(4) {
													v77 = v49
												} else {
													if v13 == int32(4) {
														v77 = int32(-1)
													} else {
														v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
														v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
													}
												}
												return v77
											} else {
												v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))))
												v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 2))))
												if v56 == v57 {
													if v19 == int32(4) {
														v77 = v49
													} else {
														if v13 == int32(4) {
															v77 = int32(-1)
														} else {
															v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
															v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
															v77 = base.B2i32(v71 < v70) - base.B2i32(v70 < v71)
														}
													}
													return v77
												} else {
													return base.B2i32(v57 < v56) - base.B2i32(v56 < v57)
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					return int32(1)
				}
			}
		} else {
			v21 = int32(-1)
			if v13 != 0 {
				v77 = v21
				return v77
			} else {
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 18, 1))))
				if v22 != 0 {
					v77 = v21
					return v77
				} else {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					return base.B2i32(v24 < v23) - base.B2i32(v23 < v24)
				}
			}
		}
	}
}
func F_compress_block(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	v4 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
	if v13 == v4 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
		v284 = v16
	} else {
		v25 = v4
		for {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5784, 4)))
			v30 = v29 + v25
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(2))), 0, 1))))
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 2))))
			if v34 == int32(0) {
				v39 = l1 + v33<<(uint(int32(2))%32)
				v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2, 2))))
				v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 2))))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
				v45 = v41 | v42<<(uint(v43)%32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v45)
				if int32(16)-v40 < v43 {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v51 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 + v51
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v54)), 0, 1))) = uint8(v45)
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v57 + v51
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v61)), 0, 1))) = uint8(v63)
					v65 = int32(16)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
					v68 = int32(base.Ui32(v42) >> (uint(v65-v66) % 32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v68)
					v267 = v40 + v66 - v65
				} else {
					v267 = v40 + v43
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v267
				v269 = v267
			} else {
				v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16063760, 1))))
				v76 = v74 << (uint(int32(2)) % 32)
				v77 = l1 + v76
				v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1030, 2))))
				v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
				v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1028, 2))))
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
				v83 = v79 | v80<<(uint(v81)%32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v83)
				if int32(16)-v78 < v81 {
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v89 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v88 + v89
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v92)), 0, 1))) = uint8(v83)
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v95 + v89
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v99)), 0, 1))) = uint8(v101)
					v103 = int32(16)
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
					v106 = int32(base.Ui32(v80) >> (uint(v103-v104) % 32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v106)
					v112 = v106
					v114 = v78 + v104 - v103
				} else {
					v112 = v83
					v114 = v78 + v81
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v114
				if base.Ui32(int32(236)) <= base.Ui32((v74-int32(28))&int32(255)) {
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16065728, 4)))
					v123 = v33 - v122
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16065360, 4)))
					if int32(16)-v125 < v114 {
						v129 = v112 | v123<<(uint(v114)%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v129)
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v132 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131 + v132
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v135)), 0, 1))) = uint8(v129)
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v138 + v132
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v142)), 0, 1))) = uint8(v144)
						v148 = int32(16)
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
						v151 = int32(base.Ui32(v123&int32(65535)) >> (uint(v148-v149) % 32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v151)
						v161 = v151
						v162 = v149 + v125 - v148
					} else {
						v157 = v112 | v123<<(uint(v114)%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v157)
						v161 = v157
						v162 = v114 + v125
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v162
					v164 = v162
					v165 = v161
				} else {
					v164 = v114
					v165 = v112
				}
				v171 = v34 - int32(1)
				if base.Ui32(v34) < base.Ui32(int32(257)) {
					v178 = v34 + int32(16063247)
				} else {
					v178 = int32(base.Ui32(v171)>>(uint(int32(7))%32)) + int32(16063504)
				}
				v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
				v181 = v179 << (uint(int32(2)) % 32)
				v182 = l2 + v181
				v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 2, 2))))
				v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 2))))
				v186 = v165 | v184<<(uint(v164)%32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v186)
				if int32(16)-v183 < v164 {
					v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v192 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v191 + v192
					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v195)), 0, 1))) = uint8(v186)
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v198 + v192
					v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v202)), 0, 1))) = uint8(v204)
					v206 = int32(16)
					v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
					v209 = int32(base.Ui32(v184) >> (uint(v206-v207) % 32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v209)
					v216 = v209
					v217 = v207 + v183 - v206
				} else {
					v216 = v186
					v217 = v164 + v183
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v217
				if base.Ui32(v179) < base.Ui32(int32(4)) {
					v269 = v217
				} else {
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 16065856, 4)))
					v222 = v171 - v221
					v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 16065488, 4)))
					if int32(16)-v224 < v217 {
						v228 = v216 | v222<<(uint(v217)%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v228)
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v231 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v230 + v231
						v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v234)), 0, 1))) = uint8(v228)
						v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v237 + v231
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+v241)), 0, 1))) = uint8(v243)
						v247 = int32(16)
						v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
						v250 = int32(base.Ui32(v222&int32(65535)) >> (uint(v247-v248) % 32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v250)
						v267 = v248 + v224 - v247
					} else {
						v256 = v216 | v222<<(uint(v217)%32)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v256)
						v267 = v217 + v224
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v267
					v269 = v267
				}
			}
			v278 = v25 + int32(3)
			v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5792, 4)))
			if base.Ui32(v278) < base.Ui32(v279) {
				v25 = v278
				continue
			} else {
				break
			}
			break
		}
		v284 = v269
	}
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1026, 2))))
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))))
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1024, 2))))
	v297 = v294 | v295<<(uint(v284)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v297)
	if int32(16)-v293 < v284 {
		v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v303 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v302 + v303
		v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+v306)), 0, 1))) = uint8(v297)
		v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v309 + v303
		v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309+v313)), 0, 1))) = uint8(v315)
		v317 = int32(16)
		v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4)))
		v320 = int32(base.Ui32(v295) >> (uint(v317-v318) % 32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5816, 2))) = uint16(v320)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v318 + v293 - v317
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5820, 4))) = v284 + v293
		return
	}
}
func F_copy_typelib(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	v3 = int32(0)
	if l1 == v3 {
		v102 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v102
L2:
	;
	v11 = F_alloc_root(m, l0, int32(20))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v11 == int32(0) {
		v102 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = F_alloc_root(m, l0, v17<<(uint(int32(3))%32)+int32(8))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v22
	if v22 == int32(0) {
		v102 = v3
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v22 + v27<<(uint(int32(2))%32) + int32(4)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v43 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v37 = F_strdup_root(m, l0, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = int32(0)
	goto L8
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v37
	if v37 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v102 = v3
	goto L1
L14:
	;
	v47 = int32(0)
	v50 = v3
	goto L17
L15:
	;
	goto L16
L16:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v86 = int32(2)
	v89 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85<<(uint(v86)%32))), 0, 4))) = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v92<<(uint(v86)%32))), 0, 4))) = v89
	v102 = v11
	goto L1
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v47)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v47)), 0, 4)))
	v58 = F_strmake_root(m, l0, v54, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v47)), 0, 4))) = v58
	if v58 == int32(0) {
		v102 = v3
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v47)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v47)), 0, 4))) = v69
	v74 = v50 + int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(v74) < base.Ui32(v75) {
		v47 = v47 + int32(4)
		v50 = v74
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L18
}
