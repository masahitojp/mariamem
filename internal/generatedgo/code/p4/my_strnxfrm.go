package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_big5_chinese_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v113 int32
	_ = v113
	var v126 int32
	_ = v126
	var v139 int32
	_ = v139
	var v154 int32
	_ = v154
	var v171 int32
	_ = v171
	var v186 int32
	_ = v186
	var v205 int32
	_ = v205
	var v220 int32
	_ = v220
	var v239 int32
	_ = v239
	var v254 int32
	_ = v254
	var v269 int32
	_ = v269
	var v286 int32
	_ = v286
	var v299 int32
	_ = v299
	var v312 int32
	_ = v312
	var v325 int32
	_ = v325
	var v338 int32
	_ = v338
	var v351 int32
	_ = v351
	var v364 int32
	_ = v364
	var v377 int32
	_ = v377
	var v390 int32
	_ = v390
	var v403 int32
	_ = v403
	var v416 int32
	_ = v416
	var v429 int32
	_ = v429
	var v442 int32
	_ = v442
	var v451 int32
	_ = v451
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v473 int32
	_ = v473
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v570 int32
	_ = v570
	var v583 int32
	_ = v583
	var v596 int32
	_ = v596
	var v609 int32
	_ = v609
	var v622 int32
	_ = v622
	var v635 int32
	_ = v635
	var v650 int32
	_ = v650
	var v667 int32
	_ = v667
	var v682 int32
	_ = v682
	var v701 int32
	_ = v701
	var v716 int32
	_ = v716
	var v735 int32
	_ = v735
	var v750 int32
	_ = v750
	var v765 int32
	_ = v765
	var v782 int32
	_ = v782
	var v795 int32
	_ = v795
	var v808 int32
	_ = v808
	var v821 int32
	_ = v821
	var v834 int32
	_ = v834
	var v847 int32
	_ = v847
	var v860 int32
	_ = v860
	var v873 int32
	_ = v873
	var v886 int32
	_ = v886
	var v899 int32
	_ = v899
	var v912 int32
	_ = v912
	var v925 int32
	_ = v925
	var v938 int32
	_ = v938
	var v947 int32
	_ = v947
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v969 int32
	_ = v969
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1086 int32
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1093 int32
	_ = v1093
	var v1102 int32
	_ = v1102
	var v1103, v1103__h uint64
	_, _ = v1103, v1103__h
	var v1104, v1104__h uint64
	_, _ = v1104, v1104__h
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1119 int32
	_ = v1119
	var v1133 int32
	_ = v1133
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1180 int32
	_ = v1180
	var v1184 int32
	_ = v1184
	var v1191 int32
	_ = v1191
	var v1192 int32
	_ = v1192
	var v1197 int32
	_ = v1197
	var v1198, v1198__h uint64
	_, _ = v1198, v1198__h
	var v1200, v1200__h uint64
	_, _ = v1200, v1200__h
	var v1201, v1201__h uint64
	_, _ = v1201, v1201__h
	var v1202, v1202__h uint64
	_, _ = v1202, v1202__h
	var v1206, v1206__h uint64
	_, _ = v1206, v1206__h
	var v1209 int32
	_ = v1209
	var v1214 int32
	_ = v1214
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1235 int32
	_ = v1235
	var v1237 int32
	_ = v1237
	var v1244 int32
	_ = v1244
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1251 int32
	_ = v1251
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1290 int32
	_ = v1290
	v9 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = l5 + l6
	v21 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v1019 = v18 + int32(4)
	v1020 = int32(0)
	if v1007 == v1020 {
		v1043 = v1009
		v1046 = v1020
		goto L211
	} else {
		goto L212
	}
L2:
	;
	v1006 = l5
	v1007 = l4
	v1009 = l2
	v1012 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = l5
	v29 = l4
	v31 = l2
	v34 = v9
	goto L8
L6:
	;
	goto L7
L7:
	;
	v517 = l5
	v518 = l4
	v520 = l2
	v523 = v9
	goto L109
L8:
	;
	if base.Ui32(v20) <= base.Ui32(v28) {
		v1006 = v28
		v1007 = v29
		v1009 = v31
		v1012 = v34
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v1006 = v510
	v1007 = v512
	v1009 = v506
	v1012 = v508
	goto L1
L10:
	;
	if v29 == int32(0) {
		v1006 = v28
		v1007 = v29
		v1009 = v31
		v1012 = v34
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 88, 4)))
	v45 = m.T0[v44].(func(*base.Module, int32, int32, int32) int32)(m, l1, v28, v20)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if int32(2) <= v45 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v512 = v29 - int32(1)
	if base.Ui32(v506) < base.Ui32(v21) {
		v28 = v510
		v29 = v512
		v31 = v506
		v34 = v508
		goto L8
	} else {
		goto L108
	}
L15:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))))
	v53 = v50 | v47<<(uint(int32(8))%32)
	v56 = int32(42048)
	if v53&int32(65534) == v56 {
		v473 = v56
		goto L21
	} else {
		goto L22
	}
L16:
	;
	goto L17
L17:
	;
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v500)
	v502 = int32(1)
	v506 = v31 + v502
	v508 = v34
	v510 = v28 + v502
	goto L14
L18:
	;
	v485 = int32(base.Ui32(v483) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v485)
	v488 = v31 + int32(1)
	if base.Ui32(v488) < base.Ui32(v21) {
		goto L105
	} else {
		goto L106
	}
L19:
	;
	v483 = int32(50814)
	goto L18
L20:
	;
	if v53 == int32(50814) {
		goto L19
	} else {
		goto L104
	}
L21:
	;
	v483 = v473
	goto L18
