package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnxfrm_big5_chinese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1030 int32
	_ = v1030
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
	F_my_strxfrm_pad_desc_and_reverse(m, v18+int32(4), l1, l2, v1009, v21, v1007, l7)
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L12
	} else {
		goto L210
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
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1006 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1023
	if base.Ui32(v1006) < base.Ui32(v20) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1030 = int32(2)
	goto L213
L212:
	;
	v1030 = int32(0)
	goto L213
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1022 | (v1030 | v1012)
	m.G0 = v18 + int32(16)
	return
}
func F_my_strnxfrm_tis620_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v219, v219__h uint64
	_, _ = v219, v219__h
	var v220, v220__h uint64
	_, _ = v220, v220__h
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v235 int32
	_ = v235
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314, v314__h uint64
	_, _ = v314, v314__h
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v317, v317__h uint64
	_, _ = v317, v317__h
	var v318, v318__h uint64
	_, _ = v318, v318__h
	var v322, v322__h uint64
	_, _ = v322, v322__h
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	if base.Ui32(l3) < base.Ui32(l6) {
		v21 = l3
	} else {
		v21 = l6
	}
	if v21 != 0 {
		base.MemoryCopy(m, l2, l5, v21)
	} else {
	}
	if v21 != 0 {
		v32 = l2
		v35 = v21
		v36 = int32(248)
		for {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
			v43 = base.I32_extend8_s(v42)
			if v43 < int32(0) {
				if base.Ui32((v43+int32(49))&int32(255)) < base.Ui32(int32(210)) {
					v54 = v36
				} else {
					v54 = v36 - int32(8)
				}
				if v35 == int32(1) {
					if base.Ui32(int32(5)) < base.Ui32((v43+int32(25))&int32(255)) {
						v102 = v54
						v104 = v35
						v105 = v102
						v108 = v32
					} else {
						v87 = v35 - int32(1)
						if v87 != 0 {
							base.MemoryCopy(m, v32, v32+int32(1), v87)
						} else {
						}
						v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42*int32(20)+int32(15846592))), 4, 1))))
						v94 = v54 + v91 - int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v21-int32(1))), 0, 1))) = uint8(v94)
						v104 = v35
						v105 = v54
						v108 = v32 - int32(1)
					}
				} else {
					if base.Ui32(int32(4)) < base.Ui32((v43+int32(32))&int32(255)) {
						if base.Ui32(int32(5)) < base.Ui32((v43+int32(25))&int32(255)) {
							v102 = v54
							v104 = v35
							v105 = v102
							v108 = v32
						} else {
							v87 = v35 - int32(1)
							if v87 != 0 {
								base.MemoryCopy(m, v32, v32+int32(1), v87)
							} else {
							}
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42*int32(20)+int32(15846592))), 4, 1))))
							v94 = v54 + v91 - int32(8)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v21-int32(1))), 0, 1))) = uint8(v94)
							v104 = v35
							v105 = v54
							v108 = v32 - int32(1)
						}
					} else {
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
						if base.Ui32((v63+int32(49))&int32(255)) < base.Ui32(int32(210)) {
							v102 = v54
							v104 = v35
							v105 = v102
							v108 = v32
						} else {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))) = uint8(v43)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v63)
							v72 = int32(1)
							v104 = v35 - v72
							v105 = v54
							v108 = v32 + v72
						}
					}
				}
			} else {
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 18508528, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v98)
				v102 = v36 - int32(8)
				v104 = v35
				v105 = v102
				v108 = v32
			}
			v109 = int32(1)
			v112 = v104 - v109
			if v112 != 0 {
				v32 = v108 + v109
				v35 = v112
				v36 = v105
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	if base.Ui32(v21) < base.Ui32(l4) {
		v129 = v21
	} else {
		v129 = l4
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v129
	v132 = v18 + int32(4)
	v133 = l2 + v129
	v134 = l2 + l3
	v135 = l4 - v129
	v136 = int32(0)
	if v135 == v136 {
		v159 = v133
		v162 = v136
	} else {
		if l7&int32(64) == int32(0) {
			v159 = v133
			v162 = v136
		} else {
			v149 = v134 - v133
			v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v151 = v150 * v135
			v152 = base.B2i32(base.Ui32(v149) < base.Ui32(v151))
			if base.Ui32(v149) < base.Ui32(v151) {
				v153 = v149
			} else {
				v153 = v151
			}
			if v153 == int32(0) {
				v159 = v133
				v162 = v152
			} else {
				if v153 != 0 {
					base.MemoryFill(m, v133, int32(0), v153)
				} else {
				}
				v159 = v133 + v153
				v162 = v152
			}
		}
	}
	v164 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		if v164 != 0 {
			v168 = v159 - int32(1)
			if base.Ui32(v168) < base.Ui32(l2) {
			} else {
				v175 = l2
				v177 = v168
				for {
					v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
					v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
					v186 = int32(-1)
					v187 = v185 ^ v186
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))) = uint8(v187)
					v190 = v184 ^ v186
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v190)
					v192 = int32(1)
					v193 = v175 + v192
					v195 = v177 - v192
					if base.Ui32(v193) <= base.Ui32(v195) {
						v175 = v193
						v177 = v195
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.Ui32(v159) <= base.Ui32(l2) {
			} else {
				v198 = v159 - l2
				if base.Ui32(int32(16)) <= base.Ui32(v198) {
					v202 = v198 & int32(-16)
					v205 = v202
					v209 = l2
					for {
						v218 = int32(0)
						base.Simd_p_fx3(m, v209)
						v223 = int32(16)
						v226 = v205 - v223
						if v226 != 0 {
							v205 = v226
							v209 = v209 + v223
							continue
						} else {
							break
						}
						break
					}
					if v198 == v202 {
					} else {
						v235 = l2 + v202
						v249 = v235
						for {
							v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
							v258 = v256 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v258)
							v261 = v249 + int32(1)
							if v261 != v159 {
								v249 = v261
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					v235 = l2
					v249 = v235
					for {
						v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
						v258 = v256 ^ int32(-1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v258)
						v261 = v249 + int32(1)
						if v261 != v159 {
							v249 = v261
							continue
						} else {
							break
						}
						break
					}
				}
			}
		}
	} else {
		if v164 == int32(0) {
		} else {
			v266 = v159 - int32(1)
			if base.Ui32(v266) <= base.Ui32(l2) {
			} else {
				v271 = v159 - int32(2)
				v273 = l2 + int32(1)
				if base.Ui32(v273) < base.Ui32(v271) {
					v275 = v271
				} else {
					v275 = v273
				}
				v276 = l2 ^ int32(-1) + v275
				v278 = base.B2i32(v276 != int32(0))
				v280 = int32(1)
				v282 = int32(base.Ui32(v276-v278)>>(uint(v280)%32)) + v278
				v284 = v282 + v280
				if base.Ui32(v284) < base.Ui32(int32(32)) {
					v337 = l2
					v339 = v266
					v351 = v337
					v353 = v339
					for {
						v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
						v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v361)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v360)
						v364 = int32(1)
						v365 = v351 + v364
						v367 = v353 - v364
						if base.Ui32(v365) < base.Ui32(v367) {
							v351 = v365
							v353 = v367
							continue
						} else {
							break
						}
						break
					}
				} else {
					if base.Ui32(v159) <= base.Ui32(l2) {
						v296 = v284 & int32(-16)
						v300 = v159 - int32(16)
						v307 = l2
						v308 = v296
						for {
							v313 = int32(0)
							v317, v317__h = 0x8090a0b0c0d0e0f, 0x1020304050607
							v314, v314__h, v316, v316__h, v318, v318__h, v322, v322__h = base.Simd_p_fx6(m, v300, v313, v307, v317, v317__h)
							v325 = int32(16)
							v330 = v308 - v325
							if v330 != 0 {
								v300 = v300 - v325
								v307 = v307 + v325
								v308 = v330
								continue
							} else {
								break
							}
							break
						}
						if v296 == v284 {
						} else {
							v337 = l2 + v296
							v339 = v266 - v296
							v351 = v337
							v353 = v339
							for {
								v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
								v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v361)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v360)
								v364 = int32(1)
								v365 = v351 + v364
								v367 = v353 - v364
								if base.Ui32(v365) < base.Ui32(v367) {
									v351 = v365
									v353 = v367
									continue
								} else {
									break
								}
								break
							}
						}
					} else {
						if base.Ui32(v282+v273) <= base.Ui32(v159+(v282^int32(-1))) {
							v296 = v284 & int32(-16)
							v300 = v159 - int32(16)
							v307 = l2
							v308 = v296
							for {
								v313 = int32(0)
								v317, v317__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v314, v314__h, v316, v316__h, v318, v318__h, v322, v322__h = base.Simd_p_fx6(m, v300, v313, v307, v317, v317__h)
								v325 = int32(16)
								v330 = v308 - v325
								if v330 != 0 {
									v300 = v300 - v325
									v307 = v307 + v325
									v308 = v330
									continue
								} else {
									break
								}
								break
							}
							if v296 == v284 {
							} else {
								v337 = l2 + v296
								v339 = v266 - v296
								v351 = v337
								v353 = v339
								for {
									v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
									v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v361)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v360)
									v364 = int32(1)
									v365 = v351 + v364
									v367 = v353 - v364
									if base.Ui32(v365) < base.Ui32(v367) {
										v351 = v365
										v353 = v367
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							v337 = l2
							v339 = v266
							v351 = v337
							v353 = v339
							for {
								v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
								v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v361)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 1))) = uint8(v360)
								v364 = int32(1)
								v365 = v351 + v364
								v367 = v353 - v364
								if base.Ui32(v365) < base.Ui32(v367) {
									v351 = v365
									v353 = v367
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
		}
	}
	if l7&int32(128) == int32(0) {
		v391 = v159
	} else {
		if base.Ui32(v134) <= base.Ui32(v159) {
			v391 = v159
		} else {
			v388 = v134 - v159
			if v388 != 0 {
				base.MemoryFill(m, v159, int32(0), v388)
			} else {
			}
			v391 = v134
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v391 - l2
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if l7&int32(128) == int32(0) {
		v411 = v399
	} else {
		if base.Ui32(l3) <= base.Ui32(v399) {
			v411 = v399
		} else {
			v405 = l3 - v399
			if v405 == int32(0) {
				v411 = l3
			} else {
				base.MemoryFill(m, l2+v399, int32(0), v405)
				v411 = l3
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v411
	if base.Ui32(v129) < base.Ui32(l6) {
		v417 = int32(2)
	} else {
		v417 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v398 | v417
	m.G0 = v18 + int32(16)
	return
}
func F_my_strnxfrm_utf8mb3_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v255 int32
	_ = v255
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311, v311__h uint64
	_, _ = v311, v311__h
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388, v388__h uint64
	_, _ = v388, v388__h
	var v390, v390__h uint64
	_, _ = v390, v390__h
	var v391, v391__h uint64
	_, _ = v391, v391__h
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v396, v396__h uint64
	_, _ = v396, v396__h
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v449 int32
	_ = v449
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	v9 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l4
	v18 = l2 + l3
	v20 = v15 + int32(12)
	v21 = l5 + l6
	if base.Ui32(v18) <= base.Ui32(l2) {
		v176 = l5
		v177 = l2
		v180 = v9
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v193 = l2 + v192
	if l7&int32(64) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v176 - l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v177 - l2
	if base.Ui32(v176) < base.Ui32(v21) {
		goto L41
	} else {
		goto L42
	}
L3:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v37 = v30
	v38 = l5
	v39 = l2
	v42 = v9
	goto L4
L4:
	;
	if v37 == int32(0) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v176 = v158
	v177 = v162
	v180 = v167
	goto L2
L6:
	;
	if base.Ui32(v21) <= base.Ui32(v38) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v49 = v47 & int32(255)
	if int32(0) <= v47 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v165 = v163 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v165
	v167 = v159 | v42
	if base.Ui32(v162) < base.Ui32(v18) {
		v37 = v165
		v38 = v158
		v39 = v162
		v42 = v167
		goto L4
	} else {
		goto L40
	}
L9:
	;
	v158 = v151
	v159 = v152
	v162 = v39 + int32(2)
	goto L8
L10:
	;
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(1))%32))), 8966560, 2))))
	v56 = int32(base.Ui32(v54) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v56)
	v58 = int32(2)
	if v18-v39 < v58 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if base.Ui32(v47) < base.Ui32(int32(-62)) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L19
	}
