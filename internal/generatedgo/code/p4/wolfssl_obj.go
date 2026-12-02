package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_nid2obj(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_OBJ_nid2obj_ex(m, l0, int32(0))
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_wolfSSL_OBJ_obj2nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v214, v214__h uint64
	_, _ = v214, v214__h
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v396 int32
	_ = v396
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v2
	if l0 == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v463
L2:
	;
	v463 = int32(-1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if int32(0) < v19 {
		v463 = v19
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v22 = int32(-1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v30 = int32(0)
	v31 = m.G0
	v33 = v31 - int32(32)
	m.G0 = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 24, 4))) = v30
	v39, v39__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v33, v30, v39, v39__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4))) = v28
	v46 = F_GetASN_Items(m, int32(15938354), v33, int32(1), v30, v23, v10+int32(8), v29)
	mBase = m.M
	if v46 == v30 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v46 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v49
	goto L9
L8:
	;
	goto L9
L9:
	;
	m.G0 = v33 + int32(32)
	goto L6
L10:
	;
	if v46 != int32(-144) {
		v463 = v22
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	switch v238 {
	case 0:
		goto L85
	case 1:
		goto L84
	case 2:
		goto L83
	case 3:
		goto L81
	case 4:
		goto L80
	default:
		goto L69
	case 6:
		goto L79
	case 7:
		goto L78
	case 8:
		goto L77
	case 9:
		goto L76
	case 10:
		goto L75
	case 11:
		goto L74
	case 12:
		goto L72
	case 13:
		goto L71
	case 14:
		goto L73
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	goto L17
L14:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v123 = v117 + int32(1) + v122
	v124 = F_wolfSSL_Malloc(m, v123)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L34
	} else {
		goto L35
	}
L15:
	;
	goto L14
L16:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v58) {
		v89 = int32(4)
		goto L22
	} else {
		goto L23
	}
L17:
	;
	if base.Ui32(v58) < base.Ui32(int32(128)) {
		v117 = int32(1)
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L22:
	;
	goto L29
L23:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v58) {
		v89 = int32(3)
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if base.Ui32(v58) < base.Ui32(int32(256)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v88 = int32(1)
	goto L27
L26:
	;
	v88 = int32(2)
	goto L27
L27:
	;
	v89 = v88
	goto L22
L29:
	;
	goto L30
L30:
	;
	v117 = v89 + int32(1)
	goto L15
L34:
	;
	return int32(0)
L35:
	;
	if v124 == int32(0) {
		v463 = v22
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v131 = int32(0)
	if v124 == v131 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v194 != 0 {
		goto L57
	} else {
		goto L58
	}
L38:
	;
	v192 = v188 + int32(1)
	goto L37
L39:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v130) {
		v160 = int32(4)
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v136 = int32(1)
	if base.Ui32(v130) < base.Ui32(int32(128)) {
		v188 = v136
		goto L38
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v139 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))) = uint8(v139)
	v141 = int32(1)
	v143 = v124 + v141
	if base.Ui32(int32(127)) < base.Ui32(v130) {
		v147 = v141
		v148 = v143
		goto L39
	} else {
		goto L44
	}
L43:
	;
	v147 = v136
	v148 = v131
	goto L39
L44:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))) = uint8(v130)
	v188 = v141
	goto L38
L45:
	;
	if v124 != 0 {
		goto L51
	} else {
		goto L52
	}
L46:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v130) {
		v160 = int32(3)
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if base.Ui32(v130) < base.Ui32(int32(256)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v159 = int32(1)
	goto L50
L49:
	;
	v159 = int32(2)
	goto L50
L50:
	;
	v160 = v159
	goto L45
L51:
	;
	v162 = v160 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))) = uint8(v162)
	v166 = v147
	v167 = v160
	goto L54
L52:
	;
	goto L53
L53:
	;
	v188 = v160 + int32(1)
	goto L38
L54:
	;
	v170 = int32(255)
	v176 = int32(base.Ui32(v130) >> (uint(v167&v170<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v148)), 0, 1))) = uint8(v176)
	v178 = int32(1)
	v179 = v166 + v178
	v181 = v167 - v178
	if v181&v170 != 0 {
		v166 = v179
		v167 = v181
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v188 = v179
	goto L38
L56:
	;
	goto L55
L57:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryCopy(m, v124+v192, v196, v194)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v198 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v198
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v206 = m.G0
	v208 = v206 - int32(32)
	m.G0 = v208
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 24, 4))) = v198
	v214, v214__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v208, v198, v214, v214__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 16, 4))) = v204
	v221 = F_GetASN_Items(m, int32(15938354), v208, int32(1), v198, v124, v10+int32(8), v123)
	mBase = m.M
	if v221 == v198 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	F_wolfSSL_Free(m, v124)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L34
	} else {
		goto L64
	}
