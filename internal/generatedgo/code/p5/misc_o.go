package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_octet2hex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	if l2 == int32(0) {
		v71 = l0
	} else {
		if l2&int32(1) != 0 {
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v9)>>(uint(int32(4))%32)))), 9692512, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v12)
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14&int32(15)+int32(9692512))), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v19)
			v25 = l0 + int32(2)
			v26 = l1 + int32(1)
		} else {
			v25 = l0
			v26 = l1
		}
		if l2 == int32(1) {
			v71 = v25
		} else {
			v30 = v25
			v33 = v26
			for {
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
				v35 = int32(4)
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v34)>>(uint(v35)%32)))), 9692512, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v37)
				v39 = int32(1)
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
				v42 = int32(15)
				v44 = int32(9692512)
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41&v42+v44)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v39)), 0, 1))) = uint8(v46)
				v48 = int32(2)
				v51 = v33 + v39
				v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v52)>>(uint(v35)%32)))), 9692512, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v48)), 0, 1))) = uint8(v55)
				v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59&v42+v44)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(3))), 0, 1))) = uint8(v64)
				v67 = v30 + v35
				v69 = v33 + v48
				if v69 != l1+l2 {
					v30 = v67
					v33 = v69
					continue
				} else {
					break
				}
				break
			}
			v71 = v67
		}
	}
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v75)
	return v71
}
func F_oid2nid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v227 int32
	_ = v227
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	switch l1 {
	case 0:
		goto L19
	case 1:
		goto L18
	case 2:
		goto L17
	case 3:
		goto L15
	case 4:
		goto L14
	default:
		goto L3
	case 6:
		goto L13
	case 7:
		goto L12
	case 8:
		goto L11
	case 9:
		goto L10
	case 10:
		goto L9
	case 11:
		goto L8
	case 12:
		goto L6
	case 13:
		goto L5
	case 14:
		goto L7
	}
L1:
	;
	return int32(18)
L2:
	;
	return v296
L3:
	;
	v262 = int32(0)
	goto L170
L4:
	;
	if l0 == int32(826901527) {
		goto L1
	} else {
		goto L165
	}
L5:
	;
	if l0 <= int32(33260063) {
		goto L151
	} else {
		goto L152
	}
L6:
	;
	switch l0 - int32(2142468823) {
	case 0, 12:
		v296 = l0
		goto L2
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L3
	default:
		goto L149
	}
L7:
	;
	if base.Ui32(int32(3)) <= base.Ui32(l0-int32(1)) {
		goto L3
	} else {
		goto L148
	}
L8:
	;
	v227 = int32(2092332078)
	if l0 != v227 {
		goto L3
	} else {
		goto L147
	}
L9:
	;
	if l0 <= int32(117571885) {
		goto L136
	} else {
		goto L137
	}
L10:
	;
	if l0 != int32(17367342) {
		goto L3
	} else {
		goto L135
	}
L11:
	;
	if l0 != int32(14622122) {
		goto L3
	} else {
		goto L134
	}
L12:
	;
	if l0 == int32(70320430) {
		goto L130
	} else {
		goto L131
	}
L13:
	;
	if l0 <= int32(2145394089) {
		goto L96
	} else {
		goto L97
	}
L14:
	;
	if l0 <= int32(2142468843) {
		goto L90
	} else {
		goto L91
	}
L15:
	;
	if l0 <= int32(2131000839) {
		goto L71
	} else {
		goto L72
	}
L16:
	;
	return int32(912)
L17:
	;
	switch l0 - int32(2025223203) {
	case 0:
		v296 = int32(16)
		goto L2
	case 1, 2, 3, 4:
		goto L3
	case 5:
		goto L16
	default:
		goto L4
	}
L18:
	;
	if l0 <= int32(1296794134) {
		goto L32
	} else {
		goto L33
	}
L19:
	;
	switch l0 - int32(2092137208) {
	case 0:
		goto L21
	case 1:
		goto L20
	case 2, 4, 5:
		goto L3
	case 3:
		goto L22
	case 6:
		goto L23
	default:
		goto L24
	}
L20:
	;
	return int32(674)
L21:
	;
	return int32(673)
L22:
	;
	return int32(672)
L23:
	;
	return int32(675)
L24:
	;
	if l0 == int32(55217117) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(40)
L26:
	;
	goto L27