L13:
	;
	v63 = v58
	goto L15
L14:
	;
	v63 = int32(0)
	goto L15
L15:
	;
	v64 = int32(1)
	v65 = v38 + v64
	v67 = v39 + v64
	if base.Ui32(v18) <= base.Ui32(v67) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v158 = v65
	v159 = v63
	v162 = v67
	goto L8
L17:
	;
	goto L18
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v54)
	v151 = v65
	v152 = v63
	goto L9
L19:
	;
	if base.Ui32(v47) <= base.Ui32(int32(-33)) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v123 = v122 + v38
	v125 = int32(base.Ui32(v119) >> (uint(int32(8)) % 32))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125<<(uint(int32(2))%32))), 18129440, 4)))
	if v128 != 0 {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	if base.Ui32(v21) < base.Ui32(v38+int32(2)) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v47) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L26
	}
L24:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	v81 = (v77 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v81) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L25
	}
L25:
	;
	v119 = v49<<(uint(int32(6))%32)&int32(1984) | v81
	v122 = int32(2)
	goto L20
L26:
	;
	if base.Ui32(v21) < base.Ui32(v38+int32(3)) {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if int32(-65) < v95 {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L28
	}
L28:
	;
	v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if int32(-65) < v98 {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L29
	}
L29:
	;
	if base.B2i32(v47 == int32(-32))&base.B2i32(base.Ui32(v95) < base.Ui32(int32(-96))) != 0 {
		v176 = v38
		v177 = v39
		v180 = v42
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v106 = int32(63)
	v119 = v98&v106 | (v49<<(uint(int32(12))%32)&int32(61440) | v95&v106<<(uint(int32(6))%32))
	v122 = int32(3)
	goto L20
L31:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v119&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v137 = v134
	v138 = int32(base.Ui32(v134) >> (uint(int32(8)) % 32))
	goto L33
L32:
	;
	v137 = v119
	v138 = v125
	goto L33
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v138)
	v140 = int32(2)
	if v18-v39 < v140 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v145 = v140
	goto L36
L35:
	;
	v145 = int32(0)
	goto L36
L36:
	;
	v147 = v39 + int32(1)
	if base.Ui32(v18) <= base.Ui32(v147) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v158 = v123
	v159 = v145
	v162 = v147
	goto L8
L38:
	;
	goto L39
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1, 1))) = uint8(v137)
	v151 = v123
	v152 = v145
	goto L9
