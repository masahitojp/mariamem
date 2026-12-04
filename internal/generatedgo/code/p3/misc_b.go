package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_Base64_Encode_NoNl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v204 int32
	_ = v204
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v360 int32
	_ = v360
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v654 int32
	_ = v654
	var v664 int32
	_ = v664
	var v692 int32
	_ = v692
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v817 int32
	_ = v817
	var v881 int32
	_ = v881
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v905 int32
	_ = v905
	var v912 int32
	_ = v912
	var v944 int32
	_ = v944
	var v971 int32
	_ = v971
	v5 = int32(2)
	v6 = int32(0)
	v25 = base.I32_div_u_s(l1+v5, int32(3))
	v27 = v25 << (uint(v5) % 32)
	v31 = int32(base.Ui32(v27+int32(60)) >> (uint(int32(6)) % 32))
	switch int32(1) {
	case 0:
		goto L4
	case 1:
		goto L3
	default:
		v37 = v31
		goto L2
	}
L1:
	;
	return v971
L2:
	;
	v38 = int32(-173)
	if l3 == int32(0) {
		v944 = v38
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v37 = int32(0)
	goto L2
L4:
	;
	v37 = v31 * int32(3)
	goto L2
L5:
	;
	v971 = v944
	goto L1
L6:
	;
	v41 = v37 + v27
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v42) < base.Ui32(v41) {
		v944 = v38
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v44 = int32(0)
	if base.Ui32(l1) < base.Ui32(int32(3)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L9
L11:
	;
	v944 = v912
	goto L5
L12:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v881) < base.Ui32(v897) {
		goto L271
	} else {
		goto L272
	}
L13:
	;
	if v459 == int32(0) {
		v817 = v456
		goto L135
	} else {
		goto L136
	}
L14:
	;
	v456 = v44
	v459 = l1
	v472 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v53 = v44
	v54 = l0
	v62 = v6
	goto L17
L17:
	;
	v69 = int32(2)
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v69)), 0, 1))))
	v72 = int32(1)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v72)), 0, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v75)>>(uint(v69)%32))+int32(15943360))), 0, 1))))
	goto L19
L18:
	;
	v456 = v360
	v459 = v446
	v472 = int32(0) - v445
	goto L13
L19:
	;
	v106 = int32(-132)
	if l2 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v107) < base.Ui32(v53+v72) {
		v881 = v53
		v891 = v106
		v893 = v6
		goto L12
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L30
L28:
	;
	goto L27
L29:
	;
	v154 = int32(4)
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(v154)%32)&int32(48)|int32(base.Ui32(v74&int32(240))>>(uint(v154)%32))+int32(15943360))), 0, 1))))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L43
L30:
	;
	v111 = v53 + int32(1)
	if l2 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v53)), 0, 1))) = uint8(v80)
	goto L29
L43:
	;
	if l2 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	goto L53
L50:
	;
	if base.Ui32(v53+int32(2)) <= base.Ui32(v167) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v881 = v111
	v891 = v106
	v893 = v6
	goto L12
L52:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74<<(uint(int32(2))%32)&int32(60)|int32(base.Ui32(v71)>>(uint(int32(6))%32))+int32(15943360))), 0, 1))))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L66
L53:
	;
	v204 = v53 + int32(2)
	if l2 == int32(0) {
		goto L52
	} else {
		goto L56
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v111)), 0, 1))) = uint8(v165)
	goto L52
L66:
	;
	if base.Ui32(v251) < base.Ui32(v53+int32(3)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v279 = l2
	goto L74
L73:
	;
	v279 = int32(0)
	goto L74
L74:
	;
	if v279 != 0 {
		v881 = v204
		v891 = v106
		v893 = v6
		goto L12
	} else {
		goto L75
	}
L75:
	;
	goto L77
L76:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71&int32(63)+int32(15943360))), 0, 1))))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	goto L90
L77:
	;
	v283 = v53 + int32(3)
	if l2 == int32(0) {
		goto L76
	} else {
		goto L80
	}
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v204)), 0, 1))) = uint8(v250)
	goto L76
L90:
	;
	if l2 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	goto L100
L97:
	;
	if base.Ui32(v53+int32(4)) <= base.Ui32(v330) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v881 = v283
	v891 = v106
	v893 = v6
	goto L12
L99:
	;
	goto L114
L100:
	;
	v360 = v53 + int32(4)
	if l2 == int32(0) {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v283)), 0, 1))) = uint8(v329)
	goto L99
L113:
	;
	v442 = int32(3)
	v445 = v62 - v442
	v446 = l1 + v445
	if base.Ui32(int32(2)) < base.Ui32(v446) {
		v53 = v360
		v54 = v54 + v442
		v62 = v445
		goto L17
	} else {
		goto L134
	}