L61:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(12))), 0, 4))) = v224
	goto L63
L62:
	;
	goto L63
L63:
	;
	m.G0 = v208 + int32(32)
	goto L60
L64:
	;
	if v221 < int32(0) {
		v463 = v22
		goto L1
	} else {
		goto L65
	}
L65:
	;
	goto L12
L66:
	;
	v463 = v461
	goto L1
L67:
	;
	v461 = int32(18)
	goto L66
L68:
	;
	v461 = v457
	goto L66
L69:
	;
	v424 = int32(0)
	goto L236
L70:
	;
	if v237 == int32(826901527) {
		goto L67
	} else {
		goto L231
	}
L71:
	;
	if v237 <= int32(33260063) {
		goto L217
	} else {
		goto L218
	}
L72:
	;
	switch v237 - int32(2142468823) {
	case 0, 12:
		v457 = v237
		goto L68
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L69
	default:
		goto L215
	}
L73:
	;
	if base.Ui32(int32(3)) <= base.Ui32(v237-int32(1)) {
		goto L69
	} else {
		goto L214
	}
L74:
	;
	v396 = int32(2092332078)
	if v237 != v396 {
		goto L69
	} else {
		goto L213
	}
L75:
	;
	if v237 <= int32(117571885) {
		goto L202
	} else {
		goto L203
	}
L76:
	;
	if v237 != int32(17367342) {
		goto L69
	} else {
		goto L201
	}
L77:
	;
	if v237 != int32(14622122) {
		goto L69
	} else {
		goto L200
	}
L78:
	;
	if v237 == int32(70320430) {
		goto L196
	} else {
		goto L197
	}
L79:
	;
	if v237 <= int32(2145394089) {
		goto L162
	} else {
		goto L163
	}
L80:
	;
	if v237 <= int32(2142468843) {
		goto L156
	} else {
		goto L157
	}
L81:
	;
	if v237 <= int32(2131000839) {
		goto L137
	} else {
		goto L138
	}
L82:
	;
	v461 = int32(912)
	goto L66
L83:
	;
	switch v237 - int32(2025223203) {
	case 0:
		v457 = int32(16)
		goto L68
	case 1, 2, 3, 4:
		goto L69
	case 5:
		goto L82
	default:
		goto L70
	}
L84:
	;
	if v237 <= int32(1296794134) {
		goto L98
	} else {
		goto L99
	}
L85:
	;
	switch v237 - int32(2092137208) {
	case 0:
		goto L87
	case 1:
		goto L86
	case 2, 4, 5:
		goto L69
	case 3:
		goto L88
	case 6:
		goto L89
	default:
		goto L90
	}
L86:
	;
	v461 = int32(674)
	goto L66
L87:
	;
	v461 = int32(673)
	goto L66
L88:
	;
	v461 = int32(672)
	goto L66
L89:
	;
	v461 = int32(675)
	goto L66
L90:
	;
	if v237 == int32(55217117) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v461 = int32(40)
	goto L66
L92:
	;
	goto L93
L93:
	;
	if v237 != int32(2097410353) {
		goto L69
	} else {
		goto L94
	}
L94:
	;
	v461 = int32(64)
	goto L66
L95:
	;
	v461 = int32(796)
	goto L66
L96:
	;
	v461 = int32(795)
	goto L66
L97:
	;
	v461 = int32(416)
	goto L66