L40:
	;
	goto L5
L41:
	;
	v189 = int32(2)
	goto L43
L42:
	;
	v189 = int32(0)
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v189 | v180
	goto L1
L44:
	;
	v268 = l7 & int32(65536)
	if l7&int32(256) != 0 {
		goto L64
	} else {
		goto L65
	}
L45:
	;
	v255 = v193
	goto L44
L46:
	;
	goto L47
L47:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	if v198 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v255 = v193
	goto L44
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(l3) <= base.Ui32(v192) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v243 | base.B2i32(base.Ui32(l3-v192) < base.Ui32(v198<<(uint(int32(1))%32)))
	v255 = v236
	goto L44
L52:
	;
	v236 = v193
	goto L51
L53:
	;
	goto L54
L54:
	;
	v208 = v193
	v210 = v198 - int32(1)
	goto L55
L55:
	;
	v216 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))) = uint8(v216)
	v219 = v208 + int32(1)
	if base.Ui32(v219) < base.Ui32(v18) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v236 = v225
	goto L51
L57:
	;
	v221 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 1, 1))) = uint8(v221)
	v225 = v208 + int32(2)
	goto L59
L58:
	;
	v225 = v219
	goto L59
L59:
	;
	if base.Ui32(v18) <= base.Ui32(v225) {
		v236 = v225
		goto L51
	} else {
		goto L60
	}