L22:
	;
	v61 = int32(42050)
	if base.Ui32((v53+int32(23486))&int32(65535)) < base.Ui32(int32(18)) {
		v473 = v61
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32((v53+int32(14016))&int32(65535)) < base.Ui32(int32(5)) {
		v473 = v61
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v74 = int32(42068)
	if base.Ui32((v53+int32(23468))&int32(65535)) < base.Ui32(int32(43)) {
		v473 = v74
		goto L21
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32((v53+int32(14011))&int32(65535)) < base.Ui32(int32(8)) {
		v473 = v74
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v87 = int32(42145)
	if base.Ui32((v53+int32(23391))&int32(65535)) < base.Ui32(int32(93)) {
		v473 = v87
		goto L21
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32((v53+int32(14003))&int32(65535)) < base.Ui32(int32(22)) {
		v473 = v87
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v100 = int32(42238)
	if base.Ui32((v53+int32(23298))&int32(65535)) < base.Ui32(int32(226)) {
		v473 = v100
		goto L21
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32((v53+int32(13981))&int32(65535)) < base.Ui32(int32(72)) {
		v473 = v100
		goto L21
	} else {
		goto L30
	}
L30:
	;
	v113 = int32(42464)
	if base.Ui32((v53+int32(23072))&int32(65535)) < base.Ui32(int32(266)) {
		v473 = v113
		goto L21
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32((v53+int32(13909))&int32(65535)) < base.Ui32(int32(175)) {
		v473 = v113
		goto L21
	} else {
		goto L32
	}
L32:
	;
	v126 = int32(42730)
	if base.Ui32((v53+int32(22806))&int32(65535)) < base.Ui32(int32(473)) {
		v473 = v126
		goto L21
	} else {
		goto L33
	}
L33:
	;
	if base.Ui32((v53+int32(13734))&int32(65535)) < base.Ui32(int32(343)) {
		v473 = v126
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v139 = int32(43203)
	if base.Ui32((v53+int32(13391))&int32(65535)) < base.Ui32(int32(556)) {
		v473 = v139
		goto L21
	} else {
		goto L35
	}
L35:
	;
	if v53 == int32(41568) {
		v473 = v139
		goto L21
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32((v53+int32(22333))&int32(65535)) < base.Ui32(int32(642)) {
		v473 = v139
		goto L21
	} else {
		goto L37
	}
L37:
	;
	v154 = int32(43845)
	if v53 == int32(41561) {
		v473 = v154
		goto L21
	} else {
		goto L38
	}
L38:
	;
	if v53 == int32(63962) {
		v473 = v154
		goto L21
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32((v53+int32(21691))&int32(65535)) < base.Ui32(int32(631)) {
		v473 = v154
		goto L21
	} else {
		goto L40
	}
L40:
	;
	if base.Ui32((v53+int32(12835))&int32(65535)) < base.Ui32(int32(747)) {
		v473 = v154
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v171 = int32(44476)
	if base.Ui32((v53+int32(12088))&int32(65535)) < base.Ui32(int32(899)) {
		v473 = v171
		goto L21
	} else {
		goto L42
	}
L42:
	;
	if v53 == int32(41562) {
		v473 = v171
		goto L21
	} else {
		goto L43
	}
L43:
	;
	if base.Ui32((v53+int32(21060))&int32(65535)) < base.Ui32(int32(754)) {
		v473 = v171
		goto L21
	} else {
		goto L44
	}
L44:
	;
	v186 = int32(45230)
	if base.Ui32((v53+int32(11189))&int32(65535)) < base.Ui32(int32(1030)) {
		v473 = v186
		goto L21
	} else {
		goto L45
	}
L45:
	;
	if base.Ui32((v53+int32(23973))&int32(65535)) < base.Ui32(int32(2)) {
		v473 = v186
		goto L21
	} else {
		goto L46
	}
L46:
	;
	if base.Ui32((v53+int32(20306))&int32(65535)) < base.Ui32(int32(789)) {
		v473 = v186
		goto L21
	} else {
		goto L47
	}
L47:
	;
	v205 = int32(46019)
	if base.Ui32((v53+int32(10159))&int32(65535)) < base.Ui32(int32(1120)) {
		v473 = v205
		goto L21
	} else {
		goto L48
	}
L48:
	;
	if v53 == int32(63963) {
		v473 = v205
		goto L21
	} else {
		goto L49
	}
L49:
	;
	if base.Ui32((v53+int32(19517))&int32(65535)) < base.Ui32(int32(768)) {
		v473 = v205
		goto L21
	} else {
		goto L50
	}
L50:
	;
	v220 = int32(46787)
	switch v53 - int32(41565) {
	case 0, 2:
		v473 = v220
		goto L21
	case 1:
		goto L51
	default:
		goto L52
	}
L51:
	;
	if base.Ui32((v53+int32(18749))&int32(65535)) < base.Ui32(int32(745)) {
		v473 = v220
		goto L21
	} else {
		goto L55
	}
L52:
	;
	switch v53 - int32(63958) {
	case 0, 2:
		v473 = v220
		goto L21
	case 1:
		goto L51
	default:
		goto L53
	}
L53:
	;
	if v53 == int32(50849) {
		v473 = v220
		goto L21
	} else {
		goto L54
	}
L54:
	;
	goto L51
L55:
	;
	if base.Ui32((v53+int32(9039))&int32(65535)) < base.Ui32(int32(1087)) {
		v473 = v220
		goto L21
	} else {
		goto L56
	}
L56:
	;
	v239 = int32(47532)
	if base.Ui32((v53+int32(7952))&int32(65535)) < base.Ui32(int32(1014)) {
		v473 = v239
		goto L21
	} else {
		goto L57
	}
L57:
	;
	if v53 == int32(63964) {
		v473 = v239
		goto L21
	} else {
		goto L58
	}
L58:
	;
	if base.Ui32((v53+int32(18004))&int32(65535)) < base.Ui32(int32(585)) {
		v473 = v239
		goto L21
	} else {
		goto L59
	}
L59:
	;
	v254 = int32(48117)
	if base.Ui32((v53+int32(6938))&int32(65535)) < base.Ui32(int32(1038)) {
		v473 = v254
		goto L21
	} else {
		goto L60
	}
L60:
	;
	if v53 == int32(41569) {
		v473 = v254
		goto L21
	} else {
		goto L61
	}
L61:
	;
	if base.Ui32((v53+int32(17419))&int32(65535)) < base.Ui32(int32(690)) {
		v473 = v254
		goto L21
	} else {
		goto L62
	}
L62:
	;
	v269 = int32(48807)
	switch v53 - int32(63959) {
	case 0, 2:
		v473 = v269
		goto L21
	case 1:
		goto L63
	default:
		goto L64
	}
L63:
	;
	if base.Ui32((v53+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
		v473 = v269
		goto L21
	} else {
		goto L66
	}
L64:
	;
	if v53 == int32(41566) {
		v473 = v269
		goto L21
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	if base.Ui32((v53+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
		v473 = v269
		goto L21
	} else {
		goto L67
	}
L67:
	;
	v286 = int32(49269)
	if base.Ui32((v53+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
		v473 = v286
		goto L21
	} else {
		goto L68
	}
L68:
	;
	if base.Ui32((v53+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
		v473 = v286
		goto L21
	} else {
		goto L69
	}
L69:
	;
	v299 = int32(49743)
	if base.Ui32((v53+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
		v473 = v299
		goto L21
	} else {
		goto L70
	}
L70:
	;
	if base.Ui32((v53+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
		v473 = v299
		goto L21
	} else {
		goto L71
	}
L71:
	;
	v312 = int32(50015)
	if base.Ui32((v53+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
		v473 = v312
		goto L21
	} else {
		goto L72
	}
L72:
	;
	if base.Ui32((v53+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
		v473 = v312
		goto L21
	} else {
		goto L73
	}
L73:
	;
	v325 = int32(50261)
	if base.Ui32((v53+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
		v473 = v325
		goto L21
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32((v53+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
		v473 = v325
		goto L21
	} else {
		goto L75
	}
L75:
	;
	v338 = int32(50391)
	if base.Ui32((v53+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
		v473 = v338
		goto L21
	} else {
		goto L76
	}
L76:
	;
	if base.Ui32((v53+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
		v473 = v338
		goto L21
	} else {
		goto L77
	}
L77:
	;
	v351 = int32(50539)
	if base.Ui32((v53+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
		v473 = v351
		goto L21
	} else {
		goto L78
	}
L78:
	;
	if base.Ui32((v53+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
		v473 = v351
		goto L21
	} else {
		goto L79
	}
L79:
	;
	v364 = int32(50632)
	if base.Ui32((v53+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
		v473 = v364
		goto L21
	} else {
		goto L80
	}
L80:
	;
	if base.Ui32((v53+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
		v473 = v364
		goto L21
	} else {
		goto L81
	}
L81:
	;
	v377 = int32(50673)
	if base.Ui32((v53+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
		v473 = v377
		goto L21
	} else {
		goto L82
	}
L82:
	;
	if base.Ui32((v53+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
		v473 = v377
		goto L21
	} else {
		goto L83
	}
L83:
	;
	v390 = int32(50773)
	if base.Ui32((v53+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
		v473 = v390
		goto L21
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32((v53+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
		v473 = v390
		goto L21
	} else {
		goto L85
	}
L85:
	;
	v403 = int32(50789)
	if base.Ui32((v53+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
		v473 = v403
		goto L21
	} else {
		goto L86
	}
L86:
	;
	if base.Ui32((v53+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
		v473 = v403
		goto L21
	} else {
		goto L87
	}
L87:
	;
	v416 = int32(50796)
	if base.Ui32((v53+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
		v473 = v416
		goto L21
	} else {
		goto L88
	}
L88:
	;
	if base.Ui32((v53+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
		v473 = v416
		goto L21
	} else {
		goto L89
	}
L89:
	;
	v429 = int32(50806)
	if base.Ui32((v53+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
		v473 = v429
		goto L21
	} else {
		goto L90
	}
L90:
	;
	if base.Ui32((v53+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
		v473 = v429
		goto L21
	} else {
		goto L91
	}
L91:
	;
	v442 = int32(50809)
	if base.Ui32(v53-int32(63943)) < base.Ui32(int32(5)) {
		v473 = v442
		goto L21
	} else {
		goto L92
	}
L92:
	;
	if base.Ui32(v53-int32(50809)) < base.Ui32(int32(4)) {
		v473 = v442
		goto L21
	} else {
		goto L93
	}
L93:
	;
	v451 = int32(50813)
	if v53 == v451 {
		v473 = v451
		goto L21
	} else {
		goto L94
	}
L94:
	;
	if v53&int32(65532) == int32(63948) {
		v473 = v451
		goto L21
	} else {
		goto L95
	}
L95:
	;
	v459 = v53 - int32(63942)
	if base.Ui32(int32(15)) < base.Ui32(v459) {
		goto L20
	} else {
		goto L96
	}
L96:
	;
	v463 = int32(1) << (uint(v459) % 32)
	if v463&int32(58368) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v483 = v53
	goto L18
L98:
	;
	goto L99
L99:
	;
	if v463&int32(4097) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	if v459 != int32(11) {
		goto L20
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v473 = int32(63942)
	goto L21
L103:
	;
	goto L19
L104:
	;
	v483 = int32(41280)
	goto L18
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))) = uint8(v483)
	v491 = int32(2)
	v506 = v31 + v491
	v508 = v34
	v510 = v28 + v491
	goto L14
L106:
	;
	goto L107
L107:
	;
	v495 = int32(2)
	v506 = v488
	v508 = v34 | v495
	v510 = v28 + v495
	goto L14
L108:
	;
	goto L9
L109:
	;
	if base.Ui32(v20) <= base.Ui32(v517) {
		v1006 = v517
		v1007 = v518
		v1009 = v520
		v1012 = v523
		goto L1
	} else {
		goto L111
	}
L110:
	;
	v1006 = v999
	v1007 = v1001
	v1009 = v995
	v1012 = v997
	goto L1
L111:
	;
	if v518 == int32(0) {
		v1006 = v517
		v1007 = v518
		v1009 = v520
		v1012 = v523
		goto L1
	} else {
		goto L112
	}
L112:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 88, 4)))
	v534 = m.T0[v533].(func(*base.Module, int32, int32, int32) int32)(m, l1, v517, v20)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L12
	} else {
		goto L113
	}
L113:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))))
	if v534 <= int32(1) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v1001 = v518 - int32(1)
	if base.Ui32(v995) < base.Ui32(v21) {
		v517 = v999
		v518 = v1001
		v520 = v995
		v523 = v997
		goto L109
	} else {
		goto L209
	}
L115:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))) = uint8(v536)
	v540 = int32(1)
	v995 = v520 + v540
	v997 = v523
	v999 = v517 + v540
	goto L114
L116:
	;
	goto L117
L117:
	;
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))))
	v549 = (v544 | v536<<(uint(int32(8))%32)) & int32(65535)
	v552 = int32(42048)
	if v549&int32(65534) == v552 {
		v969 = v552
		goto L121
	} else {
		goto L122
	}
L118:
	;
	v981 = int32(base.Ui32(v979) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))) = uint8(v981)
	v984 = v520 + int32(1)
	if base.Ui32(v21) <= base.Ui32(v984) {
		goto L206
	} else {
		goto L207
	}
L119:
	;
	v979 = int32(50814)
	goto L118
L120:
	;
	if v549 == int32(50814) {
		goto L119
	} else {
		goto L204
	}
L121:
	;
	v979 = v969
	goto L118
L122:
	;
	v557 = int32(42050)
	if base.Ui32((v549+int32(23486))&int32(65535)) < base.Ui32(int32(18)) {
		v969 = v557
		goto L121
	} else {
		goto L123
	}
L123:
	;
	if base.Ui32((v549+int32(14016))&int32(65535)) < base.Ui32(int32(5)) {
		v969 = v557
		goto L121
	} else {
		goto L124
	}
L124:
	;
	v570 = int32(42068)
	if base.Ui32((v549+int32(23468))&int32(65535)) < base.Ui32(int32(43)) {
		v969 = v570
		goto L121
	} else {
		goto L125
	}
L125:
	;
	if base.Ui32((v549+int32(14011))&int32(65535)) < base.Ui32(int32(8)) {
		v969 = v570
		goto L121
	} else {
		goto L126
	}
L126:
	;
	v583 = int32(42145)
	if base.Ui32((v549+int32(23391))&int32(65535)) < base.Ui32(int32(93)) {
		v969 = v583
		goto L121
	} else {
		goto L127
	}
L127:
	;
	if base.Ui32((v549+int32(14003))&int32(65535)) < base.Ui32(int32(22)) {
		v969 = v583
		goto L121
	} else {
		goto L128
	}
L128:
	;
	v596 = int32(42238)
	if base.Ui32((v549+int32(23298))&int32(65535)) < base.Ui32(int32(226)) {
		v969 = v596
		goto L121
	} else {
		goto L129
	}
L129:
	;
	if base.Ui32((v549+int32(13981))&int32(65535)) < base.Ui32(int32(72)) {
		v969 = v596
		goto L121
	} else {
		goto L130
	}
L130:
	;
	v609 = int32(42464)
	if base.Ui32((v549+int32(23072))&int32(65535)) < base.Ui32(int32(266)) {
		v969 = v609
		goto L121
	} else {
		goto L131
	}
L131:
	;
	if base.Ui32((v549+int32(13909))&int32(65535)) < base.Ui32(int32(175)) {
		v969 = v609
		goto L121
	} else {
		goto L132
	}
L132:
	;
	v622 = int32(42730)
	if base.Ui32((v549+int32(22806))&int32(65535)) < base.Ui32(int32(473)) {
		v969 = v622
		goto L121
	} else {
		goto L133
	}
L133:
	;
	if base.Ui32((v549+int32(13734))&int32(65535)) < base.Ui32(int32(343)) {
		v969 = v622
		goto L121
	} else {
		goto L134
	}
L134:
	;
	v635 = int32(43203)
	if base.Ui32((v549+int32(13391))&int32(65535)) < base.Ui32(int32(556)) {
		v969 = v635
		goto L121
	} else {
		goto L135
	}
L135:
	;
	if v549 == int32(41568) {
		v969 = v635
		goto L121
	} else {
		goto L136
	}
L136:
	;
	if base.Ui32((v549+int32(22333))&int32(65535)) < base.Ui32(int32(642)) {
		v969 = v635
		goto L121
	} else {
		goto L137
	}
L137:
	;
	v650 = int32(43845)
	if v549 == int32(41561) {
		v969 = v650
		goto L121
	} else {
		goto L138
	}
L138:
	;
	if v549 == int32(63962) {
		v969 = v650
		goto L121
	} else {
		goto L139
	}
L139:
	;
	if base.Ui32((v549+int32(21691))&int32(65535)) < base.Ui32(int32(631)) {
		v969 = v650
		goto L121
	} else {
		goto L140
	}
L140:
	;
	if base.Ui32((v549+int32(12835))&int32(65535)) < base.Ui32(int32(747)) {
		v969 = v650
		goto L121
	} else {
		goto L141
	}
L141:
	;
	v667 = int32(44476)
	if base.Ui32((v549+int32(12088))&int32(65535)) < base.Ui32(int32(899)) {
		v969 = v667
		goto L121
	} else {
		goto L142
	}
L142:
	;
	if v549 == int32(41562) {
		v969 = v667
		goto L121
	} else {
		goto L143
	}
L143:
	;
	if base.Ui32((v549+int32(21060))&int32(65535)) < base.Ui32(int32(754)) {
		v969 = v667
		goto L121
	} else {
		goto L144
	}
L144:
	;
	v682 = int32(45230)
	if base.Ui32((v549+int32(11189))&int32(65535)) < base.Ui32(int32(1030)) {
		v969 = v682
		goto L121
	} else {
		goto L145
	}
L145:
	;
	if base.Ui32((v549+int32(23973))&int32(65535)) < base.Ui32(int32(2)) {
		v969 = v682
		goto L121
	} else {
		goto L146
	}
L146:
	;
	if base.Ui32((v549+int32(20306))&int32(65535)) < base.Ui32(int32(789)) {
		v969 = v682
		goto L121
	} else {
		goto L147
	}
L147:
	;
	v701 = int32(46019)
	if base.Ui32((v549+int32(10159))&int32(65535)) < base.Ui32(int32(1120)) {
		v969 = v701
		goto L121
	} else {
		goto L148
	}
L148:
	;
	if v549 == int32(63963) {
		v969 = v701
		goto L121
	} else {
		goto L149
	}
L149:
	;
	if base.Ui32((v549+int32(19517))&int32(65535)) < base.Ui32(int32(768)) {
		v969 = v701
		goto L121
	} else {
		goto L150
	}
L150:
	;
	v716 = int32(46787)
	switch v549 - int32(41565) {
	case 0, 2:
		v969 = v716
		goto L121
	case 1:
		goto L151
	default:
		goto L152
	}
L151:
	;
	if base.Ui32((v549+int32(18749))&int32(65535)) < base.Ui32(int32(745)) {
		v969 = v716
		goto L121
	} else {
		goto L155
	}
L152:
	;
	switch v549 - int32(63958) {
	case 0, 2:
		v969 = v716
		goto L121
	case 1:
		goto L151
	default:
		goto L153
	}
L153:
	;
	if v549 == int32(50849) {
		v969 = v716
		goto L121
	} else {
		goto L154
	}
L154:
	;
	goto L151
L155:
	;
	if base.Ui32((v549+int32(9039))&int32(65535)) < base.Ui32(int32(1087)) {
		v969 = v716
		goto L121
	} else {
		goto L156
	}
L156:
	;
	v735 = int32(47532)
	if base.Ui32((v549+int32(7952))&int32(65535)) < base.Ui32(int32(1014)) {
		v969 = v735
		goto L121
	} else {
		goto L157
	}
L157:
	;
	if v549 == int32(63964) {
		v969 = v735
		goto L121
	} else {
		goto L158
	}
L158:
	;
	if base.Ui32((v549+int32(18004))&int32(65535)) < base.Ui32(int32(585)) {
		v969 = v735
		goto L121
	} else {
		goto L159
	}
L159:
	;
	v750 = int32(48117)
	if base.Ui32((v549+int32(6938))&int32(65535)) < base.Ui32(int32(1038)) {
		v969 = v750
		goto L121
	} else {
		goto L160
	}
L160:
	;
	if v549 == int32(41569) {
		v969 = v750
		goto L121
	} else {
		goto L161
	}
L161:
	;
	if base.Ui32((v549+int32(17419))&int32(65535)) < base.Ui32(int32(690)) {
		v969 = v750
		goto L121
	} else {
		goto L162
	}
L162:
	;
	v765 = int32(48807)
	switch v549 - int32(63959) {
	case 0, 2:
		v969 = v765
		goto L121
	case 1:
		goto L163
	default:
		goto L164
	}
L163:
	;
	if base.Ui32((v549+int32(16729))&int32(65535)) < base.Ui32(int32(462)) {
		v969 = v765
		goto L121
	} else {
		goto L166
	}
L164:
	;
	if v549 == int32(41566) {
		v969 = v765
		goto L121
	} else {
		goto L165
	}
L165:
	;
	goto L163
L166:
	;
	if base.Ui32((v549+int32(5900))&int32(65535)) < base.Ui32(int32(965)) {
		v969 = v765
		goto L121
	} else {
		goto L167
	}
L167:
	;
	v782 = int32(49269)
	if base.Ui32((v549+int32(16267))&int32(65535)) < base.Ui32(int32(474)) {
		v969 = v782
		goto L121
	} else {
		goto L168
	}
L168:
	;
	if base.Ui32((v549+int32(4935))&int32(65535)) < base.Ui32(int32(766)) {
		v969 = v782
		goto L121
	} else {
		goto L169
	}
L169:
	;
	v795 = int32(49743)
	if base.Ui32((v549+int32(15793))&int32(65535)) < base.Ui32(int32(272)) {
		v969 = v795
		goto L121
	} else {
		goto L170
	}
L170:
	;
	if base.Ui32((v549+int32(4169))&int32(65535)) < base.Ui32(int32(564)) {
		v969 = v795
		goto L121
	} else {
		goto L171
	}
L171:
	;
	v808 = int32(50015)
	if base.Ui32((v549+int32(15521))&int32(65535)) < base.Ui32(int32(246)) {
		v969 = v808
		goto L121
	} else {
		goto L172
	}
L172:
	;
	if base.Ui32((v549+int32(3605))&int32(65535)) < base.Ui32(int32(530)) {
		v969 = v808
		goto L121
	} else {
		goto L173
	}
L173:
	;
	v821 = int32(50261)
	if base.Ui32((v549+int32(15275))&int32(65535)) < base.Ui32(int32(130)) {
		v969 = v821
		goto L121
	} else {
		goto L174
	}
L174:
	;
	if base.Ui32((v549+int32(3075))&int32(65535)) < base.Ui32(int32(451)) {
		v969 = v821
		goto L121
	} else {
		goto L175
	}
L175:
	;
	v834 = int32(50391)
	if base.Ui32((v549+int32(15145))&int32(65535)) < base.Ui32(int32(148)) {
		v969 = v834
		goto L121
	} else {
		goto L176
	}
L176:
	;
	if base.Ui32((v549+int32(2624))&int32(65535)) < base.Ui32(int32(278)) {
		v969 = v834
		goto L121
	} else {
		goto L177
	}
L177:
	;
	v847 = int32(50539)
	if base.Ui32((v549+int32(14997))&int32(65535)) < base.Ui32(int32(93)) {
		v969 = v847
		goto L121
	} else {
		goto L178
	}
L178:
	;
	if base.Ui32((v549+int32(2346))&int32(65535)) < base.Ui32(int32(250)) {
		v969 = v847
		goto L121
	} else {
		goto L179
	}
L179:
	;
	v860 = int32(50632)
	if base.Ui32((v549+int32(14904))&int32(65535)) < base.Ui32(int32(41)) {
		v969 = v860
		goto L121
	} else {
		goto L180
	}
L180:
	;
	if base.Ui32((v549+int32(2096))&int32(65535)) < base.Ui32(int32(213)) {
		v969 = v860
		goto L121
	} else {
		goto L181
	}
L181:
	;
	v873 = int32(50673)
	if base.Ui32((v549+int32(14863))&int32(65535)) < base.Ui32(int32(100)) {
		v969 = v873
		goto L121
	} else {
		goto L182
	}
L182:
	;
	if base.Ui32((v549+int32(1883))&int32(65535)) < base.Ui32(int32(73)) {
		v969 = v873
		goto L121
	} else {
		goto L183
	}
L183:
	;
	v886 = int32(50773)
	if base.Ui32((v549+int32(14763))&int32(65535)) < base.Ui32(int32(16)) {
		v969 = v886
		goto L121
	} else {
		goto L184
	}
L184:
	;
	if base.Ui32((v549+int32(1810))&int32(65535)) < base.Ui32(int32(125)) {
		v969 = v886
		goto L121
	} else {
		goto L185
	}
L185:
	;
	v899 = int32(50789)
	if base.Ui32((v549+int32(14747))&int32(65535)) < base.Ui32(int32(7)) {
		v969 = v899
		goto L121
	} else {
		goto L186
	}
L186:
	;
	if base.Ui32((v549+int32(1685))&int32(65535)) < base.Ui32(int32(55)) {
		v969 = v899
		goto L121
	} else {
		goto L187
	}
L187:
	;
	v912 = int32(50796)
	if base.Ui32((v549+int32(14740))&int32(65535)) < base.Ui32(int32(10)) {
		v969 = v912
		goto L121
	} else {
		goto L188
	}
L188:
	;
	if base.Ui32((v549+int32(1630))&int32(65535)) < base.Ui32(int32(24)) {
		v969 = v912
		goto L121
	} else {
		goto L189
	}
L189:
	;
	v925 = int32(50806)
	if base.Ui32((v549+int32(14730))&int32(65535)) < base.Ui32(int32(3)) {
		v969 = v925
		goto L121
	} else {
		goto L190
	}
L190:
	;
	if base.Ui32((v549+int32(1606))&int32(65535)) < base.Ui32(int32(12)) {
		v969 = v925
		goto L121
	} else {
		goto L191
	}
L191:
	;
	v938 = int32(50809)
	if base.Ui32(v549-int32(63943)) < base.Ui32(int32(5)) {
		v969 = v938
		goto L121
	} else {
		goto L192
	}
L192:
	;
	if base.Ui32(v549-int32(50809)) < base.Ui32(int32(4)) {
		v969 = v938
		goto L121
	} else {
		goto L193
	}
L193:
	;
	v947 = int32(50813)
	if v549 == v947 {
		v969 = v947
		goto L121
	} else {
		goto L194
	}
L194:
	;
	if v549&int32(65532) == int32(63948) {
		v969 = v947
		goto L121
	} else {
		goto L195
	}
L195:
	;
	v955 = v549 - int32(63942)
	if base.Ui32(int32(15)) < base.Ui32(v955) {
		goto L120
	} else {
		goto L196
	}
L196:
	;
	v959 = int32(1) << (uint(v955) % 32)
	if v959&int32(58368) != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v979 = v549
	goto L118
L198:
	;
	goto L199
L199:
	;
	if v959&int32(4097) == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	if v955 != int32(11) {
		goto L120
	} else {
		goto L203
	}
L201:
	;
	goto L202
L202:
	;
	v969 = int32(63942)
	goto L121
L203:
	;
	goto L119
L204:
	;
	v979 = int32(41280)
	goto L118
L205:
	;
	v995 = v992
	v997 = v991
	v999 = v517 + int32(2)
	goto L114
L206:
	;
	v991 = v523 | int32(2)
	v992 = v984
	goto L205
L207:
	;
	goto L208
L208:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 1, 1))) = uint8(v979)
	v991 = v523
	v992 = v520 + int32(2)
	goto L205
L209:
	;
	goto L110
L210:
	;
	v1282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1006 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1283
	if base.Ui32(v1006) < base.Ui32(v20) {
		goto L268
	} else {
		goto L269
	}
L211:
	;
	v1048 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L222
	} else {
		goto L223
	}
L212:
	;
	if l7&int32(64) == int32(0) {
		v1043 = v1009
		v1046 = v1020
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v1033 = v21 - v1009
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v1035 = v1034 * v1007
	v1036 = base.B2i32(base.Ui32(v1033) < base.Ui32(v1035))
	if base.Ui32(v1033) < base.Ui32(v1035) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v1037 = v1033
	goto L216
L215:
	;
	v1037 = v1035
	goto L216
L216:
	;
	if v1037 == int32(0) {
		v1043 = v1009
		v1046 = v1036
		goto L211
	} else {
		goto L217
	}
L217:
	;
	if v1037 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	base.MemoryFill(m, v1009, int32(0), v1037)
	goto L220
L219:
	;
	goto L220
L220:
	;
	v1043 = v1009 + v1037
	v1046 = v1036
	goto L211
L221:
	;
	if l7&int32(128) == int32(0) {
		v1275 = v1043
		goto L262
	} else {
		goto L263
	}
L222:
	;
	if v1048 != 0 {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	goto L224
L224:
	;
	if v1048 == int32(0) {
		goto L221
	} else {
		goto L243
	}
L225:
	;
	v1052 = v1043 - int32(1)
	if base.Ui32(v1052) < base.Ui32(l2) {
		goto L221
	} else {
		goto L228
	}
L226:
	;
	goto L227
L227:
	;
	if base.Ui32(v1043) <= base.Ui32(l2) {
		goto L221
	} else {
		goto L232
	}
L228:
	;
	v1059 = l2
	v1061 = v1052
	goto L229
L229:
	;
	v1068 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 1))))
	v1069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 1))))
	v1070 = int32(-1)
	v1071 = v1069 ^ v1070
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 1))) = uint8(v1071)
	v1074 = v1068 ^ v1070
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 1))) = uint8(v1074)
	v1076 = int32(1)
	v1077 = v1059 + v1076
	v1079 = v1061 - v1076
	if base.Ui32(v1077) <= base.Ui32(v1079) {
		v1059 = v1077
		v1061 = v1079
		goto L229
	} else {
		goto L231
	}
L230:
	;
	goto L221
L231:
	;
	goto L230
L232:
	;
	v1082 = v1043 - l2
	if base.Ui32(int32(16)) <= base.Ui32(v1082) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v1086 = v1082 & int32(-16)
	v1089 = v1086
	v1093 = l2
	goto L236
L234:
	;
	v1119 = l2
	goto L235
L235:
	;
	v1133 = v1119
	goto L240
L236:
	;
	v1102 = int32(0)
	base.Simd_p_fx3(m, v1093)
	v1107 = int32(16)
	v1110 = v1089 - v1107
	if v1110 != 0 {
		v1089 = v1110
		v1093 = v1093 + v1107
		goto L236
	} else {
		goto L238
	}
L237:
	;
	if v1082 == v1086 {
		goto L221
	} else {
		goto L239
	}
L238:
	;
	goto L237
L239:
	;
	v1119 = l2 + v1086
	goto L235
L240:
	;
	v1140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 1))))
	v1142 = v1140 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 1))) = uint8(v1142)
	v1145 = v1133 + int32(1)
	if v1145 != v1043 {
		v1133 = v1145
		goto L240
	} else {
		goto L242
	}