L98:
	;
	if v237 == int32(826901015) {
		goto L97
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	switch v237 - int32(2025223200) {
	case 0:
		v457 = int32(9)
		goto L68
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L69
	case 6:
		goto L109
	case 7:
		goto L108
	case 8:
		goto L82
	case 9:
		goto L106
	case 12:
		goto L107
	case 14:
		goto L105
	case 15:
		goto L104
	default:
		goto L110
	}
L101:
	;
	if v237 == int32(1246462487) {
		goto L95
	} else {
		goto L102
	}
L102:
	;
	if v237 != int32(1280016919) {
		goto L69
	} else {
		goto L103
	}
L103:
	;
	v461 = int32(794)
	goto L66
L104:
	;
	v461 = int32(670)
	goto L66
L105:
	;
	v461 = int32(669)
	goto L66
L106:
	;
	v461 = int32(668)
	goto L66
L107:
	;
	v461 = int32(671)
	goto L66
L108:
	;
	v461 = int32(65)
	goto L66
L109:
	;
	v461 = int32(99)
	goto L66
L110:
	;
	if v237 == int32(1296794135) {
		goto L96
	} else {
		goto L111
	}
L111:
	;
	if v237 != int32(1330348567) {
		goto L69
	} else {
		goto L112
	}
L112:
	;
	v461 = int32(793)
	goto L66
L113:
	;
	v461 = int32(933)
	goto L66
L114:
	;
	v461 = int32(931)
	goto L66
L115:
	;
	v461 = int32(929)
	goto L66
L116:
	;
	v461 = int32(927)
	goto L66
L117:
	;
	v461 = int32(925)
	goto L66
L118:
	;
	v461 = int32(923)
	goto L66
L119:
	;
	v461 = int32(921)
	goto L66
L120:
	;
	v461 = int32(714)
	goto L66
L121:
	;
	v461 = int32(712)
	goto L66
L122:
	;
	v461 = int32(711)
	goto L66
L123:
	;
	v461 = int32(708)
	goto L66
L124:
	;
	v461 = int32(716)
	goto L66
L125:
	;
	v461 = int32(715)
	goto L66
L126:
	;
	v461 = int32(713)
	goto L66
L127:
	;
	v461 = int32(710)
	goto L66
L128:
	;
	v461 = int32(709)
	goto L66
L129:
	;
	v461 = int32(707)
	goto L66
L130:
	;
	v461 = int32(706)
	goto L66
L131:
	;
	v461 = int32(705)
	goto L66
L132:
	;
	v461 = int32(704)
	goto L66
L133:
	;
	v461 = int32(418)
	goto L66
L134:
	;
	v461 = int32(413)
	goto L66
L135:
	;
	v461 = int32(412)
	goto L66
L136:
	;
	v461 = int32(411)
	goto L66
L137:
	;
	if v237 <= int32(1296663830) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	switch v237 - int32(2131000840) {
	case 0:
		goto L124
	case 1:
		goto L125
	case 2:
		goto L126
	case 3:
		goto L121
	default:
		goto L69
	case 25:
		goto L120
	case 26:
		goto L123
	case 27:
		goto L128
	case 36:
		goto L131
	case 37:
		goto L132
	case 44:
		goto L122
	case 45:
		goto L127
	case 46:
		goto L129
	case 47:
		goto L130
	}
L140:
	;
	if v237 <= int32(1246332182) {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	switch v237 - int32(2113786833) {
	case 0:
		goto L116
	case 1, 3, 5, 7, 8, 9, 11, 13:
		goto L69
	case 2:
		goto L117
	case 4:
		goto L118
	case 6:
		goto L119
	case 10:
		goto L113
	case 12:
		goto L114
	case 14:
		goto L115
	default:
		goto L151
	}
L143:
	;
	if v237 == int32(1212777751) {
		goto L133
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	if v237 == int32(1246332183) {
		goto L135
	} else {
		goto L148
	}
L146:
	;
	if v237 != int32(1229554967) {
		goto L69
	} else {
		goto L147
	}
L147:
	;
	v461 = int32(415)
	goto L66
L148:
	;
	if v237 == int32(1263109399) {
		goto L134
	} else {
		goto L149
	}
L149:
	;
	if v237 != int32(1279886615) {
		goto L69
	} else {
		goto L150
	}
L150:
	;
	v461 = int32(410)
	goto L66
L151:
	;
	if v237 == int32(1296663831) {
		goto L136
	} else {
		goto L152
	}
L152:
	;
	if v237 != int32(1330218263) {
		goto L69
	} else {
		goto L153
	}
L153:
	;
	v461 = int32(409)
	goto L66
L154:
	;
	v461 = int32(67)
	goto L66
L155:
	;
	v461 = int32(66)
	goto L66
L156:
	;
	if v237 == int32(21728221) {
		goto L154
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	switch v237 - int32(2142468844) {
	case 0, 12:
		v457 = v237
		goto L68
	default:
		goto L69
	}
L159:
	;
	if v237 == int32(2097410348) {
		goto L155
	} else {
		goto L160
	}
L160:
	;
	if v237 != int32(2142468816) {
		goto L69
	} else {
		goto L161
	}
L161:
	;
	v461 = v237
	goto L66
L162:
	;
	if v237 <= int32(2145000873) {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	goto L164
L164:
	;
	if v237 <= int32(2146311593) {
		goto L179
	} else {
		goto L180
	}
L165:
	;
	if v237 == int32(67109166) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	if v237 == int32(2145000874) {
		goto L172
	} else {
		goto L173
	}
L168:
	;
	v461 = v237
	goto L66
L169:
	;
	goto L170
L170:
	;
	if v237 != int32(2143886762) {
		goto L69
	} else {
		goto L171
	}
L171:
	;
	v461 = v237
	goto L66
L172:
	;
	v461 = v237
	goto L66
L173:
	;
	goto L174
L174:
	;
	if v237 == int32(2145131946) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v461 = v237
	goto L66
L176:
	;
	goto L177
L177:
	;
	if v237 != int32(2145328554) {
		goto L69
	} else {
		goto L178
	}
L178:
	;
	v461 = v237
	goto L66
L179:
	;
	if v237 == int32(2145394090) {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	goto L181
L181:
	;
	if v237 == int32(2146311594) {
		goto L189
	} else {
		goto L190
	}
L182:
	;
	v461 = v237
	goto L66
L183:
	;
	goto L184
L184:
	;
	if v237 == int32(2145459626) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v461 = v237
	goto L66
L186:
	;
	goto L187
L187:
	;
	if v237 != int32(2146180522) {
		goto L69
	} else {
		goto L188
	}
L188:
	;
	v461 = v237
	goto L66
L189:
	;
	v461 = v237
	goto L66
L190:
	;
	goto L191
L191:
	;
	if v237 == int32(2146442666) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v461 = v237
	goto L66
L193:
	;
	goto L194
L194:
	;
	if v237 != int32(2146508202) {
		goto L69
	} else {
		goto L195
	}
L195:
	;
	v461 = v237
	goto L66
L196:
	;
	v461 = int32(178)
	goto L66
L197:
	;
	goto L198
L198:
	;
	if v237 != int32(120652078) {
		goto L69
	} else {
		goto L199
	}
L199:
	;
	v461 = int32(179)
	goto L66
L200:
	;
	v461 = int32(75)
	goto L66
L201:
	;
	v461 = int32(73)
	goto L66
L202:
	;
	if v237 == int32(14294442) {
		goto L205
	} else {
		goto L206
	}
L203:
	;
	goto L204
L204:
	;
	if v237 == int32(201457966) {
		goto L209
	} else {
		goto L210
	}
L205:
	;
	v461 = int32(76)
	goto L66
L206:
	;
	goto L207
L207:
	;
	if v237 != int32(67240238) {
		goto L69
	} else {
		goto L208
	}
L208:
	;
	v461 = v237
	goto L66
L209:
	;
	v461 = v237
	goto L66
L210:
	;
	goto L211
L211:
	;
	if v237 != int32(117571886) {
		goto L69
	} else {
		goto L212
	}
L212:
	;
	v461 = v237
	goto L66
L213:
	;
	v457 = v396
	goto L68
L214:
	;
	v461 = v237
	goto L66
L215:
	;
	if v237 != int32(2142468863) {
		goto L69
	} else {
		goto L216
	}
L216:
	;
	v461 = v237
	goto L66
L217:
	;
	if v237 == int32(33259552) {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	goto L219
L219:
	;
	if v237 == int32(33260064) {
		goto L224
	} else {
		goto L225
	}
L220:
	;
	v461 = v237
	goto L66
L221:
	;
	goto L222
L222:
	;
	if v237 != int32(33259808) {
		goto L69
	} else {
		goto L223
	}
L223:
	;
	v461 = v237
	goto L66
L224:
	;
	v461 = v237
	goto L66
L225:
	;
	goto L226
L226:
	;
	if v237 == int32(33260320) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v461 = v237
	goto L66
L228:
	;
	goto L229
L229:
	;
	if v237 != int32(1875195472) {
		goto L69
	} else {
		goto L230
	}
L230:
	;
	v461 = v237
	goto L66
L231:
	;
	goto L69
L232:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v457 = v455
	goto L68
L233:
	;
	v454 = v424 + int32(18527236)
	goto L232
L234:
	;
	v454 = v424 + int32(18527256)
	goto L232
L235:
	;
	v454 = v424 + int32(18527276)
	goto L232
L236:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(18527220))), 0, 4)))
	if v237 != v427 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v454 = v424 + int32(18527216)
	goto L232
L238:
	;
	if v424 == int32(2160) {
		goto L241
	} else {
		goto L242
	}
L239:
	;
	goto L240
L240:
	;
	goto L237
L241:
	;
	v461 = int32(-1)
	goto L66
L242:
	;
	goto L243
L243:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(18527240))), 0, 4)))
	if v434 == v237 {
		goto L233
	} else {
		goto L244
	}
L244:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(18527260))), 0, 4)))
	if v438 == v237 {
		goto L234
	} else {
		goto L245
	}
L245:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(18527280))), 0, 4)))
	if v442 == v237 {
		goto L235
	} else {
		goto L246
	}
L246:
	;
	v424 = v424 + int32(80)
	goto L236
}