L27:
	;
	if l0 != int32(2097410353) {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	return int32(64)
L29:
	;
	return int32(796)
L30:
	;
	return int32(795)
L31:
	;
	return int32(416)
L32:
	;
	if l0 == int32(826901015) {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	switch l0 - int32(2025223200) {
	case 0:
		v296 = int32(9)
		goto L2
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L3
	case 6:
		goto L43
	case 7:
		goto L42
	case 8:
		goto L16
	case 9:
		goto L40
	case 12:
		goto L41
	case 14:
		goto L39
	case 15:
		goto L38
	default:
		goto L44
	}
L35:
	;
	if l0 == int32(1246462487) {
		goto L29
	} else {
		goto L36
	}
L36:
	;
	if l0 != int32(1280016919) {
		goto L3
	} else {
		goto L37
	}
L37:
	;
	return int32(794)
L38:
	;
	return int32(670)
L39:
	;
	return int32(669)
L40:
	;
	return int32(668)
L41:
	;
	return int32(671)
L42:
	;
	return int32(65)
L43:
	;
	return int32(99)
L44:
	;
	if l0 == int32(1296794135) {
		goto L30
	} else {
		goto L45
	}
L45:
	;
	if l0 != int32(1330348567) {
		goto L3
	} else {
		goto L46
	}
L46:
	;
	return int32(793)
L47:
	;
	return int32(933)
L48:
	;
	return int32(931)
L49:
	;
	return int32(929)
L50:
	;
	return int32(927)
L51:
	;
	return int32(925)
L52:
	;
	return int32(923)
L53:
	;
	return int32(921)
L54:
	;
	return int32(714)
L55:
	;
	return int32(712)
L56:
	;
	return int32(711)
L57:
	;
	return int32(708)
L58:
	;
	return int32(716)
L59:
	;
	return int32(715)
L60:
	;
	return int32(713)
L61:
	;
	return int32(710)
L62:
	;
	return int32(709)
L63:
	;
	return int32(707)
L64:
	;
	return int32(706)
L65:
	;
	return int32(705)
L66:
	;
	return int32(704)
L67:
	;
	return int32(418)
L68:
	;
	return int32(413)
L69:
	;
	return int32(412)
L70:
	;
	return int32(411)
L71:
	;
	if l0 <= int32(1296663830) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	switch l0 - int32(2131000840) {
	case 0:
		goto L58
	case 1:
		goto L59
	case 2:
		goto L60
	case 3:
		goto L55
	default:
		goto L3
	case 25:
		goto L54
	case 26:
		goto L57
	case 27:
		goto L62
	case 36:
		goto L65
	case 37:
		goto L66
	case 44:
		goto L56
	case 45:
		goto L61
	case 46:
		goto L63
	case 47:
		goto L64
	}
L74:
	;
	if l0 <= int32(1246332182) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	switch l0 - int32(2113786833) {
	case 0:
		goto L50
	case 1, 3, 5, 7, 8, 9, 11, 13:
		goto L3
	case 2:
		goto L51
	case 4:
		goto L52
	case 6:
		goto L53
	case 10:
		goto L47
	case 12:
		goto L48
	case 14:
		goto L49
	default:
		goto L85
	}
L77:
	;
	if l0 == int32(1212777751) {
		goto L67
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	if l0 == int32(1246332183) {
		goto L69
	} else {
		goto L82
	}
L80:
	;
	if l0 != int32(1229554967) {
		goto L3
	} else {
		goto L81
	}
L81:
	;
	return int32(415)
L82:
	;
	if l0 == int32(1263109399) {
		goto L68
	} else {
		goto L83
	}
L83:
	;
	if l0 != int32(1279886615) {
		goto L3
	} else {
		goto L84
	}
L84:
	;
	return int32(410)
L85:
	;
	if l0 == int32(1296663831) {
		goto L70
	} else {
		goto L86
	}
L86:
	;
	if l0 != int32(1330218263) {
		goto L3
	} else {
		goto L87
	}
L87:
	;
	return int32(409)
L88:
	;
	return int32(67)
L89:
	;
	return int32(66)
L90:
	;
	if l0 == int32(21728221) {
		goto L88
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	switch l0 - int32(2142468844) {
	case 0, 12:
		v296 = l0
		goto L2
	default:
		goto L3
	}
L93:
	;
	if l0 == int32(2097410348) {
		goto L89
	} else {
		goto L94
	}
L94:
	;
	if l0 != int32(2142468816) {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	return l0
L96:
	;
	if l0 <= int32(2145000873) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	if l0 <= int32(2146311593) {
		goto L113
	} else {
		goto L114
	}
L99:
	;
	if l0 == int32(67109166) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	goto L101
L101:
	;
	if l0 == int32(2145000874) {
		goto L106
	} else {
		goto L107
	}
L102:
	;
	return l0
L103:
	;
	goto L104
L104:
	;
	if l0 != int32(2143886762) {
		goto L3
	} else {
		goto L105
	}
L105:
	;
	return l0
L106:
	;
	return l0
L107:
	;
	goto L108
L108:
	;
	if l0 == int32(2145131946) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	return l0
L110:
	;
	goto L111
L111:
	;
	if l0 != int32(2145328554) {
		goto L3
	} else {
		goto L112
	}
L112:
	;
	return l0
L113:
	;
	if l0 == int32(2145394090) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	goto L115
L115:
	;
	if l0 == int32(2146311594) {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	return l0
L117:
	;
	goto L118
L118:
	;
	if l0 == int32(2145459626) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	return l0
L120:
	;
	goto L121
L121:
	;
	if l0 != int32(2146180522) {
		goto L3
	} else {
		goto L122
	}
L122:
	;
	return l0
L123:
	;
	return l0
L124:
	;
	goto L125
L125:
	;
	if l0 == int32(2146442666) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	return l0
L127:
	;
	goto L128
L128:
	;
	if l0 != int32(2146508202) {
		goto L3
	} else {
		goto L129
	}
L129:
	;
	return l0
L130:
	;
	return int32(178)
L131:
	;
	goto L132
L132:
	;
	if l0 != int32(120652078) {
		goto L3
	} else {
		goto L133
	}
L133:
	;
	return int32(179)
L134:
	;
	return int32(75)
L135:
	;
	return int32(73)
L136:
	;
	if l0 == int32(14294442) {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	goto L138
L138:
	;
	if l0 == int32(201457966) {
		goto L143
	} else {
		goto L144
	}
L139:
	;
	return int32(76)
L140:
	;
	goto L141
L141:
	;
	if l0 != int32(67240238) {
		goto L3
	} else {
		goto L142
	}
L142:
	;
	return l0
L143:
	;
	return l0
L144:
	;
	goto L145
L145:
	;
	if l0 != int32(117571886) {
		goto L3
	} else {
		goto L146
	}
L146:
	;
	return l0
L147:
	;
	v296 = v227
	goto L2
L148:
	;
	return l0
L149:
	;
	if l0 != int32(2142468863) {
		goto L3
	} else {
		goto L150
	}
L150:
	;
	return l0
L151:
	;
	if l0 == int32(33259552) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	if l0 == int32(33260064) {
		goto L158
	} else {
		goto L159
	}
L154:
	;
	return l0
L155:
	;
	goto L156
L156:
	;
	if l0 != int32(33259808) {
		goto L3
	} else {
		goto L157
	}
L157:
	;
	return l0
L158:
	;
	return l0
L159:
	;
	goto L160
L160:
	;
	if l0 == int32(33260320) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	return l0
L162:
	;
	goto L163
L163:
	;
	if l0 != int32(1875195472) {
		goto L3
	} else {
		goto L164
	}
L164:
	;
	return l0
L165:
	;
	goto L3
L166:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v296 = v294
	goto L2
L167:
	;
	v293 = v262 + int32(18529412)
	goto L166
L168:
	;
	v293 = v262 + int32(18529432)
	goto L166
L169:
	;
	v293 = v262 + int32(18529452)
	goto L166
L170:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(18529396))), 0, 4)))
	if l0 != v265 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v293 = v262 + int32(18529392)
	goto L166
L172:
	;
	if v262 == int32(2160) {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	goto L174
L174:
	;
	goto L171
L175:
	;
	return int32(-1)
L176:
	;
	goto L177
L177:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(18529416))), 0, 4)))
	if v273 == l0 {
		goto L167
	} else {
		goto L178
	}
L178:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(18529436))), 0, 4)))
	if v277 == l0 {
		goto L168
	} else {
		goto L179
	}
L179:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(18529456))), 0, 4)))
	if v281 == l0 {
		goto L169
	} else {
		goto L180
	}
L180:
	;
	v262 = v262 + int32(80)
	goto L170
}