L241:
	;
	goto L221
L242:
	;
	goto L241
L243:
	;
	v1150 = v1043 - int32(1)
	if base.Ui32(v1150) <= base.Ui32(l2) {
		goto L221
	} else {
		goto L244
	}
L244:
	;
	v1155 = v1043 - int32(2)
	v1157 = l2 + int32(1)
	if base.Ui32(v1157) < base.Ui32(v1155) {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	v1235 = v1221
	v1237 = v1223
	goto L259
L246:
	;
	v1159 = v1155
	goto L248
L247:
	;
	v1159 = v1157
	goto L248
L248:
	;
	v1160 = l2 ^ int32(-1) + v1159
	v1162 = base.B2i32(v1160 != int32(0))
	v1164 = int32(1)
	v1166 = int32(base.Ui32(v1160-v1162)>>(uint(v1164)%32)) + v1162
	v1168 = v1166 + v1164
	if base.Ui32(v1168) < base.Ui32(int32(32)) {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1221 = l2
	v1223 = v1150
	goto L245
L250:
	;
	goto L251
L251:
	;
	if base.Ui32(v1043) <= base.Ui32(l2) {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1180 = v1168 & int32(-16)
	v1184 = v1043 - int32(16)
	v1191 = l2
	v1192 = v1180
	goto L255
L253:
	;
	if base.Ui32(v1166+v1157) <= base.Ui32(v1043+(v1166^int32(-1))) {
		goto L252
	} else {
		goto L254
	}
L254:
	;
	v1221 = l2
	v1223 = v1150
	goto L245
L255:
	;
	v1197 = int32(0)
	v1201, v1201__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v1184, v1191, v1201, v1201__h)
	v1209 = int32(16)
	v1214 = v1192 - v1209
	if v1214 != 0 {
		v1184 = v1184 - v1209
		v1191 = v1191 + v1209
		v1192 = v1214
		goto L255
	} else {
		goto L257
	}
L256:
	;
	if v1180 == v1168 {
		goto L221
	} else {
		goto L258
	}
L257:
	;
	goto L256
L258:
	;
	v1221 = l2 + v1180
	v1223 = v1150 - v1180
	goto L245
L259:
	;
	v1244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 0, 1))))
	v1245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1235)), 0, 1))) = uint8(v1245)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 1))) = uint8(v1244)
	v1248 = int32(1)
	v1249 = v1235 + v1248
	v1251 = v1237 - v1248
	if base.Ui32(v1249) < base.Ui32(v1251) {
		v1235 = v1249
		v1237 = v1251
		goto L259
	} else {
		goto L261
	}
