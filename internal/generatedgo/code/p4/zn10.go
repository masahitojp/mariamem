package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10IndexPurge4nextEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v239 int32
	_ = v239
	var v268 int32
	_ = v268
	v12 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15-int32(2))), 0, 2))))
	v19 = int32(8)
	v25 = (v18<<(uint(v19)%32) | int32(base.Ui32(v18)>>(uint(v19)%32))) & int32(65535)
	goto L1
L1:
	;
	v27 = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v31 = (v27 - v29) & v15
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 42, 1))))
	if v32 < v27 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L44
	} else {
		goto L45
	}
L4:
	;
	return v239
L5:
	;
	v239 = int32(37)
	goto L4
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = int32(0)
	goto L5
L7:
	;
	if v18 == int32(0) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	v42 = v25
	v43 = int32(116)
	goto L9
L9:
	;
	if base.Ui32(v42) < base.Ui32(v43) {
		goto L6
	} else {
		goto L11
	}
L10:
	;
	v42 = (v29 - int32(1)) & (v25 + v15)
	v43 = int32(112)
	goto L9
L11:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(40))), 0, 2))))
	v48 = int32(8)
	if base.Ui32((v47<<(uint(v48)%32)|int32(base.Ui32(v47)>>(uint(v48)%32)))&int32(65535)) < base.Ui32(v42) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v56 = v42 + v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v56
	if (v29-int32(1))&v56&int32(65531) != int32(112) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	goto L15
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v68 = F__Z18trx_is_interruptedPK5trx_t(m, v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v68 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(12)
L18:
	;
	goto L19
L19:
	;
	v73 = l0 + int32(720)
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	F__ZN5mtr_t6commitEv(m, l0)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v78
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v78
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v78
	v95 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v95
	v98 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v95
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v104 = v102 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v104)
	goto L22
L22:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v108 = v106 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v108)
	v111 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v73, int32(2), l0)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	if v111 == int32(3) {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = int32(0)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	v121 = v119
	v123 = v118
	goto L25
L25:
	;
	v132 = v123 + int32(65535)
	if v121&v132&int32(65531) == int32(112) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	return int32(0)
L27:
	;
	v202 = v195 & v198
	switch v202&int32(65535) - int32(99) {
	case 0, 2:
		v121 = v195
		v123 = v197
		goto L25
	default:
		goto L42
	}
L28:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 168, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
	if v140 == int32(-1) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v153 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v153
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121-int32(2))), 0, 2))))
	v158 = int32(8)
	v164 = (v157<<(uint(v158)%32) | int32(base.Ui32(v157)>>(uint(v158)%32))) & int32(65535)
	v168 = (v153 - v123) & v121
	v169 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 42, 1))))
	if v169 < v153 {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	return int32(1501)
L32:
	;
	goto L33
L33:
	;
	v146 = F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m, v73, l0, int32(0))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	if v146 != 0 {
		v239 = v146
		goto L4
	} else {
		goto L35
	}
L35:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	v195 = v152
	v197 = v149
	v198 = v149 + int32(65535)
	goto L27
L36:
	;
	if v157 == int32(0) {
		goto L6
	} else {
		goto L39
	}
L37:
	;
	v179 = v164
	v180 = int32(116)
	goto L38
L38:
	;
	if base.Ui32(v179) < base.Ui32(v180) {
		goto L6
	} else {
		goto L40
	}
L39:
	;
	v179 = (v123 - int32(1)) & (v121 + v164)
	v180 = int32(112)
	goto L38
L40:
	;
	v184 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(40))), 0, 2))))
	v185 = int32(8)
	if base.Ui32((v184<<(uint(v185)%32)|int32(base.Ui32(v184)>>(uint(v185)%32)))&int32(65535)) < base.Ui32(v179) {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	v193 = v179 + v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v193
	v195 = v193
	v197 = v123
	v198 = v132
	goto L27
L42:
	;
	if v202&int32(65531) == int32(112) {
		v121 = v195
		v123 = v197
		goto L25
	} else {
		goto L43
	}
L43:
	;
	goto L26
L44:
	;
	return int32(0)
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