L60:
	;
	if v210 != int32(0) {
		v208 = v225
		v210 = v210 - int32(1)
		goto L55
	} else {
		goto L61
	}
L61:
	;
	goto L56
L62:
	;
	if l7&int32(128) == int32(0) {
		goto L106
	} else {
		goto L107
	}
L63:
	;
	goto L62
L64:
	;
	if v268 != 0 {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L66
L66:
	;
	if v268 == int32(0) {
		goto L63
	} else {
		goto L86
	}
L67:
	;
	v272 = v255 - int32(1)
	if base.Ui32(v272) < base.Ui32(l2) {
		goto L63
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	if base.Ui32(v255) <= base.Ui32(l2) {
		goto L63
	} else {
		goto L74
	}
L70:
	;
	v274 = l2
	v278 = v272
	goto L71
L71:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))))
	v284 = int32(-1)
	v285 = v283 ^ v284
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v285)
	v288 = v282 ^ v284
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 1))) = uint8(v288)
	v290 = int32(1)
	v291 = v274 + v290
	v293 = v278 - v290
	if base.Ui32(v291) <= base.Ui32(v293) {
		v274 = v291
		v278 = v293
		goto L71
	} else {
		goto L73
	}
L72:
	;
	goto L63
L73:
	;
	goto L72