L260:
	;
	goto L221
L261:
	;
	goto L260
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 8, 4))) = v1046
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1019)), 0, 4))) = v1275 - l2
	goto L210
L263:
	;
	if base.Ui32(v21) <= base.Ui32(v1043) {
		v1275 = v1043
		goto L262
	} else {
		goto L264
	}
L264:
	;
	v1272 = v21 - v1043
	if v1272 != 0 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	base.MemoryFill(m, v1043, int32(0), v1272)
	goto L267
L266:
	;
	goto L267
L267:
	;
	v1275 = v21
	goto L262
L268:
	;
	v1290 = int32(2)
	goto L270
L269:
	;
	v1290 = int32(0)
	goto L270
L270:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1282 | (v1290 | v1012)
	m.G0 = v18 + int32(16)
	return
}
func F_my_strnxfrm_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = l4
	v17 = l2 + l3
	F_my_strnxfrm_mb_internal(m, v12+int32(16), l1, l2, v17, v12+int32(28), l5, l6)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
		F_my_strxfrm_pad_desc_and_reverse(m, v12+int32(4), l1, l2, l2+v24, v17, v26, l7)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v33 | v34
			m.G0 = v12 + int32(32)
			return
		}
	}
}
func F_my_strnxfrm_nopad_utf8mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224, v224__h uint64
	_, _ = v224, v224__h
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v301, v301__h uint64
	_, _ = v301, v301__h
	var v303, v303__h uint64
	_, _ = v303, v303__h
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v305, v305__h uint64
	_, _ = v305, v305__h
	var v309, v309__h uint64
	_, _ = v309, v309__h
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	v9 = int32(0)
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l4
	v15 = l2 + l3
	v17 = v12 + int32(12)
	v18 = l5 + l6
	v25 = m.G0
	v27 = v25 - v11
	m.G0 = v27
	if base.Ui32(v15) <= base.Ui32(l2) {
		v131 = l2
		v132 = l5
		v135 = v9
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v150 = l2 + v149
	if l7&int32(64) == int32(0) {
		v172 = v150
		goto L33
	} else {
		goto L34
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v132 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v131 - l2
	if base.Ui32(v132) < base.Ui32(v18) {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v37 = v30
	v38 = l2
	v39 = l5
	v42 = v9
	goto L4
L4:
	;
	if v37 == int32(0) {
		v131 = v38
		v132 = v39
		v135 = v42
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v131 = v117
	v132 = v115
	v135 = v122
	goto L2
L6:
	;
	if base.Ui32(v18) <= base.Ui32(v39) {
		v131 = v38
		v132 = v39
		v135 = v42
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v46 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if int32(0) <= v46 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v120 = v118 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v120
	v122 = v116 | v42
	if base.Ui32(v117) < base.Ui32(v15) {
		v37 = v120
		v38 = v117
		v39 = v115
		v42 = v122
		goto L4
	} else {
		goto L29
	}
L9:
	;
	v115 = v110
	v116 = v111
	v117 = v38 + int32(2)
	goto L8
L10:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46<<(uint(int32(1))%32))), 8966560, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v51
	v54 = int32(base.Ui32(v51) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v54)
	v56 = int32(2)
	if v15-v38 < v56 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v71 = F_my_mb_wc_utf8mb4_quick(m, v27+int32(12), v39, v18)
	mBase = m.M
	if v71 <= int32(0) {
		v131 = v38
		v132 = v39
		v135 = v42
		goto L2
	} else {
		goto L19
	}
L13:
	;
	v61 = v56
	goto L15
L14:
	;
	v61 = int32(0)
	goto L15
L15:
	;
	v62 = int32(1)
	v63 = v39 + v62
	v65 = v38 + v62
	if base.Ui32(v15) <= base.Ui32(v65) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v115 = v63
	v116 = v61
	v117 = v65
	goto L8
L17:
	;
	goto L18
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))) = uint8(v67)
	v110 = v63
	v111 = v61
	goto L9