L114:
	;
	goto L113
L134:
	;
	goto L18
L135:
	;
	goto L252
L136:
	;
	v475 = l0 + v472
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	if v459 == int32(2) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(1))), 0, 1))))
	v483 = v482
	goto L139
L138:
	;
	v483 = int32(0)
	goto L139
L139:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(int32(2))%32))+int32(15943360))), 0, 1))))
	goto L140
L140:
	;
	v514 = int32(-132)
	if l2 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v515) < base.Ui32(v456+int32(1)) {
		v881 = v456
		v891 = v514
		v893 = v6
		goto L12
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	goto L151
L149:
	;
	goto L148
L150:
	;
	v566 = int32(4)
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v483)>>(uint(v566)%32))+int32(15943360)+v476<<(uint(v566)%32)&int32(48))), 0, 1))))
	goto L165
L151:
	;
	v519 = v456 + int32(1)
	if l2 == int32(0) {
		goto L150
	} else {
		goto L154
	}
L154:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v456)), 0, 1))) = uint8(v488)
	goto L150
L165:
	;
	if l2 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	goto L175
L172:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v456+int32(2)) <= base.Ui32(v603) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v881 = v519
	v891 = v514
	v893 = v6
	goto L12
L174:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v459 == int32(2) {
		goto L193
	} else {
		goto L194
	}
L175:
	;
	v607 = v456 + int32(2)
	if l2 == int32(0) {
		goto L174
	} else {
		goto L178
	}
L178:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v519)), 0, 1))) = uint8(v575)
	goto L174
L191:
	;
	if l2 == int32(0) {
		goto L237
	} else {
		goto L238
	}
L192:
	;
	goto L235
L193:
	;
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483<<(uint(int32(2))%32)&int32(60)+int32(15943360))), 0, 1))))
	goto L196
L194:
	;
	goto L195
L195:
	;
	goto L221
L196:
	;
	if base.Ui32(v654) < base.Ui32(v456+int32(3)) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v692 = l2
	goto L204
L203:
	;
	v692 = int32(0)
	goto L204
L204:
	;
	if v692 != 0 {
		v881 = v607
		v891 = v514
		v893 = v6
		goto L12
	} else {
		goto L205
	}
L205:
	;
	goto L206
L206:
	;
	if l2 == int32(0) {
		goto L192
	} else {
		goto L209
	}
L209:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v607)), 0, 1))) = uint8(v664)
	goto L192
L220:
	;
	v817 = v456 + int32(4)
	goto L135
L221:
	;
	v743 = v456 + int32(3)
	if base.Ui32(v654) < base.Ui32(v743) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v745 = l2
	goto L226
L225:
	;
	v745 = int32(0)
	goto L226
L226:
	;
	if v745 != 0 {
		v881 = v607
		v891 = v514
		v893 = v6
		goto L12
	} else {
		goto L227
	}
L227:
	;
	if l2 == int32(0) {
		goto L220
	} else {
		goto L228
	}
L228:
	;
	v749 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v607)), 0, 1))) = uint8(v749)
	v777 = v743
	v783 = int32(1)
	goto L191
L235:
	;
	goto L236
L236:
	;
	v777 = v456 + int32(3)
	v783 = int32(1)
	goto L191
L237:
	;
	goto L240
L238:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v783+v777) <= base.Ui32(v786) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	v881 = v777
	v891 = v514
	v893 = v6
	goto L12
L240:
	;
	v792 = v777 + int32(1)
	if l2 == int32(0) {
		v817 = v792
		goto L135
	} else {
		goto L243
	}
L243:
	;
	v796 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v777)), 0, 1))) = uint8(v796)
	v817 = v792
	goto L135
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v817
	v912 = int32(-202)
	goto L11
L249:
	;
	if l2 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L252:
	;
	goto L253
L253:
	;
	if v817 == v41 {
		goto L249
	} else {
		goto L264
	}
L264:
	;
	v971 = int32(-154)
	goto L1
L267:
	;
	goto L247
L268:
	;
	goto L269
L269:
	;
	v881 = v817
	v891 = int32(0)
	v893 = int32(1)
	goto L12
L271:
	;
	v899 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v881)), 0, 1))) = uint8(v899)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v881
	if v893 != 0 {
		v912 = v899
		goto L11
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v881
	v905 = int32(0)
	if v893 == v905 {
		v944 = v891
		goto L5
	} else {
		goto L275
	}
L274:
	;
	v944 = v891
	goto L5
L275:
	;
	v912 = v905
	goto L11
}