L74:
	;
	v296 = v255 - l2
	if base.Ui32(v296) < base.Ui32(int32(16)) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v332 = v324
	goto L83
L76:
	;
	v324 = l2
	goto L75
L77:
	;
	goto L78
L78:
	;
	v300 = v296 & int32(-16)
	v302 = l2
	v304 = v300
	goto L79
L79:
	;
	v310 = int32(0)
	base.Simd_p_fx3(m, v302)
	v315 = int32(16)
	v318 = v304 - v315
	if v318 != 0 {
		v302 = v302 + v315
		v304 = v318
		goto L79
	} else {
		goto L81
	}
L80:
	;
	if v296 == v300 {
		goto L63
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	v324 = l2 + v300
	goto L75
L83:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))))
	v338 = v336 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 1))) = uint8(v338)
	v341 = v332 + int32(1)
	if v341 != v255 {
		v332 = v341
		goto L83
	} else {
		goto L85
	}
L84:
	;
	goto L63
L85:
	;
	goto L84
L86:
	;
	v346 = v255 - int32(1)
	if base.Ui32(v346) <= base.Ui32(l2) {
		goto L63
	} else {
		goto L87
	}
L87:
	;
	v351 = v255 - int32(2)
	v353 = l2 + int32(1)
	if base.Ui32(v353) < base.Ui32(v351) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v415 = v407
	v418 = v410
	goto L102
L89:
	;
	v355 = v351
	goto L91
L90:
	;
	v355 = v353
	goto L91
L91:
	;
	v356 = l2 ^ int32(-1) + v355
	v358 = base.B2i32(v356 != int32(0))
	v360 = int32(1)
	v362 = int32(base.Ui32(v356-v358)>>(uint(v360)%32)) + v358
	v364 = v362 + v360
	if base.Ui32(v364) < base.Ui32(int32(32)) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v407 = l2
	v410 = v346
	goto L88
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(v255) <= base.Ui32(l2) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v376 = v364 & int32(-16)
	v379 = l2
	v381 = v255 - int32(16)
	v382 = v376
	goto L98
L96:
	;
	if base.Ui32(v353+v362) <= base.Ui32(v255+(v362^int32(-1))) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v407 = l2
	v410 = v346
	goto L88
L98:
	;
	v387 = int32(0)
	v391, v391__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v381, v379, v391, v391__h)
	v399 = int32(16)
	v404 = v382 - v399
	if v404 != 0 {
		v379 = v379 + v399
		v381 = v381 - v399
		v382 = v404
		goto L98
	} else {
		goto L100
	}
L99:
	;
	if v364 == v376 {
		goto L63
	} else {
		goto L101
	}
L100:
	;
	goto L99
L101:
	;
	v407 = l2 + v376
	v410 = v346 - v376
	goto L88
L102:
	;
	v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))) = uint8(v423)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))) = uint8(v422)
	v426 = int32(1)
	v427 = v415 + v426
	v429 = v418 - v426
	if base.Ui32(v427) < base.Ui32(v429) {
		v415 = v427
		v418 = v429
		goto L102
	} else {
		goto L104
	}
L103:
	;
	goto L63
L104:
	;
	goto L103
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v471 - l2
	m.G0 = v15 + int32(16)
	return
L106:
	;
	v471 = v255
	goto L105
L107:
	;
	goto L108
L108:
	;
	if base.Ui32(v18) <= base.Ui32(v255) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v471 = v255
	goto L105
L110:
	;
	goto L111
L111:
	;
	v449 = v255
	goto L112
L112:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v456)
	v459 = v449 + int32(1)
	if base.Ui32(v459) < base.Ui32(v18) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	v471 = v465
	goto L105
L114:
	;
	v461 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v461)
	v465 = v449 + int32(2)
	goto L116
L115:
	;
	v465 = v459
	goto L116
L116:
	;
	if base.Ui32(v465) < base.Ui32(v18) {
		v449 = v465
		goto L112
	} else {
		goto L117
	}
L117:
	;
	goto L113
}