L19:
	;
	v74 = v39 + v71
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	if base.Ui32(int32(65535)) < base.Ui32(v76) {
		v93 = int32(65533)
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v93
	v96 = int32(base.Ui32(v93) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v96)
	v98 = int32(2)
	if v15-v38 < v98 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v76)>>(uint(int32(6))%32))&int32(67108860))), 18129440, 4)))
	if v83 == int32(0) {
		v93 = v76
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v76&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v93 = v91
	goto L20
L23:
	;
	v103 = v98
	goto L25
L24:
	;
	v103 = int32(0)
	goto L25
L25:
	;
	v105 = v38 + int32(1)
	if base.Ui32(v15) <= base.Ui32(v105) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v115 = v74
	v116 = v103
	v117 = v105
	goto L8
L27:
	;
	goto L28
L28:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))) = uint8(v107)
	v110 = v74
	v111 = v103
	goto L9
L29:
	;
	goto L5
L30:
	;
	v143 = int32(2)
	goto L32
L31:
	;
	v143 = int32(0)
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v143 | v135
	m.G0 = v27 + int32(16)
	goto L1
L33:
	;
	v181 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L47
	} else {
		goto L48
	}
L34:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v155 == int32(0) {
		v172 = v150
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v158 = l3 - v149
	v160 = v155 << (uint(int32(1)) % 32)
	if base.Ui32(v158) < base.Ui32(v160) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v162 | int32(1)
	goto L38
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v158) < base.Ui32(v160) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v167 = v158
	goto L41
L40:
	;
	v167 = v160
	goto L41
L41:
	;
	if v167 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	base.MemoryFill(m, v150, int32(0), v167)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v172 = v167 + v150
	goto L33
L45:
	;
	if l7&int32(128) == int32(0) {
		v360 = v172
		goto L88
	} else {
		goto L89
	}
L46:
	;
	goto L45
L47:
	;
	if v181 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	if v181 == int32(0) {
		goto L46
	} else {
		goto L69
	}
L50:
	;
	v185 = v172 - int32(1)
	if base.Ui32(v185) < base.Ui32(l2) {
		goto L46
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	if base.Ui32(v172) <= base.Ui32(l2) {
		goto L46
	} else {
		goto L57
	}
L53:
	;
	v187 = l2
	v191 = v185
	goto L54
L54:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v197 = int32(-1)
	v198 = v196 ^ v197
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))) = uint8(v198)
	v201 = v195 ^ v197
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))) = uint8(v201)
	v203 = int32(1)
	v204 = v187 + v203
	v206 = v191 - v203
	if base.Ui32(v204) <= base.Ui32(v206) {
		v187 = v204
		v191 = v206
		goto L54
	} else {
		goto L56
	}
L55:
	;
	goto L46
L56:
	;
	goto L55
L57:
	;
	v209 = v172 - l2
	if base.Ui32(v209) < base.Ui32(int32(16)) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v245 = v237
	goto L66
L59:
	;
	v237 = l2
	goto L58
L60:
	;
	goto L61
L61:
	;
	v213 = v209 & int32(-16)
	v215 = l2
	v217 = v213
	goto L62
L62:
	;
	v223 = int32(0)
	base.Simd_p_fx3(m, v215)
	v228 = int32(16)
	v231 = v217 - v228
	if v231 != 0 {
		v215 = v215 + v228
		v217 = v231
		goto L62
	} else {
		goto L64
	}
L63:
	;
	if v209 == v213 {
		goto L46
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v237 = l2 + v213
	goto L58
L66:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))))
	v251 = v249 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v251)
	v254 = v245 + int32(1)
	if v254 != v172 {
		v245 = v254
		goto L66
	} else {
		goto L68
	}
L67:
	;
	goto L46
L68:
	;
	goto L67
L69:
	;
	v259 = v172 - int32(1)
	if base.Ui32(v259) <= base.Ui32(l2) {
		goto L46
	} else {
		goto L70
	}
L70:
	;
	v264 = v172 - int32(2)
	v266 = l2 + int32(1)
	if base.Ui32(v266) < base.Ui32(v264) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v328 = v320
	v331 = v323
	goto L85
L72:
	;
	v268 = v264
	goto L74
L73:
	;
	v268 = v266
	goto L74
L74:
	;
	v269 = l2 ^ int32(-1) + v268
	v271 = base.B2i32(v269 != int32(0))
	v273 = int32(1)
	v275 = int32(base.Ui32(v269-v271)>>(uint(v273)%32)) + v271
	v277 = v275 + v273
	if base.Ui32(v277) < base.Ui32(int32(32)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v320 = l2
	v323 = v259
	goto L71
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(v172) <= base.Ui32(l2) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v289 = v277 & int32(-16)
	v292 = l2
	v294 = v172 - int32(16)
	v295 = v289
	goto L81
L79:
	;
	if base.Ui32(v266+v275) <= base.Ui32(v172+(v275^int32(-1))) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v320 = l2
	v323 = v259
	goto L71
L81:
	;
	v300 = int32(0)
	v304, v304__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v294, v292, v304, v304__h)
	v312 = int32(16)
	v317 = v295 - v312
	if v317 != 0 {
		v292 = v292 + v312
		v294 = v294 - v312
		v295 = v317
		goto L81
	} else {
		goto L83
	}
L82:
	;
	if v277 == v289 {
		goto L46
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	v320 = l2 + v289
	v323 = v259 - v289
	goto L71
L85:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v336)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v335)
	v339 = int32(1)
	v340 = v328 + v339
	v342 = v331 - v339
	if base.Ui32(v340) < base.Ui32(v342) {
		v328 = v340
		v331 = v342
		goto L85
	} else {
		goto L87
	}
L86:
	;
	goto L46
L87:
	;
	goto L86
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v360 - l2
	m.G0 = v12 + int32(16)
	return
L89:
	;
	if base.Ui32(v15) <= base.Ui32(v172) {
		v360 = v172
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v357 = v15 - v172
	if v357 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	base.MemoryFill(m, v172, int32(0), v357)
	goto L93
L92:
	;
	goto L93
L93:
	;
	v360 = v15
	goto L88
}
func F_my_strnxfrm_utf8mb3_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v243 int32
	_ = v243
	var v252 int32
	_ = v252
	var v260 int32
	_ = v260
	var v272 int32
	_ = v272
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v334, v334__h uint64
	_, _ = v334, v334__h
	var v335, v335__h uint64
	_, _ = v335, v335__h
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v411, v411__h uint64
	_, _ = v411, v411__h
	var v413, v413__h uint64
	_, _ = v413, v413__h
	var v414, v414__h uint64
	_, _ = v414, v414__h
	var v415, v415__h uint64
	_, _ = v415, v415__h
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v470 int32
	_ = v470
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	v9 = int32(0)
	v17 = l5 + l6
	v18 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v177 - l5
	if base.Ui32(v177) < base.Ui32(v17) {
		goto L45
	} else {
		goto L46
	}
L2:
	;
	v177 = l5
	v179 = l2
	v180 = l4
	v187 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102820, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102816, 0, 4)))
	v26 = l5
	v28 = l2
	v29 = l4
	v36 = v9
	goto L5
L5:
	;
	if v29 == int32(0) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v177 = v166
	v179 = v171
	v180 = v173
	v187 = v174
	goto L1
L7:
	;
	if base.Ui32(v17) <= base.Ui32(v26) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v46 = v44 & int32(255)
	if int32(0) <= v44 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v173 = v29 - int32(1)
	v174 = v168 | v36
	if base.Ui32(v171) < base.Ui32(v18) {
		v26 = v166
		v28 = v171
		v29 = v173
		v36 = v174
		goto L5
	} else {
		goto L44
	}
L10:
	;
	v166 = v159
	v168 = v161
	v171 = v28 + int32(2)
	goto L9
L11:
	;
	if base.Ui32(v24) < base.Ui32(v46) {
		v57 = v46
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v44) < base.Ui32(int32(-62)) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L23
	}
L14:
	;
	v60 = v26 + int32(1)
	v62 = int32(base.Ui32(v57) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v62)
	v64 = int32(2)
	if v18-v28 < v64 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v50 == int32(0) {
		v57 = v46
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v46<<(uint(int32(3))%32))), 0, 4)))
	v57 = v56
	goto L14
L17:
	;
	v69 = v64
	goto L19
L18:
	;
	v69 = int32(0)
	goto L19
L19:
	;
	v71 = v28 + int32(1)
	if base.Ui32(v18) <= base.Ui32(v71) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v166 = v60
	v168 = v69
	v171 = v71
	goto L9
L21:
	;
	goto L22
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v57)
	v159 = v60
	v161 = v69
	goto L10
L23:
	;
	if base.Ui32(v44) <= base.Ui32(int32(-33)) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if base.Ui32(v24) < base.Ui32(v123) {
		v143 = v123
		goto L35
	} else {
		goto L36
	}
L25:
	;
	if base.Ui32(v17) < base.Ui32(v26+int32(2)) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v44) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L30
	}
L28:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	v85 = (v81 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v85) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v123 = v46<<(uint(int32(6))%32)&int32(1984) | v85
	v127 = int32(2)
	goto L24
L30:
	;
	if base.Ui32(v17) < base.Ui32(v26+int32(3)) {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1, 1))))
	if int32(-65) < v99 {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v102 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2, 1))))
	if int32(-65) < v102 {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L33
	}
L33:
	;
	if base.B2i32(v44 == int32(-32))&base.B2i32(base.Ui32(v99) < base.Ui32(int32(-96))) != 0 {
		v177 = v26
		v179 = v28
		v180 = v29
		v187 = v36
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v110 = int32(63)
	v123 = v102&v110 | (v46<<(uint(int32(12))%32)&int32(61440) | v99&v110<<(uint(int32(6))%32))
	v127 = int32(3)
	goto L24
L35:
	;
	v145 = v26 + v127
	v147 = int32(base.Ui32(v143) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v147)
	v149 = int32(2)
	if v18-v28 < v149 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(base.Ui32(v123)>>(uint(int32(6))%32))&int32(1020))), 0, 4)))
	if v134 == int32(0) {
		v143 = v123
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v123&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v143 = v142
	goto L35
L38:
	;
	v154 = v149
	goto L40
L39:
	;
	v154 = int32(0)
	goto L40
L40:
	;
	v156 = v28 + int32(1)
	if base.Ui32(v18) <= base.Ui32(v156) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v166 = v145
	v168 = v154
	v171 = v156
	goto L9
L42:
	;
	goto L43
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))) = uint8(v143)
	v159 = v145
	v161 = v154
	goto L10
L44:
	;
	goto L6
L45:
	;
	v197 = int32(2)
	goto L47
L46:
	;
	v197 = int32(0)
	goto L47
L47:
	;
	v198 = v197 | v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v198
	if l7&int32(64) == int32(0) {
		v272 = v179
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v291 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L65
	} else {
		goto L66
	}
L49:
	;
	if v180 == int32(0) {
		v272 = v179
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if base.Ui32(v179) < base.Ui32(v18) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v210 = v179
	v218 = v180 - int32(1)
	goto L54
L52:
	;
	v252 = v179
	v260 = v198
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v260 | base.B2i32(base.Ui32(v18-v179) < base.Ui32(v180<<(uint(int32(1))%32)))
	v272 = v179 + (v252 - v179)
	goto L48
L54:
	;
	v225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v225)
	v228 = v210 + int32(1)
	if base.Ui32(v228) < base.Ui32(v18) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v252 = v234
	v260 = v243
	goto L53
L56:
	;
	v230 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1, 1))) = uint8(v230)
	v234 = v210 + int32(2)
	goto L58
L57:
	;
	v234 = v228
	goto L58
L58:
	;
	if base.Ui32(v234) < base.Ui32(v18) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v218 != int32(0) {
		v210 = v234
		v218 = v218 - int32(1)
		goto L54
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	goto L55
L62:
	;
	goto L61
L63:
	;
	if l7&int32(128) == int32(0) {
		goto L107
	} else {
		goto L108
	}
L64:
	;
	goto L63
L65:
	;
	if v291 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	if v291 == int32(0) {
		goto L64
	} else {
		goto L87
	}
L68:
	;
	v295 = v272 - int32(1)
	if base.Ui32(v295) < base.Ui32(l2) {
		goto L64
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v272) <= base.Ui32(l2) {
		goto L64
	} else {
		goto L75
	}
L71:
	;
	v297 = l2
	v301 = v295
	goto L72
L72:
	;
	v305 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v307 = int32(-1)
	v308 = v306 ^ v307
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v308)
	v311 = v305 ^ v307
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v311)
	v313 = int32(1)
	v314 = v297 + v313
	v316 = v301 - v313
	if base.Ui32(v314) <= base.Ui32(v316) {
		v297 = v314
		v301 = v316
		goto L72
	} else {
		goto L74
	}
L73:
	;
	goto L64
L74:
	;
	goto L73
L75:
	;
	v319 = v272 - l2
	if base.Ui32(v319) < base.Ui32(int32(16)) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v355 = v347
	goto L84
L77:
	;
	v347 = l2
	goto L76
L78:
	;
	goto L79
L79:
	;
	v323 = v319 & int32(-16)
	v325 = l2
	v327 = v323
	goto L80
L80:
	;
	v333 = int32(0)
	base.Simd_p_fx3(m, v325)
	v338 = int32(16)
	v341 = v327 - v338
	if v341 != 0 {
		v325 = v325 + v338
		v327 = v341
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v319 == v323 {
		goto L64
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v347 = l2 + v323
	goto L76
L84:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
	v361 = v359 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v361)
	v364 = v355 + int32(1)
	if v364 != v272 {
		v355 = v364
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L64
L86:
	;
	goto L85
L87:
	;
	v369 = v272 - int32(1)
	if base.Ui32(v369) <= base.Ui32(l2) {
		goto L64
	} else {
		goto L88
	}
L88:
	;
	v374 = v272 - int32(2)
	v376 = l2 + int32(1)
	if base.Ui32(v376) < base.Ui32(v374) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v438 = v430
	v441 = v433
	goto L103
L90:
	;
	v378 = v374
	goto L92
L91:
	;
	v378 = v376
	goto L92
L92:
	;
	v379 = l2 ^ int32(-1) + v378
	v381 = base.B2i32(v379 != int32(0))
	v383 = int32(1)
	v385 = int32(base.Ui32(v379-v381)>>(uint(v383)%32)) + v381
	v387 = v385 + v383
	if base.Ui32(v387) < base.Ui32(int32(32)) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v430 = l2
	v433 = v369
	goto L89
L94:
	;
	goto L95
L95:
	;
	if base.Ui32(v272) <= base.Ui32(l2) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v399 = v387 & int32(-16)
	v402 = l2
	v404 = v272 - int32(16)
	v405 = v399
	goto L99
L97:
	;
	if base.Ui32(v376+v385) <= base.Ui32(v272+(v385^int32(-1))) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v430 = l2
	v433 = v369
	goto L89
L99:
	;
	v410 = int32(0)
	v414, v414__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v404, v402, v414, v414__h)
	v422 = int32(16)
	v427 = v405 - v422
	if v427 != 0 {
		v402 = v402 + v422
		v404 = v404 - v422
		v405 = v427
		goto L99
	} else {
		goto L101
	}
L100:
	;
	if v387 == v399 {
		goto L64
	} else {
		goto L102
	}
L101:
	;
	goto L100
L102:
	;
	v430 = l2 + v399
	v433 = v369 - v399
	goto L89
L103:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 1))))
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 1))) = uint8(v446)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))) = uint8(v445)
	v449 = int32(1)
	v450 = v438 + v449
	v452 = v441 - v449
	if base.Ui32(v450) < base.Ui32(v452) {
		v438 = v450
		v441 = v452
		goto L103
	} else {
		goto L105
	}
L104:
	;
	goto L64
L105:
	;
	goto L104
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v495 - l2
	return
L107:
	;
	v495 = v272
	goto L106
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v18) <= base.Ui32(v272) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v495 = v272
	goto L106
L111:
	;
	goto L112
L112:
	;
	v470 = v272
	goto L113
L113:
	;
	v483 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 1))) = uint8(v483)
	v486 = v470 + int32(1)
	if base.Ui32(v486) < base.Ui32(v18) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v495 = v492
	goto L106
L115:
	;
	v488 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 1, 1))) = uint8(v488)
	v492 = v470 + int32(2)
	goto L117
L116:
	;
	v492 = v486
	goto L117
L117:
	;
	if base.Ui32(v492) < base.Ui32(v18) {
		v470 = v492
		goto L113
	} else {
		goto L118
	}
L118:
	;
	goto L114
}
func F_my_strnxfrm_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v174 int32
	_ = v174
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v304 int32
	_ = v304
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v359 int32
	_ = v359
	var v371 int32
	_ = v371
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v510, v510__h uint64
	_, _ = v510, v510__h
	var v512, v512__h uint64
	_, _ = v512, v512__h
	var v513, v513__h uint64
	_, _ = v513, v513__h
	var v514, v514__h uint64
	_, _ = v514, v514__h
	var v518, v518__h uint64
	_, _ = v518, v518__h
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v569 int32
	_ = v569
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	v9 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = l5 + l6
	v22 = l2 + l3
	if l3 == v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v271 - l5
	if base.Ui32(v271) < base.Ui32(v21) {
		goto L69
	} else {
		goto L70
	}
L2:
	;
	v271 = l5
	v273 = l2
	v274 = l4
	v280 = v9
	goto L1
L3:
	;
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102820, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 9102816, 0, 4)))
	v30 = l5
	v32 = l2
	v33 = l4
	v39 = v9
	goto L5
L5:
	;
	if v33 == int32(0) {
		v271 = v30
		v273 = v32
		v274 = v33
		v280 = v39
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v271 = v261
	v273 = v262
	v274 = v267
	v280 = v268
	goto L1
L7:
	;
	if base.Ui32(v21) <= base.Ui32(v30) {
		v271 = v30
		v273 = v32
		v274 = v33
		v280 = v39
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if int32(0) <= v48 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v267 = v33 - int32(1)
	v268 = v39 | v264
	if base.Ui32(v262) < base.Ui32(v22) {
		v30 = v261
		v32 = v262
		v33 = v267
		v39 = v268
		goto L5
	} else {
		goto L68
	}
L10:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))) = uint8(v257)
	v261 = v252
	v262 = v254 + int32(1)
	v264 = v255
	goto L9
L11:
	;
	if base.Ui32(v28) < base.Ui32(v48) {
		v59 = v48
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v86 = int32(0)
	if base.Ui32(v21) <= base.Ui32(v30) {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v59
	v63 = int32(base.Ui32(v59) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v63)
	v66 = v30 + int32(1)
	v67 = int32(2)
	if v22-v32 <= v67 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v52 == int32(0) {
		v59 = v48
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v48<<(uint(int32(3))%32))), 0, 4)))
	v59 = v58
	goto L14
L17:
	;
	v72 = v67
	goto L19
L18:
	;
	v72 = int32(0)
	goto L19
L19:
	;
	v74 = v32 + int32(1)
	if base.Ui32(v74) < base.Ui32(v22) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v78 = int32(base.Ui32(v76) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v78)
	v82 = v32 + int32(2)
	goto L22
L21:
	;
	v82 = v74
	goto L22
L22:
	;
	if base.Ui32(v82) < base.Ui32(v22) {
		v252 = v66
		v254 = v82
		v255 = v72
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v261 = v66
	v262 = v82
	v264 = v72
	goto L9
L24:
	;
	if v209 <= int32(0) {
		v271 = v30
		v273 = v32
		v274 = v33
		v280 = v39
		goto L1
	} else {
		goto L57
	}
L25:
	;
	v209 = int32(-101)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v94 = v92 & int32(255)
	if int32(0) <= v92 {
		v194 = v94
		v196 = int32(1)
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v209 = v201
	goto L24
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(12))), 0, 4))) = v194
	v201 = v196
	goto L28
L30:
	;
	if base.Ui32(v92) < base.Ui32(int32(-62)) {
		v201 = v86
		goto L28
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32(v92) <= base.Ui32(int32(-33)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if base.Ui32(v21) < base.Ui32(v30+int32(2)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	if base.Ui32(v92) <= base.Ui32(int32(-17)) {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	v209 = int32(-102)
	goto L24
L36:
	;
	goto L37
L37:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	v110 = (v106 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v110) {
		v201 = v86
		goto L28
	} else {
		goto L38
	}
L38:
	;
	v194 = v94<<(uint(int32(6))%32)&int32(1984) | v110
	v196 = int32(2)
	goto L29
L39:
	;
	if base.Ui32(v21) < base.Ui32(v30+int32(3)) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v92) {
		v201 = v86
		goto L28
	} else {
		goto L48
	}
L42:
	;
	v209 = int32(-103)
	goto L24
L43:
	;
	goto L44
L44:
	;
	v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	if int32(-65) < v125 {
		v201 = v86
		goto L28
	} else {
		goto L45
	}
L45:
	;
	v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	if int32(-65) < v128 {
		v201 = v86
		goto L28
	} else {
		goto L46
	}
L46:
	;
	if base.B2i32(v92 == int32(-32))&base.B2i32(base.Ui32(v125) < base.Ui32(int32(-96))) != 0 {
		v201 = v86
		goto L28
	} else {
		goto L47
	}
L47:
	;
	v136 = int32(63)
	v194 = v128&v136 | (v94<<(uint(int32(12))%32)&int32(61440) | v125&v136<<(uint(int32(6))%32))
	v196 = int32(3)
	goto L29
L48:
	;
	if base.Ui32(v21) < base.Ui32(v30+int32(4)) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v209 = int32(-104)
	goto L24
L50:
	;
	goto L51
L51:
	;
	v155 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
	if int32(-65) < v155 {
		v201 = v86
		goto L28
	} else {
		goto L52
	}
L52:
	;
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
	if int32(-65) < v158 {
		v201 = v86
		goto L28
	} else {
		goto L53
	}
L53:
	;
	v161 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3, 1))))
	if int32(-65) < v161 {
		v201 = v86
		goto L28
	} else {
		goto L54
	}
L54:
	;
	if base.B2i32(v92 == int32(-16))&base.B2i32(base.Ui32(v155) < base.Ui32(int32(-112))) != 0 {
		v201 = v86
		goto L28
	} else {
		goto L55
	}
L55:
	;
	if base.B2i32(v92 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v155)) != 0 {
		v201 = v86
		goto L28
	} else {
		goto L56
	}
L56:
	;
	v174 = int32(63)
	v194 = v161&v174 | (v94<<(uint(int32(18))%32)&int32(1835008) | v155&v174<<(uint(int32(12))%32) | v158&v174<<(uint(int32(6))%32))
	v196 = int32(4)
	goto L29
L57:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v28) < base.Ui32(v212) {
		v228 = v212
		goto L58
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v228
	v232 = int32(base.Ui32(v228) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v232)
	v234 = v30 + v209
	v235 = int32(2)
	if v22-v32 <= v235 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(base.Ui32(v212)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v219 == int32(0) {
		v228 = v212
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+v212&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v228 = v227
	goto L58
L61:
	;
	v240 = v235
	goto L63
L62:
	;
	v240 = int32(0)
	goto L63
L63:
	;
	v242 = v32 + int32(1)
	if base.Ui32(v242) < base.Ui32(v22) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v246 = int32(base.Ui32(v244) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v246)
	v250 = v32 + int32(2)
	goto L66
L65:
	;
	v250 = v242
	goto L66
L66:
	;
	if base.Ui32(v22) <= base.Ui32(v250) {
		v261 = v234
		v262 = v250
		v264 = v240
		goto L9
	} else {
		goto L67
	}
L67:
	;
	v252 = v234
	v254 = v250
	v255 = v240
	goto L10
L68:
	;
	goto L6
L69:
	;
	v291 = int32(2)
	goto L71
L70:
	;
	v291 = int32(0)
	goto L71
L71:
	;
	v292 = v291 | v280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v292
	if l7&int32(64) == int32(0) {
		v371 = v273
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v390 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L93
	} else {
		goto L94
	}
L73:
	;
	if v274 == int32(0) {
		v371 = v273
		goto L72
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(v273) < base.Ui32(v22) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v304 = v273
	v313 = v274 - int32(1)
	goto L78
L76:
	;
	v344 = v273
	v359 = v292
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v359 | base.B2i32(base.Ui32(v22-v273) < base.Ui32(v274*int32(3)))
	v371 = v273 + (v344 - v273)
	goto L72
L78:
	;
	v319 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))) = uint8(v319)
	v322 = v304 + int32(1)
	if base.Ui32(v322) < base.Ui32(v22) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v344 = v334
	v359 = v342
	goto L77
L80:
	;
	if base.Ui32(v334) < base.Ui32(v22) {
		goto L87
	} else {
		goto L88
	}
L81:
	;
	v324 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 1, 1))) = uint8(v324)
	v328 = v304 + int32(2)
	goto L83
L82:
	;
	v328 = v322
	goto L83
L83:
	;
	if base.Ui32(v22) <= base.Ui32(v328) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v334 = v328
	goto L80
L85:
	;
	goto L86
L86:
	;
	v330 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v330)
	v334 = v328 + int32(1)
	goto L80
L87:
	;
	if v313 != int32(0) {
		v304 = v334
		v313 = v313 - int32(1)
		goto L78
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L79
L90:
	;
	goto L89
L91:
	;
	if l7&int32(128) == int32(0) {
		v602 = v371
		goto L134
	} else {
		goto L135
	}
L92:
	;
	goto L91
L93:
	;
	if v390 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	goto L95
L95:
	;
	if v390 == int32(0) {
		goto L92
	} else {
		goto L115
	}
L96:
	;
	v394 = v371 - int32(1)
	if base.Ui32(v394) < base.Ui32(l2) {
		goto L92
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	if base.Ui32(v371) <= base.Ui32(l2) {
		goto L92
	} else {
		goto L103
	}
L99:
	;
	v396 = l2
	v400 = v394
	goto L100
L100:
	;
	v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))))
	v405 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v406 = int32(-1)
	v407 = v405 ^ v406
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))) = uint8(v407)
	v410 = v404 ^ v406
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))) = uint8(v410)
	v412 = int32(1)
	v413 = v396 + v412
	v415 = v400 - v412
	if base.Ui32(v413) <= base.Ui32(v415) {
		v396 = v413
		v400 = v415
		goto L100
	} else {
		goto L102
	}
L101:
	;
	goto L92
L102:
	;
	goto L101
L103:
	;
	v418 = v371 - l2
	if base.Ui32(v418) < base.Ui32(int32(16)) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v454 = v446
	goto L112
L105:
	;
	v446 = l2
	goto L104
L106:
	;
	goto L107
L107:
	;
	v422 = v418 & int32(-16)
	v424 = l2
	v426 = v422
	goto L108
L108:
	;
	v432 = int32(0)
	base.Simd_p_fx3(m, v424)
	v437 = int32(16)
	v440 = v426 - v437
	if v440 != 0 {
		v424 = v424 + v437
		v426 = v440
		goto L108
	} else {
		goto L110
	}
L109:
	;
	if v418 == v422 {
		goto L92
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	v446 = l2 + v422
	goto L104
L112:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))))
	v460 = v458 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))) = uint8(v460)
	v463 = v454 + int32(1)
	if v463 != v371 {
		v454 = v463
		goto L112
	} else {
		goto L114
	}
L113:
	;
	goto L92
L114:
	;
	goto L113
L115:
	;
	v468 = v371 - int32(1)
	if base.Ui32(v468) <= base.Ui32(l2) {
		goto L92
	} else {
		goto L116
	}
L116:
	;
	v473 = v371 - int32(2)
	v475 = l2 + int32(1)
	if base.Ui32(v475) < base.Ui32(v473) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v537 = v529
	v540 = v532
	goto L131
L118:
	;
	v477 = v473
	goto L120
L119:
	;
	v477 = v475
	goto L120
L120:
	;
	v478 = l2 ^ int32(-1) + v477
	v480 = base.B2i32(v478 != int32(0))
	v482 = int32(1)
	v484 = int32(base.Ui32(v478-v480)>>(uint(v482)%32)) + v480
	v486 = v484 + v482
	if base.Ui32(v486) < base.Ui32(int32(32)) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v529 = l2
	v532 = v468
	goto L117
L122:
	;
	goto L123
L123:
	;
	if base.Ui32(v371) <= base.Ui32(l2) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v498 = v486 & int32(-16)
	v501 = l2
	v503 = v371 - int32(16)
	v504 = v498
	goto L127
L125:
	;
	if base.Ui32(v475+v484) <= base.Ui32(v371+(v484^int32(-1))) {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v529 = l2
	v532 = v468
	goto L117
L127:
	;
	v509 = int32(0)
	v513, v513__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v503, v501, v513, v513__h)
	v521 = int32(16)
	v526 = v504 - v521
	if v526 != 0 {
		v501 = v501 + v521
		v503 = v503 - v521
		v504 = v526
		goto L127
	} else {
		goto L129
	}
L128:
	;
	if v486 == v498 {
		goto L92
	} else {
		goto L130
	}
L129:
	;
	goto L128
L130:
	;
	v529 = l2 + v498
	v532 = v468 - v498
	goto L117
L131:
	;
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))))
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 1))) = uint8(v545)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 1))) = uint8(v544)
	v548 = int32(1)
	v549 = v537 + v548
	v551 = v540 - v548
	if base.Ui32(v549) < base.Ui32(v551) {
		v537 = v549
		v540 = v551
		goto L131
	} else {
		goto L133
	}
L132:
	;
	goto L92
L133:
	;
	goto L132
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v602 - l2
	m.G0 = v19 + int32(16)
	return
L135:
	;
	if base.Ui32(v22) <= base.Ui32(v371) {
		v602 = v371
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v569 = v371
	goto L137
L137:
	;
	v582 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))) = uint8(v582)
	v585 = v569 + int32(1)
	if base.Ui32(v585) < base.Ui32(v22) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	v602 = v597
	goto L134
L139:
	;
	if base.Ui32(v597) < base.Ui32(v22) {
		v569 = v597
		goto L137
	} else {
		goto L146
	}
L140:
	;
	v587 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 1, 1))) = uint8(v587)
	v591 = v569 + int32(2)
	goto L142
L141:
	;
	v591 = v585
	goto L142
L142:
	;
	if base.Ui32(v22) <= base.Ui32(v591) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v597 = v591
	goto L139
L144:
	;
	goto L145
L145:
	;
	v593 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 1))) = uint8(v593)
	v597 = v591 + int32(1)
	goto L139
L146:
	;
	goto L138
}
