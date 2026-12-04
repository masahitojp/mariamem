package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10Alter_info19add_stat_drop_indexEP6st_keybP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v3 = l2
	v8 = m.G0
	v11 = F_alloc_root(m, l3, int32(8))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
			v18 = F_alloc_root(m, l3, int32(8))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v18 == int32(0) {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = int32(0)
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(18586424)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v18
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v39
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v41 + int32(1)
					v47 = int32(0)
					return v47
				}
			}
		} else {
			v47 = int32(1)
			return v47
		}
	}
}
func F__ZN10IndexPurge15garbage_collectEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int64
	_ = v300
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v330 int32
	_ = v330
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	goto L1
L1:
	;
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v15
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v15
	v32 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v32
	v35 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v32
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v41 = v39 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v41)
	goto L4
L2:
	;
	v70 = int32(37)
	if v60 != 0 {
		v278 = v70
		goto L8
	} else {
		goto L9
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 8))) = int64(4294967299)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 8))) = int64(2)
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v53 = v51 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v53)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	v60 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, l0+int32(720), int32(1), v58, int32(2), l0)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	goto L2
L6:
	;
	return int32(0)
L7:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L8:
	;
	goto L56
L9:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71-int32(2))), 0, 2))))
	v75 = int32(8)
	v81 = (v74<<(uint(v75)%32) | int32(base.Ui32(v74)>>(uint(v75)%32))) & int32(65535)
	v83 = int32(0)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v87 = (v83 - v85) & v71
	v88 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 42, 1))))
	if v88 < v83 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	if v74 == int32(0) {
		v278 = v70
		goto L8
	} else {
		goto L13
	}
L11:
	;
	v98 = v81
	v99 = int32(116)
	goto L12
L12:
	;
	if base.Ui32(v98) < base.Ui32(v99) {
		v278 = v70
		goto L8
	} else {
		goto L14
	}
L13:
	;
	v98 = (v85 - int32(1)) & (v81 + v71)
	v99 = int32(112)
	goto L12
L14:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(40))), 0, 2))))
	v104 = int32(8)
	if base.Ui32((v103<<(uint(v104)%32)|int32(base.Ui32(v103)>>(uint(v104)%32)))&int32(65535)) < base.Ui32(v98) {
		v278 = v70
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v112 = v98 + v87
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 16, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 36, 4)))
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v115&int32(1)-int32(6))), 0, 1))))
	if v121&int32(16) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v112
	goto L18
L17:
	;
	goto L18
L18:
	;
	v125 = F__ZN10IndexPurge4nextEv(m, l0)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if v125 != 0 {
		v278 = v125
		goto L8
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4)))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v14&int32(1)-int32(6))), 0, 1))))
	if v143&int32(32) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v278 = v273
	goto L8
L23:
	;
	v273 = F__ZN10IndexPurge4nextEv(m, l0)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L6
	} else {
		goto L53
	}
L24:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 4))) = v148 + int32(1)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v152 = m.G0
	v154 = v152 - int32(16)
	m.G0 = v154
	goto L28
L27:
	;
	m.G0 = v154 + int32(16)
	if v265 != 0 {
		v278 = v265
		goto L8
	} else {
		goto L52
	}
L28:
	;
	v157 = l0 + int32(720)
	F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v157)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if v250 == int32(3) {
		goto L49
	} else {
		goto L50
	}
L30:
	;
	m.ExcPending = 0
	m.G0 = v154
	F__ZSt9terminatev(m)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L6
	} else {
		goto L48
	}
L31:
	;
	F__ZN5mtr_t6commitEv(m, l0)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v162 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v162
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v162)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v162
	v179 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v179
	v182 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v179
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v188 = v186 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v188)
	goto L33
L33:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v192 = v190 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v192)
	goto L34
L34:
	;
	v195 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v157, int32(42), l0)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L36
	} else {
		goto L38
	}
L35:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4)))
	v217 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v217
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v217)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v217
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v217
	v234 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v234
	v237 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v237
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v234
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v243 = v241 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v243)
	goto L45
L36:
	;
	m.ExcPending = 0
	m.G0 = v154
	F__ZSt9terminatev(m)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L30
	} else {
		goto L44
	}
L37:
	;
	F__ZN5mtr_t6commitEv(m, l0)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L36
	} else {
		goto L43
	}
L38:
	;
	if v195 != int32(3) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v201 = int32(0)
	v204 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v154+int32(12), v201, v157, v201, v201, l0)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L36
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4))) = int32(37)
	goto L37
L42:
	;
	goto L37
L43:
	;
	goto L35
L44:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L45:
	;
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v247 = v245 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v247)
	if v216 != 0 {
		v265 = v216
		goto L27
	} else {
		goto L46
	}
L46:
	;
	v250 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v157, int32(2), l0)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L30
	} else {
		goto L47
	}
L47:
	;
	goto L29
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v263 = int32(37)
	goto L51
L50:
	;
	v263 = int32(0)
	goto L51
L51:
	;
	v265 = v263
	goto L27
L52:
	;
	goto L23
L53:
	;
	if v273 == int32(0) {
		goto L21
	} else {
		goto L54
	}
L54:
	;
	goto L22
L55:
	;
	v315 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v315
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v315
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4))) = v315
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v315
	if v278 != int32(1501) {
		goto L67
	} else {
		goto L68
	}
L56:
	;
	F__ZN5mtr_t6commitEv(m, l0)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L55
L58:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L6
	} else {
		goto L66
	}
L59:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
	if v289 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v302 == int32(0) {
		goto L55
	} else {
		goto L64
	}
L61:
	;
	F_dlfree(m, v289)
	mBase = m.M
	goto L60
L62:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v293 == int32(0) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v297 = F_malloc_usable_size(m, v289)
	mBase = m.M
	v300 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v297))
	goto L61
L64:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v302, int32(1))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L58
	} else {
		goto L65
	}
L65:
	;
	goto L57
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v330 = v278
	goto L69
L68:
	;
	v330 = v315
	goto L69
L69:
	;
	return v330
}
func F__ZN10SQL_SELECT7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		m.T0[v5].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
			if v10 == int32(1) {
				v13 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))) = uint8(v13)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v15 != 0 {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
					m.T0[v17].(func(*base.Module, int32))(m, v15)
					mBase = m.M
					v19 = m.ExcPending
					if v19 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						F_close_cached_file(m, l0+int32(16))
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					F_close_cached_file(m, l0+int32(16))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				F_close_cached_file(m, l0+int32(16))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
		if v10 == int32(1) {
			v13 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))) = uint8(v13)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v15 != 0 {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
				m.T0[v17].(func(*base.Module, int32))(m, v15)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					F_close_cached_file(m, l0+int32(16))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				F_close_cached_file(m, l0+int32(16))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			F_close_cached_file(m, l0+int32(16))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN10SQL_SELECTD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
			if v12 == int32(1) {
				v15 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))) = uint8(v15)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v17 != 0 {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
					m.T0[v19].(func(*base.Module, int32))(m, v17)
					mBase = m.M
					v21 = m.ExcPending
					if v21 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						F_close_cached_file(m, l0+int32(16))
						mBase = m.M
						v28 = m.ExcPending
						if v28 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					F_close_cached_file(m, l0+int32(16))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			} else {
				F_close_cached_file(m, l0+int32(16))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))))
		if v12 == int32(1) {
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 1))) = uint8(v15)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v17 != 0 {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
				m.T0[v19].(func(*base.Module, int32))(m, v17)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					F_close_cached_file(m, l0+int32(16))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
				F_close_cached_file(m, l0+int32(16))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		} else {
			F_close_cached_file(m, l0+int32(16))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		}
	}
}
func F__ZN10Sort_costs21compute_pq_sort_costsEP10Sort_paramymb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 float64
	_ = v52
	var v54 float64
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v58 int32
	_ = v58
	var v63 float64
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v68 float64
	_ = v68
	var v70 float64
	_ = v70
	var v72 int32
	_ = v72
	var v73 float64
	_ = v73
	var v74 float64
	_ = v74
	var v77 float64
	_ = v77
	var v78 float64
	_ = v78
	var v80 float64
	_ = v80
	var v82 float64
	_ = v82
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v106 float64
	_ = v106
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v18 = int64(9218868437227405311)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v18
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	if base.Ui64(int64(4294967292)) < base.Ui64(v22) {
		m.G0 = v15 + int32(16)
		return
	} else {
		v27 = base.I32_wrap_i64(v17) + int32(1)
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v33 = base.I32_div_u_s(l3, v28+v29+int32(4))
		if base.Ui32(v27) < base.Ui32(v33) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
			v38 = v17 & int64(4294967295)
			if base.Ui64(v38) < base.Ui64(l2) {
				v40 = v38
			} else {
				v40 = l2
			}
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 80, 4)))
			m.T0[v42].(func(*base.Module, int32, int32, int64))(m, v15, v36, v40)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return
			} else {
				v52 = F_log2(m, base.F64_add(base.F64_convert_i32_u(v27), float64(1)))
				mBase = m.M
				v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 60, 4)))
				v57 = m.T0[v56].(func(*base.Module, int32) int64)(m, v36)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					if base.F64_gt(v54, base.F64_convert_i64_u(v57)) == int32(0) {
						v63 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
						v70 = v63
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 120, 4)))
						v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 8)))
						v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 56, 8)))
						v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
						v78 = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v40), base.F64_add(v73, v74)), v77)
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v78
						v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
						v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 48, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(l2)), float64(5.4092e-06)), v52), base.F64_add(v78, base.F64_mul(base.F64_mul(v70, v80), v82)))
						if l4 == int32(0) {
						} else {
							v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v97 = base.I32_div_u_s(l3, v94+int32(4))
							if base.Ui32(v97) <= base.Ui32(v27) {
							} else {
								v106 = F_log2(m, base.F64_add(base.F64_convert_i32_u(v27), float64(1)))
								mBase = m.M
								*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.F64_mul(base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(l2)), float64(1.44454e-05)), v106)
							}
						}
						m.G0 = v15 + int32(16)
						return
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 60, 4)))
						v66 = m.T0[v65].(func(*base.Module, int32) int64)(m, v36)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return
						} else {
							v68 = base.F64_convert_i64_u(v66)
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v68
							v70 = v68
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 120, 4)))
							v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 64, 8)))
							v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 56, 8)))
							v77 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
							v78 = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v40), base.F64_add(v73, v74)), v77)
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v78
							v80 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 8)))
							v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 48, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(l2)), float64(5.4092e-06)), v52), base.F64_add(v78, base.F64_mul(base.F64_mul(v70, v80), v82)))
							if l4 == int32(0) {
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v97 = base.I32_div_u_s(l3, v94+int32(4))
								if base.Ui32(v97) <= base.Ui32(v27) {
								} else {
									v106 = F_log2(m, base.F64_add(base.F64_convert_i32_u(v27), float64(1)))
									mBase = m.M
									*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.F64_mul(base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(l2)), float64(1.44454e-05)), v106)
								}
							}
							m.G0 = v15 + int32(16)
							return
						}
					}
				}
			}
		} else {
			if l4 == int32(0) {
			} else {
				v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v97 = base.I32_div_u_s(l3, v94+int32(4))
				if base.Ui32(v97) <= base.Ui32(v27) {
				} else {
					v106 = F_log2(m, base.F64_add(base.F64_convert_i32_u(v27), float64(1)))
					mBase = m.M
					*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.F64_mul(base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(l2)), float64(1.44454e-05)), v106)
				}
			}
			m.G0 = v15 + int32(16)
			return
		}
	}
}
func F__ZN10inode_info9free_segsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v231 int32
	_ = v231
	var v245 int32
	_ = v245
	var v246 int64
	_ = v246
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	v14 = m.G0
	v16 = v14 - int32(752)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v18 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(752)
	return v274
L2:
	;
	v274 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = v18
	goto L6
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v259
	F__Z15sql_print_errorPKcz(m, int32(8430721), v16+int32(16))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L45
	} else {
		goto L51
	}
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 748, 4))) = int32(0)
	goto L8
L7:
	;
	v274 = int32(0)
	goto L1
L8:
	;
	goto L11
L9:
	;
	v254 = base.I32_wrap_i64(v98)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 748, 4)))
	F__ZN5mtr_tD2Ev(m, v43)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L45
	} else {
		goto L47
	}
L10:
	;
	v245 = int32(m.ExcTag)
	v246 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v43)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L45
	} else {
		goto L46
	}
L11:
	;
	v43 = v16 + int32(24)
	v44 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 688, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 160, 4))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 20, 4))) = v16 + int32(56)
	v59 = v16 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 176, 4))) = v59
	v62 = v16 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 168, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 164, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 172, 4))) = v59
	goto L14
L12:
	;
	v66 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 688, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 160, 4))) = v66
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 2))) = uint16(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v66
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 712, 4))) = v66
	v83 = v16 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 176, 4))) = v83
	v86 = v16 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 168, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 164, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 172, 4))) = v83
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))))
	v92 = v90 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v92)
	goto L15
L14:
	;
	goto L12
L15:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v43, v38)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v96 = base.I32_wrap_i64(v39)
	v98 = int64(base.Ui64(v39) >> (uint(int64(32)) % 64))
	v104 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v98, int32(2), int32(0), int32(10), v43, v16+int32(748))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L10
	} else {
		goto L18
	}
L17:
	;
	F__ZN5mtr_t6commitEv(m, v43)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L10
	} else {
		goto L44
	}
L18:
	;
	if v104 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v109 = v104 + int32(32)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 168, 4)))
	goto L20
L20:
	;
	v127 = int32(0)
	v129 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v38, v110+v96&int32(65535), v104, v43, v127, v127)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 748, 4))) = v129
	if v129 != int32(9) {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v136 = base.AtomicRmwAdd32(m, v104, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v43)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v139 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 688, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 160, 4))) = v139
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 2))) = uint16(v139)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v139
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 712, 4))) = v139
	v156 = v16 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 176, 4))) = v156
	v159 = v16 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 168, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 164, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 172, 4))) = v156
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))))
	v165 = v163 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v165)
	goto L25
L25:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, v43, v38)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v169 = m.G1
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(4))), 0, 4)))
	goto L28
L27:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	if base.Ui32(v197) <= base.Ui32(v196) {
		goto L40
	} else {
		goto L41
	}
L28:
	;
	v174 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v104, int32(164), 4)))))
	if v172 == v174 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 160, 4))) = v176 + int32(1)
	goto L27
L30:
	;
	goto L31
L31:
	;
	v180 = int32(0)
	v183 = base.AtomicRmwCmpxchg32(m, v109, v180, v180, int32(3))
	if v183 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v109)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L10
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v188 = base.AtomicRmwOr32(m, v104, int32(156), int32(-2147483648))
	if v188 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v109, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L10
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v104, int32(164), 4))), uint32(v172))
	goto L27
L39:
	;
	goto L38
L40:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v16+int32(44), v16+int32(56), int32(8))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L10
	} else {
		goto L43
	}
L41:
	;
	v205 = v196
	goto L42
L42:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	v209 = v206 + v205<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v104
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v213 + int32(1)
	goto L20
L43:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	v205 = v204
	goto L42
L44:
	;
	goto L9
L45:
	;
	return int32(0)
L46:
	;
	{
		m.ExcTag = uint32(v245)
		m.ExcVals[0] = uint64(v246)
		m.ExcPending = 1
	}
	goto L45
L47:
	;
	v259 = v96 & int32(65535)
	if v255 != 0 {
		goto L5
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v259
	F__Z21sql_print_informationPKcz(m, int32(8430782), v16)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v265 != 0 {
		v29 = v265
		goto L6
	} else {
		goto L50
	}
L50:
	;
	goto L7
L51:
	;
	v274 = v255
	goto L1
}
func F__ZN10log_file_t4readEyN3st_4spanIhEE(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	goto L2
L1:
	;
	m.G0 = v10 + int32(16)
	return v59
L2:
	;
	v15 = l1
	v19 = v12
	v20 = v13
	goto L6
L3:
	;
	v59 = int32(100)
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v39 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v22
	F__Z15sql_print_errorPKcz(m, int32(8430156), v10)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L12
	}
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = F___wrap_pread(m, v21, v20, v19, v15)
	mBase = m.M
	if v22 <= int32(0) {
		goto L5
	} else {
		goto L8
	}
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895084), int32(8704678), int32(150))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L11
	}
L8:
	;
	v25 = int32(0)
	v26 = v19 - v22
	if v26 == v25 {
		v59 = v25
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(v26) < base.Ui32(v32) {
		v15 = v15 + base.I64_extend_i32_u(v22)
		v19 = v26
		v20 = v22 + v20
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L3
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10log_file_t5closeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(-1) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895363), int32(8704678), int32(121))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v13 = F__Z18os_file_close_funci(m, v5)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v13 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(-1)
			} else {
			}
			return
		}
	}
}
func F__ZN11NAMED_ILINKD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16824012)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F_my_free(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v18 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v17
		} else {
		}
		if v17 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v20
		} else {
		}
		F_my_free(m, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN11String_list10append_strEP11st_mem_rootPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v7 = m.G0
	v8 = F_strlen(m, l2)
	mBase = m.M
	v10 = v8 + int32(1)
	v11 = F_alloc_root(m, l1, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			if v10 != 0 {
				base.MemoryCopy(m, v11, l2, v10)
			} else {
			}
			v17 = F_alloc_root(m, l1, int32(8))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v24 = m.ExcPending
				if v24 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v17 == int32(0) {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(0)
					return v11
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v11
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(18586424)
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v17
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v37
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39 + int32(1)
					return v11
				}
			}
		} else {
			return v11
		}
	}
}
func F__ZN11buf_dblwr_t21flush_buffered_writesEm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v58 int64
	_ = v58
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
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
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v165 int64
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int64
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int64
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	v2 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(192)
	m.G0 = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18743104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 4))) = v2
	goto L4
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v14 + int32(192)
	return base.B2i32(v34 != int32(0))
L3:
	;
	if v169 != 0 {
		goto L65
	} else {
		goto L66
	}
L4:
	;
	v22 = v2
	v24 = int32(30)
	goto L7
L6:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L63
	} else {
		goto L64
	}
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v34 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	v139 = int32(27588980)
	v141 = base.B2i32(v33 == v139)
	if v33 == v139 {
		goto L37
	} else {
		goto L38
	}
L9:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27588964, 0, 1))))
	if v38 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v44 = m.G0
	v45 = int32(16)
	v46 = v44 - v45
	m.G0 = v46
	v49 = F___clock_gettime(m, int32(0), v46)
	mBase = m.M
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v51 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))))
	m.G0 = v46 + v45
	v58 = base.I64_div_u_s(v51, int64(1000))
	goto L13
L11:
	;
	goto L12
L12:
	;
	goto L8
L13:
	;
	v62 = int64(1000000000)
	v63 = (v50*int64(1000000)+v58)*int64(1000) + v62
	v65 = base.I64_div_u_s(v63, v62)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 8))) = v65
	v69 = v63 - v65*v62
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = uint32(v69)
	v75 = F___pthread_cond_timedwait(m, int32(27588916), int32(27588888), v14+int32(168))
	mBase = m.M
	if base.Ui32(v17) < base.Ui32(v22) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	F__ZNK10buf_pool_t16print_flush_infoEv(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v106 = v22 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 4))) = v106
	v109 = base.I32_rem_u_s(v106, int32(5))
	if base.Ui32(int32(29)) < base.Ui32(v106) {
		goto L24
	} else {
		goto L25
	}
L17:
	;
	F__ZNK11buf_dblwr_t10print_infoEv(m)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v82 = v14 + int32(28)
	base.MemoryFill(m, v82, int32(0), int32(140))
	v88 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v82)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 188, 4))) = int32(8897611)
	v94 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v88, v14+int32(188))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v98 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v94, v14+int32(184))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m, v98, int32(8844965))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	F__ZN2ib5fatalD2Ev(m, v88)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L6
	} else {
		goto L23
	}
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	v120 = base.I32_rem_u_s(v106, v24)
	if v120 != 0 {
		v22 = v106
		goto L7
	} else {
		goto L30
	}
L25:
	;
	if v109 != 0 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v106
	F__Z21sql_print_informationPKcz(m, int32(8844943), v14)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	F__ZNK10buf_pool_t16print_flush_infoEv(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	F__ZNK11buf_dblwr_t10print_infoEv(m)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v22 = v106
	goto L7
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v106
	F__Z17sql_print_warningPKcz(m, int32(8844943), v14+int32(16))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	F__ZNK10buf_pool_t16print_flush_infoEv(m)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	F__ZNK11buf_dblwr_t10print_infoEv(m)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L33
	}
L33:
	;
	v131 = int32(3600)
	if base.Ui32(v131) <= base.Ui32(v24) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v136 = v131
	goto L36
L35:
	;
	v136 = v24 << (uint(int32(1)) % 32)
	goto L36
L36:
	;
	v22 = v106
	v24 = v136
	goto L7
L37:
	;
	v142 = int32(27588996)
	goto L39
L38:
	;
	v142 = v139
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589012, 0, 4))) = v142
	if v33 == v139 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v146 = int32(27588996)
	goto L42
L41:
	;
	v146 = int32(27588980)
	goto L42
L42:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	if v147 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825308), int32(8703065), int32(639))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L6
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v154 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27588964, 0, 1))) = uint8(v154)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588880, 0, 8)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 8)))
	v169 = base.B2i32(base.Ui32(l0) < base.Ui32(v160)) & base.B2i32(v163 != v165+base.I64_extend_i32_u(l0))
	if v169 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L1
L47:
	;
	v170 = int32(2)
	goto L49
L48:
	;
	v170 = v154
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27588968, 0, 4))) = v170
	v173 = F___pthread_mutex_unlock(m, int32(27588888))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = int32(25)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 8))) = int64(0)
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v180
	v184 = int32(0)
	goto L50
L50:
	;
	v197 = base.AtomicRmwCmpxchg32(m, v179, int32(92), v184, v184+int32(1))
	if v184 != v197 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v203 = v201 & int32(-536870912)
	if v203 == int32(0) {
		goto L3
	} else {
		goto L56
	}
L52:
	;
	if base.Ui32(v197) < base.Ui32(int32(536870912)) {
		v184 = v197
		goto L50
	} else {
		goto L55
	}
L53:
	;
	v201 = v184
	goto L54
L54:
	;
	goto L51
L55:
	;
	v201 = v197
	goto L54
L56:
	;
	if v203 == int32(536870912) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v208 = F__ZN11fil_space_t19acquire_and_prepareEv(m, v179)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L6
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895150), int32(8703065), int32(665))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L6
	} else {
		goto L62
	}
L60:
	;
	if v208 != 0 {
		goto L3
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	goto L1
L63:
	;
	return int32(0)
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v238 = base.AtomicRmwAdd32(m, v235, int32(92), int32(1))
	v242 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 4))))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v248 = F__Z6os_aioRK9IORequestPvym(m, v14+int32(28), v156, v242<<(uint(base.I64_extend_i32_u(v244))%64), l0<<(uint(v244)%32))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v267 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27588872, 0, 4))))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v273 = F__Z6os_aioRK9IORequestPvym(m, v14+int32(28), v156, v267<<(uint(base.I64_extend_i32_u(v269))%64), v160<<(uint(v269)%32))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L63
	} else {
		goto L70
	}
L68:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v257 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27588880, 0, 4))))
	v262 = F__Z6os_aioRK9IORequestPvym(m, v14+int32(28), v156+l0<<(uint(v253)%32), v257<<(uint(base.I64_extend_i32_u(v253))%64), (v160-l0)<<(uint(v253)%32))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	goto L2
L70:
	;
	goto L2
}
func F__ZN11rec_printerD1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(16881796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16881776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16856140)
	v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
	if v9 < int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		if v13 == int32(0) {
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v17 == int32(0) {
			} else {
				v21 = F_malloc_usable_size(m, v13)
				mBase = m.M
				v24 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v21))
			}
		}
		F_dlfree(m, v13)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16855732)
	v32 = F__ZNSt3__26localeD1Ev(m, l0+int32(8))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return int32(0)
	} else {
		v36 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(56))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			return l0
		}
	}
}
func F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if v14 == int32(35) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v19 = F_strncmp(m, v12, int32(8913733), int32(9))
	mBase = m.M
	v22 = base.B2i32(v19 == int32(0))
	goto L4
L3:
	;
	v22 = v2
	goto L4
L4:
	;
	goto L1
L5:
	;
	m.G0 = v10 + int32(16)
	return v146
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = int32(1)
	v27 = v23 + int32(9)
	v28 = F__Z33db_name_is_in_ignore_db_dirs_listPKc(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v101 = int32(1)
	v102 = F__Z33db_name_is_in_ignore_db_dirs_listPKc(m, v23)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L9
	} else {
		goto L32
	}
L9:
	;
	return int32(0)
L10:
	;
	if v28 != 0 {
		v146 = v25
		goto L5
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(v24-int32(202)) < base.Ui32(int32(-192)) {
		v146 = v25
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v36 = v23 + v24
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36-int32(1))), 0, 1))))
	if v39 == int32(32) {
		v146 = v25
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v44 = v27
	v47 = int32(0)
	v48 = int32(1)
	goto L14
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 88, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) int32)(m, int32(18485088), v44, v36)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L9
	} else {
		goto L17
	}
L15:
	;
	v146 = v92 | base.B2i32(base.Ui32(int32(64)) < base.Ui32(v96))
	goto L5
L16:
	;
	v96 = v47 + int32(1)
	if v94 != v36 {
		v44 = v94
		v47 = v96
		v48 = v92
		goto L14
	} else {
		goto L31
	}
L17:
	;
	if int32(2) <= v55 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v92 = int32(0)
	v94 = v44 + v55
	goto L16
L19:
	;
	goto L20
L20:
	;
	v61 = int32(1)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if base.Ui32(v62-int32(46)) < base.Ui32(int32(2)) {
		v146 = v61
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if v62 == int32(92) {
		v146 = v61
		goto L5
	} else {
		goto L22
	}
L22:
	;
	if v62 == int32(126) {
		v146 = v61
		goto L5
	} else {
		goto L23
	}
L23:
	;
	if v48 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v92 = int32(1)
	v94 = v44 + v77
	goto L16
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485864, 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 20, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32, int32, int32, int32) int32)(m, int32(18485760), v10+int32(12), v44, v36)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L9
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
	if v83 == int32(0) {
		v146 = int32(1)
		goto L5
	} else {
		goto L30
	}
L28:
	;
	if int32(0) < v77 {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v92 = int32(0)
	v94 = v44 + int32(1)
	goto L16
L31:
	;
	goto L15
L32:
	;
	if v102 != 0 {
		v146 = v101
		goto L5
	} else {
		goto L33
	}
L33:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v104-int32(193)) < base.Ui32(int32(-192)) {
		v146 = v101
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = v109 + v104
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(1))), 0, 1))))
	if v113 == int32(32) {
		v146 = v101
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v116 = v109
	v119 = v2
	goto L36
L36:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 88, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32, int32, int32) int32)(m, int32(18485088), v116, v110)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L9
	} else {
		goto L39
	}
L37:
	;
	v146 = base.B2i32(base.Ui32(int32(64)) < base.Ui32(v141))
	goto L5
L38:
	;
	v141 = v119 + int32(1)
	if v139 != v110 {
		v116 = v139
		v119 = v141
		goto L36
	} else {
		goto L44
	}
L39:
	;
	if int32(2) <= v127 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v139 = v116 + v127
	goto L38
L41:
	;
	goto L42
L42:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if v133 == int32(0) {
		v146 = int32(1)
		goto L5
	} else {
		goto L43
	}
L43:
	;
	v139 = v116 + int32(1)
	goto L38
L44:
	;
	goto L37
}
func F__ZN12Opt_hints_qb11append_nameEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v8 == int32(24) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v19 == int32(0) {
			return
		} else {
			v24 = F__ZN6String6appendEPKcm(m, l2, int32(8800462), int32(1))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v30 != 0 {
					v31 = l0 + int32(4)
				} else {
					v31 = l0 + int32(68)
				}
				v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
				v37 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, base.I32_wrap_i64(v32), base.I32_wrap_i64(int64(base.Ui64(v32)>>(uint(int64(32))%64))))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					return
				}
			}
		}
	} else {
		if v8 == int32(99) {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v19 == int32(0) {
				return
			} else {
				v24 = F__ZN6String6appendEPKcm(m, l2, int32(8800462), int32(1))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v30 != 0 {
						v31 = l0 + int32(4)
					} else {
						v31 = l0 + int32(68)
					}
					v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
					v37 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, base.I32_wrap_i64(v32), base.I32_wrap_i64(int64(base.Ui64(v32)>>(uint(int64(32))%64))))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						return
					}
				}
			}
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4161, 1))))
			if v13&int32(2) == int32(0) {
				v24 = F__ZN6String6appendEPKcm(m, l2, int32(8800462), int32(1))
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v30 != 0 {
						v31 = l0 + int32(4)
					} else {
						v31 = l0 + int32(68)
					}
					v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
					v37 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, base.I32_wrap_i64(v32), base.I32_wrap_i64(int64(base.Ui64(v32)>>(uint(int64(32))%64))))
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v18 != 0 {
					v24 = F__ZN6String6appendEPKcm(m, l2, int32(8800462), int32(1))
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v30 != 0 {
							v31 = l0 + int32(4)
						} else {
							v31 = l0 + int32(68)
						}
						v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
						v37 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, l2, base.I32_wrap_i64(v32), base.I32_wrap_i64(int64(base.Ui64(v32)>>(uint(int64(32))%64))))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return
						} else {
							return
						}
					}
				} else {
					return
				}
			}
		}
	}
}
func F__ZN12Write_record24prepare_handle_duplicateEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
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
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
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
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 424, 8)))
	if v8 != int64(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	switch l1 - int32(146) {
	case 0, 3:
		goto L6
	default:
		goto L7
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v8
	goto L1
L3:
	;
	goto L4
L4:
	;
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 424, 8))) = v12
	goto L1
L5:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 96, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v49, l1, int32(-4))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L8
	} else {
		goto L13
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4))) = l1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 40, 4)))
	m.T0[v34].(func(*base.Module, int32, int32, int32))(m, v31, l1, int32(0))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L8
	} else {
		goto L11
	}
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v17, l1, int32(-1))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v21 == int32(0) {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 380, 4)))
	m.T0[v41].(func(*base.Module, int32, int64))(m, v38, v39)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	return v44 ^ int32(1)
L13:
	;
	if v53 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 68, 1))))
	if v58 == int32(1) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v93 = F__ZN7handler11get_dup_keyEi(m, v92, l1)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L8
	} else {
		goto L23
	}
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 40, 4)))
	m.T0[v65].(func(*base.Module, int32, int32, int32))(m, v62, l1, int32(2048))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L8
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 64, 4))) = l1
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
	m.T0[v77].(func(*base.Module, int32, int32, int32))(m, v74, l1, int32(0))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L8
	} else {
		goto L21
	}
L20:
	;
	v68 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))) = uint8(v68)
	return v68
L21:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 380, 4)))
	m.T0[v84].(func(*base.Module, int32, int64))(m, v81, v82)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	return v87 ^ int32(1)
L23:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 2))) = uint16(v93)
	v96 = int32(65535)
	if v93&v96 == v96 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v101 = F__ZN12Write_record11on_ha_errorEi(m, l0, int32(121))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L8
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v107 = v105 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 340, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 336, 4))) = v107
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v110 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	return v101
L28:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 120, 4)))
	m.T0[v113].(func(*base.Module, int32, int32))(m, v110, int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L8
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 56, 4)))
	if v117 != int32(1) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 17, 1))))
	if v153&int32(1) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 128, 4)))
	if v121 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 688, 4)))
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 2))))
	if v125 != v126 {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	if v128 == int64(0) {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 64, 4))) = l1
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 40, 4)))
	m.T0[v136].(func(*base.Module, int32, int32, int32))(m, v133, l1, int32(0))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L8
	} else {
		goto L37
	}
L37:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 380, 4)))
	m.T0[v143].(func(*base.Module, int32, int64))(m, v140, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L8
	} else {
		goto L38
	}
L38:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	return v146 ^ int32(1)
L39:
	;
	if v276 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L40:
	;
	v276 = v271
	goto L39
L41:
	;
	v249 = int32(0)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 120, 4)))
	if v251 == v249 {
		v276 = v249
		goto L39
	} else {
		goto L72
	}
L42:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 340, 4)))
	v201 = m.T0[v200].(func(*base.Module, int32, int32) int32)(m, v152, int32(15))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L8
	} else {
		goto L59
	}
L43:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 376, 4)))
	if v158 == int32(-1) {
		goto L42
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 404, 4)))
	if v161 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L45
L47:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 40, 4)))
	m.T0[v195].(func(*base.Module, int32, int32, int32))(m, v192, v189, int32(0))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L8
	} else {
		goto L58
	}
L48:
	;
	v165 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v152, int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L8
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 40, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 128, 4)))
	v185 = F__ZN7handler10ha_rnd_posEPhS0_(m, v152, v183, v184)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L8
	} else {
		goto L56
	}
L51:
	;
	if v165 != 0 {
		v271 = v165
		goto L40
	} else {
		goto L52
	}
L52:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 40, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 4)))
	v171 = F__ZN7handler10ha_rnd_posEPhS0_(m, v168, v169, v170)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L8
	} else {
		goto L53
	}
L53:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	v175 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 352, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 404, 4))) = v175
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 644, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32) int32)(m, v174)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L8
	} else {
		goto L54
	}
L54:
	;
	if v171 != 0 {
		v189 = v171
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L41
L56:
	;
	if v185 == int32(0) {
		goto L41
	} else {
		goto L57
	}
L57:
	;
	v189 = v185
	goto L47
L58:
	;
	v276 = v189
	goto L39
L59:
	;
	if v201 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v203 = m.G1
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+int32(368))), 0, 4)))
	goto L63
L61:
	;
	goto L62
L62:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v208 != 0 {
		v218 = v208
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v276 = v207
	goto L39
L64:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 36, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 112, 4)))
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 2))))
	v226 = int32(0)
	F__Z8key_copyPhPKhPK6st_keyjb(m, v218, v220, v221+v222*int32(120), v226, v226)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L8
	} else {
		goto L68
	}
L65:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 20, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 664, 4)))
	v214 = F_alloc_root(m, v210, v213)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L8
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v214
	if v214 != 0 {
		v218 = v214
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v276 = int32(48)
	goto L39
L68:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4)))
	v233 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 2))))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v236 = F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m, v231, v232, v233, v234, int32(-1))
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L8
	} else {
		goto L69
	}
L69:
	;
	if v236 == int32(0) {
		goto L41
	} else {
		goto L70
	}
L70:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4)))
	m.T0[v244].(func(*base.Module, int32, int32, int32))(m, v241, v236, int32(0))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L8
	} else {
		goto L71
	}
L71:
	;
	v276 = v236
	goto L39
L72:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 116, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 40, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 36, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v254, v255, v256)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L8
	} else {
		goto L73
	}
L73:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	v262 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, v259, v260, int32(5))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L8
	} else {
		goto L74
	}
L74:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 116, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 36, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 40, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v265, v266, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L8
	} else {
		goto L75
	}
L75:
	;
	v271 = v262
	goto L40
L76:
	;
	return int32(0)
L77:
	;
	goto L78
L78:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 64, 4))) = v276
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 40, 4)))
	m.T0[v287].(func(*base.Module, int32, int32, int32))(m, v284, v276, int32(0))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L8
	} else {
		goto L79
	}
L79:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	v292 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 380, 4)))
	m.T0[v294].(func(*base.Module, int32, int64))(m, v291, v292)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L8
	} else {
		goto L80
	}
L80:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	return v297 ^ int32(1)
}
func F__ZN12in_timestamp13value_to_itemEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11, v11__h uint64
	_, _ = v11, v11__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = v4 + l1*int32(24)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 1))) = uint8(v8)
	base.Simd_p_fx654(m, v7, l2)
	return
}
func F__ZN13Create_func_x12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18521900)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(18522012)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v46, v46__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16467992)
		} else {
		}
		return v7
	}
}
func F__ZN13Create_func_y12create_1_argEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int64
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(152))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = F__ZN4ItemC2EP3THD(m, v7, l1)
			mBase = m.M
			v18 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 4))) = v18
			v20 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 4))) = v20
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 1))) = uint8(v18)
			v24 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 4))) = l2
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 8))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 4))) = v17 + int32(88)
			v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))))
			v36 = v34 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 2))) = uint16(v36)
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(18521900)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(18522012)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 2))) = uint16(v38)
			v46, v46__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v17, int32(132), v46, v46__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 2))) = uint16(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16468952)
		} else {
		}
		return v7
	}
}
func F__ZN13Ed_connectionD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v9
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 4))) = int32(0)
	goto L13
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 4))) = v15
	base.Simd_p_fx658(m, v12, v7)
	goto L6
L5:
	;
	goto L3
L6:
	;
	F_free_root(m, v7+int32(8), int32(0))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 700, 4))) = v14
	if v14 != 0 {
		v12 = v14
		goto L4
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L5
L13:
	;
	v43 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v43
	v47 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 2))) = uint16(v47)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
	if v49 == v47 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	F__ZN12Warning_infoD2Ev(m, l0+int32(568))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L10
	} else {
		goto L25
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L10
	} else {
		goto L24
	}
L16:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10192, 8)))
	F__ZN12Warning_info5clearEy(m, v66, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L23
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = int64(0)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 80, 4))) = v57
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v57)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
	if v63 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v64 = v61
	goto L22
L21:
	;
	v64 = v57
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v64
	goto L16
L23:
	;
	goto L14
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	m.G0 = v7 + int32(48)
	return
}
func F__ZN13PageConverterclEP11buf_block_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int64
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v289 int64
	_ = v289
	var v291 int64
	_ = v291
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int64
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v348 int64
	_ = v348
	var v353 int32
	_ = v353
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int64
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int64
	_ = v478
	var v479 int64
	_ = v479
	var v481 int64
	_ = v481
	var v483 int64
	_ = v483
	var v486 int64
	_ = v486
	var v488 int64
	_ = v488
	var v490 int64
	_ = v490
	var v492 int64
	_ = v492
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int64
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int64
	_ = v529
	var v530 int64
	_ = v530
	var v532 int64
	_ = v532
	var v534 int64
	_ = v534
	var v537 int64
	_ = v537
	var v539 int64
	_ = v539
	var v541 int64
	_ = v541
	var v543 int64
	_ = v543
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int64
	_ = v570
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v592 int64
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v696 int32
	_ = v696
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v734 int32
	_ = v734
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v850 int32
	_ = v850
	var v855 int32
	_ = v855
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v886 int32
	_ = v886
	var v892 int32
	_ = v892
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v919 int32
	_ = v919
	var v927 int32
	_ = v927
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v948 int32
	_ = v948
	var v972 int32
	_ = v972
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1008 int32
	_ = v1008
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1019 int32
	_ = v1019
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1028 int64
	_ = v1028
	var v1031 int64
	_ = v1031
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1088 int32
	_ = v1088
	var v1089 int32
	_ = v1089
	var v1096 int32
	_ = v1096
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1114 int32
	_ = v1114
	var v1118 int32
	_ = v1118
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1132 int32
	_ = v1132
	var v1134 int64
	_ = v1134
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1248 int32
	_ = v1248
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1340 int32
	_ = v1340
	var v1343 int32
	_ = v1343
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1374 int32
	_ = v1374
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1413 int32
	_ = v1413
	var v1417 int32
	_ = v1417
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	v3 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v33 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v29, v3, v3, int32(-1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v33 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v38 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v39 = int32(1)
	v41 = base.AtomicRmwSub32(m, v33, int32(180), v39)
	v43 = F__Z17buf_LRU_free_pageP10buf_page_tb(m, v33, v39)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v47 = m.G0
	v49 = v47 - int32(144)
	m.G0 = v49
	v52 = v27 + int32(14)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v53 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v46 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	goto L5
L7:
	;
	v55 = v53
	goto L9
L8:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v55 = v54
	goto L9
L9:
	;
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 24, 2))))
	v57 = int32(8)
	v61 = v56<<(uint(v57)%32) | int32(base.Ui32(v56)>>(uint(v57)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 2))) = uint16(v61)
	v63 = int32(37)
	v65 = v61 & int32(65535)
	switch v65 {
	case 0, 3, 4, 5, 7, 10, 11, 12:
		v137 = v3
		goto L19
	case 1, 2, 13, 14, 15, 16, 17:
		goto L17
	case 6:
		v1356 = l0
		v1357 = l1
		v1365 = v63
		v1369 = v49
		v1374 = v27
		goto L10
	case 8:
		goto L21
	case 9:
		goto L20
	case 18:
		goto L13
	default:
		goto L18
	}
L10:
	;
	m.G0 = v1369 + int32(144)
	if v1365 != 0 {
		goto L241
	} else {
		goto L242
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 26, 8))) = int64(0)
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1331 = int32(16)
	v1334 = int32(-16711936)
	v1336 = int32(8)
	v1340 = int32(base.Ui32((v1330^base.I32_rotr(v1330, v1331))&v1334)>>(uint(v1336)%32)) ^ base.I32_rotr(v1330, v1336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 38, 4))) = v1340
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 4))) = v1340
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 54, 4))) = int32(base.Ui32((v1343^base.I32_rotr(v1343, v1331))&v1334)>>(uint(v1336)%32)) ^ base.I32_rotr(v1343, v1336)
	v1356 = l0
	v1357 = l1
	v1365 = int32(0)
	v1369 = v49
	v1374 = v27
	goto L10
L12:
	;
	v1325 = F__ZN2ib4warnD2Ev(m, v78)
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L1
	} else {
		goto L240
	}
L13:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v200 != 0 {
		goto L74
	} else {
		goto L75
	}
L14:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	if v192 == int32(0) {
		goto L13
	} else {
		goto L71
	}
L15:
	;
	v190 = F__ZN2ib4warnD2Ev(m, v161)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L1
	} else {
		goto L70
	}
L16:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8825652), int32(8702168), int32(2112))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L69
	}
L17:
	;
	base.MemoryFill(m, v49, int32(0), int32(140))
	v161 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v49)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L1
	} else {
		goto L61
	}
L18:
	;
	if base.Ui32(v65-int32(17854)) < base.Ui32(int32(2)) {
		goto L14
	} else {
		goto L60
	}
L19:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v139 != 0 {
		goto L57
	} else {
		goto L58
	}
L20:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v97 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v66 != 0 {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v67 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v71 = v70
	goto L25
L24:
	;
	v71 = v67
	goto L25
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 38, 4)))
	if v72 != v73 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	base.MemoryFill(m, v49, int32(0), int32(140))
	v78 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v49)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 34, 4)))
	if v93 == int32(0) {
		v1356 = l0
		v1357 = l1
		v1365 = v63
		v1369 = v49
		v1374 = v27
		goto L10
	} else {
		goto L35
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 140, 4))) = int32(8679790)
	goto L30
L30:
	;
	v84 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v78, v49+int32(140))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v86 = int32(m.ExcTag)
	v87 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v49
	v90 = F__ZN2ib4warnD2Ev(m, v78)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	goto L12
L34:
	;
	{
		m.ExcTag = uint32(v86)
		m.ExcVals[0] = uint64(v87)
		m.ExcPending = 1
	}
	goto L1
L35:
	;
	goto L11
L36:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v101 = v100
	goto L38
L37:
	;
	v101 = v97
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v96
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v103 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if v103 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 170, 4)))
	if v118 == int32(16777216) {
		v137 = v3
		goto L19
	} else {
		goto L46
	}
L42:
	;
	goto L41
L43:
	;
	F_dlfree(m, v103)
	mBase = m.M
	goto L42
L44:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v107 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v111 = F_malloc_usable_size(m, v103)
	mBase = m.M
	v114 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v111))
	goto L43
L46:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v122 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v126 = int32(512) << (uint(v122) % 32)
	goto L49
L48:
	;
	v126 = v125
	goto L49
L49:
	;
	v128 = F__ZnwmRKSt9nothrow_t(m, v126, int32(16489012))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v128
	if v128 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v137 = int32(13)
	goto L19
L52:
	;
	goto L53
L53:
	;
	if v126 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	base.MemoryCopy(m, v128, v101, v126)
	goto L56
L55:
	;
	goto L56
L56:
	;
	v137 = v3
	goto L19
L57:
	;
	v141 = v139
	goto L59
L58:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v141 = v140
	goto L59
L59:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v148 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 34, 4))) = int32(base.Ui32((v142^base.I32_rotr(v142, int32(16)))&int32(-16711936))>>(uint(v148)%32)) ^ base.I32_rotr(v142, v148)
	v1356 = l0
	v1357 = l1
	v1365 = v137
	v1369 = v49
	v1374 = v27
	goto L10
L60:
	;
	goto L17
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 140, 4))) = int32(8897713)
	goto L62
L62:
	;
	v167 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v161, v49+int32(140))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v178 = int32(m.ExcTag)
	v179 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v49
	v182 = F__ZN2ib4warnD2Ev(m, v161)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L68
	}
L65:
	;
	v169 = F__ZN2ib6loggerlsItEERS0_RKT_(m, v167, v52)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 140, 4))) = int32(8897159)
	v175 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v169, v49+int32(140))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	goto L15
L68:
	;
	{
		m.ExcTag = uint32(v178)
		m.ExcVals[0] = uint64(v179)
		m.ExcPending = 1
	}
	goto L1
L69:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L70:
	;
	v1356 = l0
	v1357 = l1
	v1365 = v63
	v1369 = v49
	v1374 = v27
	goto L10
L71:
	;
	v196 = F__Z18buf_zip_decompressP11buf_block_tb(m, l1, int32(1))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L72
	}
L72:
	;
	if v196 == int32(0) {
		v1356 = l0
		v1357 = l1
		v1365 = v63
		v1369 = v49
		v1374 = v27
		goto L10
	} else {
		goto L73
	}
L73:
	;
	goto L13
L74:
	;
	v202 = v200
	goto L76
L75:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v202 = v201
	goto L76
L76:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v209 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 34, 4))) = int32(base.Ui32((v203^base.I32_rotr(v203, int32(16)))&int32(-16711936))>>(uint(v209)%32)) ^ base.I32_rotr(v203, v209)
	v215 = m.G0
	v217 = v215 - int32(160)
	m.G0 = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v222 != 0 {
		goto L81
	} else {
		goto L82
	}
L77:
	;
	m.G0 = v1313 + int32(160)
	v1356 = v1298
	v1357 = v1299
	v1365 = v1301
	v1369 = v1311
	v1374 = v1316
	goto L10
L78:
	;
	v1295 = F__ZN2ib4warnD2Ev(m, v387)
	mBase = m.M
	v1296 = m.ExcPending
	if v1296 != 0 {
		goto L1
	} else {
		goto L239
	}
L79:
	;
	v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 54, 2))))
	if v587 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L80:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 56, 8))) = int64(0)
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v580 == int32(0) {
		goto L79
	} else {
		goto L140
	}
L81:
	;
	v226 = int32(512) << (uint(v222) % 32)
	goto L83
L82:
	;
	v226 = v225
	goto L83
L83:
	;
	if v226 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v227 = v226
	goto L86
L85:
	;
	v227 = v225
	goto L86
L86:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v230 = base.I32_wrap_i64(v229)
	if v219 == (int32(0)-v227)&v230 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v233 == int32(0) {
		v1298 = l0
		v1299 = l1
		v1301 = v3
		v1311 = v49
		v1313 = v217
		v1316 = v27
		goto L77
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8542900), int32(8702168), int32(604))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L1
	} else {
		goto L139
	}
L90:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v248 = base.B2i32(base.Ui32(v238) < base.Ui32(int32(14)))
	if base.Ui32(v238) < base.Ui32(int32(14)) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v249 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v238)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L93
L92:
	;
	v249 = int32(40)
	goto L93
L93:
	;
	if base.Ui32(v238) < base.Ui32(int32(14)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v256 = int32(20) - v238
	goto L96
L95:
	;
	v256 = int32(6)
	goto L96
L96:
	;
	if base.Ui32(v238) < base.Ui32(int32(14)) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v265 = int32(base.Ui32(int32(1048576))>>(uint(v238)%32)) - int32(1)
	goto L99
L98:
	;
	v265 = int32(63)
	goto L99
L99:
	;
	v267 = int32(1)
	v268 = v265 & v230 << (uint(v267) % 32)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v249*int32(base.Ui32((v226-int32(1))&v230)>>(uint(v256)%32))+int32(base.Ui32(v268)>>(uint(int32(3))%32)))), 174, 1))))
	if int32(base.Ui32(v272)>>(uint(v268&int32(6))%32))&v267 != 0 {
		v1298 = l0
		v1299 = l1
		v1301 = v3
		v1311 = v49
		v1313 = v217
		v1316 = v27
		goto L77
	} else {
		goto L100
	}
L100:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+int32(66))), 0, 8)))
	v282 = int64(56)
	v284 = int64(65280)
	v286 = int64(40)
	v289 = int64(16711680)
	v291 = int64(24)
	v293 = int64(4278190080)
	v295 = int64(8)
	v316 = v281<<(uint(v282)%64) | v281&v284<<(uint(v286)%64) | (v281&v289<<(uint(v291)%64) | v281&v293<<(uint(v295)%64)) | (int64(base.Ui64(v281)>>(uint(v295)%64))&v293 | int64(base.Ui64(v281)>>(uint(v291)%64))&v289 | (int64(base.Ui64(v281)>>(uint(v286)%64))&v284 | int64(base.Ui64(v281)>>(uint(v282)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 144, 8))) = v316
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 8)))
	if v320 != v316 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 44, 4)))
	if v322 != 0 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	v422 = v319
	goto L103
L103:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 1))))
	if v443 != int32(1) {
		goto L124
	} else {
		goto L125
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v327
	v422 = v327
	goto L103
L105:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 48, 4)))
	v327 = v323
	v329 = v322
	goto L108
L106:
	;
	goto L107
L107:
	;
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 1))))
	if v378 != 0 {
		goto L112
	} else {
		goto L113
	}
L108:
	;
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 8)))
	if v316 == v348 {
		goto L104
	} else {
		goto L110
	}
L109:
	;
	goto L107
L110:
	;
	v353 = v329 - int32(1)
	if v353 != 0 {
		v327 = v327 + int32(72)
		v329 = v353
		goto L108
	} else {
		goto L111
	}
L111:
	;
	goto L109
L112:
	;
	v1298 = l0
	v1299 = l1
	v1301 = int32(0)
	v1311 = v49
	v1313 = v217
	v1316 = v27
	goto L77
L113:
	;
	goto L114
L114:
	;
	v381 = v217 + int32(4)
	base.MemoryFill(m, v381, int32(0), int32(140))
	v387 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v381)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 156, 4))) = int32(8926343)
	goto L116
L116:
	;
	v393 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v387, v217+int32(156))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v411 = int32(m.ExcTag)
	v412 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v217
	v415 = F__ZN2ib4warnD2Ev(m, v387)
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L1
	} else {
		goto L123
	}
L119:
	;
	v397 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v393, v217+int32(144))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 156, 4))) = int32(8925593)
	v403 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v397, v217+int32(156))
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L118
	} else {
		goto L121
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 156, 4))) = v230
	v408 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v403, v217+int32(156))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L118
	} else {
		goto L122
	}
L122:
	;
	goto L78
L123:
	;
	{
		m.ExcTag = uint32(v411)
		m.ExcVals[0] = uint64(v412)
		m.ExcPending = 1
	}
	goto L1
L124:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 4)))
	if v448 != v230 {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 48, 4)))
	if v446 != 0 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v1298 = l0
	v1299 = l1
	v1301 = int32(0)
	v1311 = v49
	v1313 = v217
	v1316 = v27
	goto L77
L127:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 48, 4)))
	v478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 8)))
	v479 = int64(56)
	v481 = int64(65280)
	v483 = int64(40)
	v486 = int64(16711680)
	v488 = int64(24)
	v490 = int64(4278190080)
	v492 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+int32(66))), 0, 8))) = v478<<(uint(v479)%64) | v478&v481<<(uint(v483)%64) | (v478&v486<<(uint(v488)%64) | v478&v490<<(uint(v492)%64)) | (int64(base.Ui64(v478)>>(uint(v492)%64))&v490 | int64(base.Ui64(v478)>>(uint(v488)%64))&v486 | (int64(base.Ui64(v478)>>(uint(v483)%64))&v481 | int64(base.Ui64(v478)>>(uint(v479)%64))))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v515 != 0 {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v452 = base.I32_wrap_i64(int64(base.Ui64(v229) >> (uint(int64(32)) % 64)))
	v458 = int32(8)
	v462 = int32(base.Ui32((v452^base.I32_rotr(v452, int32(16)))&int32(-16711936))>>(uint(v458)%32)) ^ base.I32_rotr(v452, v458)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 84, 4))) = v462
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 74, 4))) = v462
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v465 == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 84, 4))) = v462
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 74, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 74, 4))) = v470
	goto L127
L130:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 66, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 66, 8))) = v517
	goto L132
L131:
	;
	goto L132
L132:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 48, 4)))
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 24, 1))))
	if v521&int32(64) != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 20, 4)))
	if v524 == v230 {
		goto L79
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v526 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 64, 2))))
	if v526 != 0 {
		goto L80
	} else {
		goto L137
	}
L136:
	;
	goto L80
L137:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v529 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 72, 8)))
	v530 = int64(56)
	v532 = int64(65280)
	v534 = int64(40)
	v537 = int64(16711680)
	v539 = int64(24)
	v541 = int64(4278190080)
	v543 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 56, 8))) = v529<<(uint(v530)%64) | v529&v532<<(uint(v534)%64) | (v529&v537<<(uint(v539)%64) | v529&v541<<(uint(v543)%64)) | (int64(base.Ui64(v529)>>(uint(v543)%64))&v541 | int64(base.Ui64(v529)>>(uint(v539)%64))&v537 | (int64(base.Ui64(v529)>>(uint(v534)%64))&v532 | int64(base.Ui64(v529)>>(uint(v530)%64))))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4)))
	if v566 == int32(0) {
		goto L79
	} else {
		goto L138
	}
L138:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v570 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 56, 8))) = v570
	goto L79
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L140:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 56, 8))) = int64(0)
	goto L79
L141:
	;
	v592 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 8)))
	if v592 != int64(-1) {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	goto L143
L143:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 64, 2))))
	if v597 != 0 {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	v595 = int32(37)
	goto L146
L145:
	;
	v595 = int32(0)
	goto L146
L146:
	;
	v1298 = l0
	v1299 = l1
	v1301 = v595
	v1311 = v49
	v1313 = v217
	v1316 = v27
	goto L77
L147:
	;
	v1298 = l0
	v1299 = l1
	v1301 = int32(0)
	v1311 = v49
	v1313 = v217
	v1316 = v27
	goto L77
L148:
	;
	goto L149
L149:
	;
	v599 = int32(0)
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 36, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v604
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v610 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 42, 1))))
	if v599 <= v610 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v1298 = v1270
	v1299 = v1271
	v1301 = v1294
	v1311 = v1283
	v1313 = v1285
	v1316 = v1288
	goto L77
L151:
	;
	v613 = int32(101)
	goto L153
L152:
	;
	v613 = int32(99)
	goto L153
L153:
	;
	v614 = v607 + v613
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v614
	v618 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614-int32(2))), 0, 2))))
	v619 = int32(8)
	v625 = (v618<<(uint(v619)%32) | int32(base.Ui32(v618)>>(uint(v619)%32))) & int32(65535)
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	v628 = int32(0)
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v632 = v614 & (v628 - v630)
	v633 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 42, 1))))
	if v633 < v628 {
		goto L156
	} else {
		goto L157
	}
L154:
	;
	v1270 = l0
	v1271 = l1
	v1283 = v49
	v1285 = v217
	v1288 = v27
	v1294 = v1248
	goto L150
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(0)
	v1248 = int32(37)
	goto L154
L156:
	;
	if v618 == int32(0) {
		goto L155
	} else {
		goto L159
	}
L157:
	;
	v643 = v625
	v644 = int32(116)
	goto L158
L158:
	;
	if base.Ui32(v643) < base.Ui32(v644) {
		goto L155
	} else {
		goto L160
	}
L159:
	;
	v643 = (v630 - int32(1)) & (v625 + v614)
	v644 = int32(112)
	goto L158
L160:
	;
	v648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+int32(40))), 0, 2))))
	v649 = int32(8)
	if base.Ui32((v648<<(uint(v649)%32)|int32(base.Ui32(v648)>>(uint(v649)%32)))&int32(65535)) < base.Ui32(v643) {
		goto L155
	} else {
		goto L161
	}
L161:
	;
	v660 = v602 & int32(1)
	v661 = v643 + v632
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v661
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 8, 4)))
	if v664 != int32(-1) {
		v712 = v599
		v713 = v3
		goto L164
	} else {
		goto L165
	}
L162:
	;
	v724 = v721
	v725 = v661
	v727 = v630
	v734 = v718
	v742 = v719
	v743 = v720
	goto L174
L163:
	;
	v718 = v667
	v719 = int32(1)
	v720 = v670
	v721 = int32(1)
	goto L162
L164:
	;
	v718 = v712
	v719 = v3
	v720 = v713
	v721 = int32(0)
	goto L162
L165:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 48, 4)))
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 32, 4)))
	v670 = int32(base.Ui32(v668) >> (uint(int32(20)) % 32))
	if (v670^v668)&int32(1023) == int32(0) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 24, 1))))
	if v676&int32(64) == int32(0) {
		v712 = v667
		v713 = v670
		goto L164
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v685 = int32(37)
	if (v630-int32(1))&v661&int32(65531) == int32(112) {
		v1248 = v685
		goto L154
	} else {
		goto L171
	}
L169:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 64, 4)))
	if v682 == int32(0) {
		v712 = v667
		v713 = v670
		goto L164
	} else {
		goto L170
	}
L170:
	;
	goto L168
L171:
	;
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661+v660-int32(6))), 0, 1))))
	if v696&int32(16) == int32(0) {
		v1248 = v685
		goto L154
	} else {
		goto L172
	}
L172:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 16, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 64, 4)))
	if base.B2i32(v703 == int32(0))^int32(base.Ui32(v696&int32(32))>>(uint(int32(5))%32)) != 0 {
		goto L163
	} else {
		goto L173
	}
L173:
	;
	v1248 = v685
	goto L154
L174:
	;
	if v724 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v626 != v604 {
		goto L186
	} else {
		goto L187
	}
L177:
	;
	if v725&(v727-int32(1))&int32(65531) == int32(112) {
		v1270 = l0
		v1271 = l1
		v1283 = v49
		v1285 = v217
		v1288 = v27
		v1294 = int32(0)
		goto L150
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 4)))
	v781 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v725, v734, v775, v743&int32(1023), int32(-1), l0+int32(1388))
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L1
	} else {
		goto L185
	}
L180:
	;
	v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725+v660-int32(6))), 0, 1))))
	v761 = v759 & int32(32)
	if v761 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	if v626 != v604 {
		v785 = int32(1)
		goto L176
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 48, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 32, 4)))
	v724 = int32(1)
	v734 = v768
	v742 = base.B2i32(v761 == int32(0))
	v743 = int32(base.Ui32(v769) >> (uint(int32(20)) % 32))
	goto L174
L184:
	;
	goto L183
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 4))) = v781
	v785 = v742
	goto L176
L186:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v785 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L187:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 4)))
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 5, 1))))
	if v788&int32(64) != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v791 = int32(0)
	v793 = m.G0
	v795 = v793 - int32(16)
	m.G0 = v795
	v797 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 2, 2))))
	if v797 == v791 {
		v972 = v791
		goto L191
	} else {
		goto L192
	}
L189:
	;
	v980 = v787
	goto L190
L190:
	;
	v1002 = int32(1)
	v1003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 28, 4)))
	v1008 = int32(base.Ui32(v1004)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v1008) <= base.Ui32(v1002) {
		goto L210
	} else {
		goto L211
	}
L191:
	;
	m.G0 = v795 + int32(16)
	if v972 != 0 {
		v1248 = v972
		goto L154
	} else {
		goto L209
	}
L192:
	;
	v801 = l0 - int32(-64)
	v804 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+int32(6))), 0, 2))))
	if v804&int32(49152) != int32(16384) {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 1464, 4)))
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v939)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 8, 4))) = v940
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 4, 4))) = v927
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4))) = v919
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, v938, int32(2), int32(1817), int32(8506563), v795)
	mBase = m.M
	v948 = m.ExcPending
	if v948 != 0 {
		goto L1
	} else {
		goto L208
	}
L194:
	;
	v838 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 2, 2))))
	if base.Ui32(v838) < base.Ui32(int32(2)) {
		v972 = v791
		goto L191
	} else {
		goto L199
	}
L195:
	;
	v810 = v804 & int32(16383)
	if base.Ui32(v810) < base.Ui32(int32(20)) {
		v919 = v791
		v927 = v810
		goto L193
	} else {
		goto L196
	}
L196:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v822 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725+v810-int32(20))), 0, 4))) = int32(base.Ui32((v816^base.I32_rotr(v816, int32(16)))&int32(-16711936))>>(uint(v822)%32)) ^ base.I32_rotr(v816, v822)
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 172, 4)))
	if v829 == int32(0) {
		goto L194
	} else {
		goto L197
	}
L197:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m, v828, v725, v832, v787, int32(0), v801)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L1
	} else {
		goto L198
	}
L198:
	;
	goto L194
L199:
	;
	v850 = int32(1)
	v855 = v787 + int32(8)
	goto L200
L200:
	;
	v868 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 2))))
	if v868&int32(49152) != int32(16384) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	v972 = v791
	goto L191
L202:
	;
	v910 = v850 + int32(1)
	v911 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 2, 2))))
	if base.Ui32(v910) < base.Ui32(v911) {
		v850 = v910
		v855 = v855 + int32(2)
		goto L200
	} else {
		goto L207
	}
L203:
	;
	v873 = int32(16383)
	v874 = v868 & v873
	v877 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855-int32(2))), 0, 2))))
	v880 = v874 - v877&v873
	if base.Ui32(v880) < base.Ui32(int32(20)) {
		v919 = v850
		v927 = v880
		goto L193
	} else {
		goto L204
	}
L204:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v892 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725+v874-int32(20))), 0, 4))) = int32(base.Ui32((v886^base.I32_rotr(v886, int32(16)))&int32(-16711936))>>(uint(v892)%32)) ^ base.I32_rotr(v886, v892)
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 172, 4)))
	if v899 == int32(0) {
		goto L202
	} else {
		goto L205
	}
L205:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 4)))
	F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m, v898, v725, v902, v787, v850, v801)
	mBase = m.M
	v904 = m.ExcPending
	if v904 != 0 {
		goto L1
	} else {
		goto L206
	}
L206:
	;
	goto L202
L207:
	;
	goto L201
L208:
	;
	v972 = int32(37)
	goto L191
L209:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 4)))
	v980 = v977
	goto L190
L210:
	;
	v1011 = v1002
	goto L212
L211:
	;
	v1011 = v1008
	goto L212
L212:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 172, 4)))
	if v1013 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m, v1012, v725, v980, v1011, int64(0), int64(36028797018963968), l0-int32(-64))
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L1
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	v1023 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980+v1011<<(uint(int32(1))%32))), 4, 2))))
	v1026 = v725 + v1023&int32(16383)
	v1028 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16858894, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 5, 8))) = v1028
	v1031 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16858889, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 0, 8))) = v1031
	goto L186
L216:
	;
	goto L186
L217:
	;
	v724 = int32(0)
	v725 = v1213
	v727 = v1214
	v742 = v785
	goto L174
L218:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v1172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169-int32(2))), 0, 2))))
	v1173 = int32(8)
	v1179 = (v1172<<(uint(v1173)%32) | int32(base.Ui32(v1172)>>(uint(v1173)%32))) & int32(65535)
	v1181 = int32(0)
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1185 = (v1181 - v1183) & v1169
	v1186 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 42, 1))))
	if v1186 < v1181 {
		goto L233
	} else {
		goto L234
	}
L219:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 52, 4))) = v1060 + int32(1)
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 168, 4)))
	v1068 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065+int32(54))), 0, 2))))
	v1069 = int32(8)
	if base.Ui32((v1068<<(uint(v1069)%32)|int32(base.Ui32(v1068)>>(uint(v1069)%32)))&int32(65535)) < base.Ui32(int32(2)) {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 60, 4))) = v1160 + int32(1)
	goto L218
L222:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 64, 4))) = v1156 + int32(1)
	goto L218
L223:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 4)))
	v1079 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 4, 2))))
	if v1079&int32(16384) != 0 {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m, l0+int32(48), v1078, l0-int32(-64))
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L1
	} else {
		goto L232
	}
L225:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 20, 4)))
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4)))
	if v1083 == v1084 {
		goto L224
	} else {
		goto L226
	}
L226:
	;
	v1088 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065+int32(40))), 0, 2))))
	v1089 = int32(8)
	v1096 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 42, 1))))
	if int32(0) <= v1096 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1099 = int32(-125)
	goto L229
L228:
	;
	v1099 = int32(-120)
	goto L229
L229:
	;
	v1103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065+int32(46))), 0, 2))))
	v1104 = int32(8)
	v1114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 2, 2))))
	v1118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+int32(4)+v1114<<(uint(int32(1))%32))), 0, 2))))
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 24, 4)))
	v1132 = base.I32_div_u_s(v1126*(v1127&int32(63)), int32(100))
	if base.Ui32((v1088<<(uint(v1089)%32)|int32(base.Ui32(v1088)>>(uint(v1089)%32))+v1099-(v1103<<(uint(v1104)%32)|int32(base.Ui32(v1103)>>(uint(v1104)%32))))&int32(65535)-(v1118&int32(16383)+v1079&int32(8191))) < base.Ui32(v1132) {
		goto L222
	} else {
		goto L230
	}
L230:
	;
	v1134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 8, 8)))
	if v1134 == int64(-1) {
		goto L222
	} else {
		goto L231
	}
L231:
	;
	goto L224
L232:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 56, 4))) = v1144 + int32(1)
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v1213 = v1150
	v1214 = v1149
	goto L217
L233:
	;
	if v1172 == int32(0) {
		goto L155
	} else {
		goto L236
	}
L234:
	;
	v1196 = v1179
	v1197 = int32(116)
	goto L235
L235:
	;
	if base.Ui32(v1196) < base.Ui32(v1197) {
		goto L155
	} else {
		goto L237
	}
L236:
	;
	v1196 = (v1183 - int32(1)) & (v1179 + v1169)
	v1197 = int32(112)
	goto L235
L237:
	;
	v1201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185+int32(40))), 0, 2))))
	v1202 = int32(8)
	if base.Ui32((v1201<<(uint(v1202)%32)|int32(base.Ui32(v1201)>>(uint(v1202)%32)))&int32(65535)) < base.Ui32(v1196) {
		goto L155
	} else {
		goto L238
	}
L238:
	;
	v1210 = v1185 + v1196
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v1210
	v1213 = v1210
	v1214 = v1183
	goto L217
L239:
	;
	v1298 = l0
	v1299 = l1
	v1301 = int32(0)
	v1311 = v49
	v1313 = v217
	v1316 = v27
	goto L77
L240:
	;
	goto L11
L241:
	;
	m.G0 = v1374 + int32(16)
	return v1365
L242:
	;
	v1384 = v1357 + int32(172)
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 32, 4)))
	v1387 = v1385 & int32(16)
	v1388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1357)), 172, 4)))
	if v1388 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v1390 = v1388
	goto L245
L244:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1357)), 168, 4)))
	v1390 = v1389
	goto L245
L245:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 16, 8))) = int64(0)
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1384)), 0, 4)))
	if v1393 == int32(0) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v1396 = int32(0)
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1357)), 168, 4)))
	F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb(m, v1396, v1397, v1396, base.B2i32(v1387 != v1396))
	mBase = m.M
	v1402 = m.ExcPending
	if v1402 != 0 {
		goto L1
	} else {
		goto L249
	}
L247:
	;
	goto L248
L248:
	;
	v1403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 14, 2))))
	if base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v1403-int32(17854)))&base.B2i32(v1403 != int32(18)) == int32(0) {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	goto L241
L250:
	;
	v1413 = int32(0)
	F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb(m, v1413, v1393, v1384, base.B2i32(v1387 != v1413))
	mBase = m.M
	v1417 = m.ExcPending
	if v1417 != 0 {
		goto L1
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	v1420 = base.AtomicLoad32_16u(m, v1357, int32(178))
	v1422 = v1420 & int32(7)
	if v1422 != 0 {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	goto L241
L254:
	;
	v1425 = int32(512) << (uint(v1422) % 32)
	goto L256
L255:
	;
	v1425 = int32(0)
	goto L256
L256:
	;
	F__Z29buf_flush_update_zip_checksumPhm(m, v1393, v1425)
	mBase = m.M
	v1427 = m.ExcPending
	if v1427 != 0 {
		goto L1
	} else {
		goto L257
	}
L257:
	;
	goto L241
}
func F__ZN13Sql_condition24set_builtin_message_textEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4)))
	if v5 != 0 {
		v6 = F_strdup_root(m, v5, l1)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			v8 = v6
			v9 = F_strlen(m, v8)
			mBase = m.M
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406128, 0, 4)))
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
			if v12 == int32(1) {
				v15 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))) = uint8(v15)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
				F_my_free(m, v17)
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v9
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v8
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v11
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v8
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v11
				return
			}
		}
	} else {
		v8 = l1
		v9 = F_strlen(m, v8)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406128, 0, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))))
		if v12 == int32(1) {
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 1))) = uint8(v15)
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
			F_my_free(m, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v8
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v11
				return
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v11
			return
		}
	}
}
func F__ZN13SysTablespace8shutdownEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	F__ZN10Tablespace8shutdownEv(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
		v6 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))) = uint8(v6)
		return
	}
}
func F__ZN13cmp_item_real9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(24))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			v16, v16__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v6, int32(8), v16, v16__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16255616)
		} else {
		}
		return v6
	}
}
func F__ZN13cmp_item_time11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v3 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+int32(372))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 340, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int64)(m, l1, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v9
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v12)
		return
	}
}
func F__ZN14Create_sp_func14create_with_dbEP3THDRK23Lex_ident_db_normalizedRK17Lex_ident_routinebP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	v5 = l4
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = int32(18561408)
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(8), v18, v18__h)
	if l5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v148
L2:
	;
	v21 = l5
	goto L6
L3:
	;
	v63 = int32(0)
	goto L4
L4:
	;
	goto L12
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v63 = base.B2i32(int32(0) < v49)
	goto L4
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	if v32 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v40
	v42 = int32(0)
	F_my_error(m, int32(1584), v42, v13)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 68, 1))))
	if v35&int32(8) == int32(0) {
		v21 = v31
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	v148 = v42
	goto L1
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v66 = F_alloc_root(m, v64, int32(20))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v66 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 8))) = v74
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 1))) = uint8(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 8))) = v76
	goto L19
L18:
	;
	goto L19
L19:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4396, 4)))
	F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name(m, l1+int32(2648), l1, v82, v66, v13+int32(28), v13+int32(8))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v89 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2792, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	if v63 != 0 {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v94 = v15 + int32(4)
	v96 = l1 + int32(12)
	F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m, v92, v94, v96, v66)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	if v99 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m, int32(18561416), v94, v96, v13+int32(8))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L10
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 4))) = v144 & int32(-2049)
	v148 = v143
	goto L1
L27:
	;
	v136 = int32(0)
	if v113 == v136 {
		v143 = v136
		goto L26
	} else {
		goto L43
	}
L28:
	;
	goto L31
L29:
	;
	goto L30
L30:
	;
	goto L36
L31:
	;
	v113 = F_alloc_root(m, v109, int32(280))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L10
	} else {
		goto L35
	}
L34:
	;
	goto L27
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v122 = F_alloc_root(m, v109, int32(280))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v130 = int32(0)
	if v122 == v130 {
		v143 = v130
		goto L26
	} else {
		goto L41
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L10
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v134 = F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler(m, v122, l1, v111, v66, v133)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L10
	} else {
		goto L42
	}
L42:
	;
	v143 = v134
	goto L26
L43:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	v140 = F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE(m, v113, l1, v111, v66, v139, l5)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L10
	} else {
		goto L44
	}
L44:
	;
	v143 = v140
	goto L26
}
func F__ZN14PolyLock_mutex6unlockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v3 = F___pthread_mutex_unlock(m, v2)
	mBase = m.M
	return
}
func F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v4 == int32(0) {
		v7 = int32(0)
		v10 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, v7, l1, int32(2), v7)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v10
			v15 = v10
			v16 = F__ZL14read_link_filePKc(m, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
				return v16
			}
		}
	} else {
		v15 = v4
		v16 = F__ZL14read_link_filePKc(m, v15)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v16
			return v16
		}
	}
}
func F__ZN14RemoteDatafile8shutdownEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v61 int32
	_ = v61
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v3 != int32(-1) {
		v6 = F__Z18os_file_close_funci(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			if v6 == int32(0) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8465871), int32(8705155), int32(156))
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(-1)
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v12 != 0 {
					if v12 == int32(0) {
					} else {
						v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v16 == int32(0) {
						} else {
							v20 = F_malloc_usable_size(m, v12)
							mBase = m.M
							v23 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v20))
						}
					}
					F_dlfree(m, v12)
					mBase = m.M
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
				} else {
				}
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				if v27 == int32(0) {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v31 == int32(0) {
					} else {
						v35 = F_malloc_usable_size(m, v27)
						mBase = m.M
						v38 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v35))
					}
				}
				F_dlfree(m, v27)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
				if v42 != 0 {
					if v42 == int32(0) {
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v46 == int32(0) {
						} else {
							v50 = F_malloc_usable_size(m, v42)
							mBase = m.M
							v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
						}
					}
					F_dlfree(m, v42)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = int32(0)
				} else {
				}
				return
			}
		}
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v12 != 0 {
			if v12 == int32(0) {
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v16 == int32(0) {
				} else {
					v20 = F_malloc_usable_size(m, v12)
					mBase = m.M
					v23 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v20))
				}
			}
			F_dlfree(m, v12)
			mBase = m.M
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
		} else {
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		if v27 == int32(0) {
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v31 == int32(0) {
			} else {
				v35 = F_malloc_usable_size(m, v27)
				mBase = m.M
				v38 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v35))
			}
		}
		F_dlfree(m, v27)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
		if v42 != 0 {
			if v42 == int32(0) {
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v46 == int32(0) {
				} else {
					v50 = F_malloc_usable_size(m, v42)
					mBase = m.M
					v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
				}
			}
			F_dlfree(m, v42)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = int32(0)
		} else {
		}
		return
	}
}
func F__ZN14RemoteDatafileD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16858684)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858692, 0, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16858644)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858652, 0, 4)))
		m.T0[v21].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	}
}
func F__ZN14UndorecApplierD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v31 int32
	_ = v31
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v10 = v7
	goto L4
L2:
	;
	goto L3
L3:
	;
	F__ZN5mtr_tD2Ev(m, l0+int32(32))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L10
	} else {
		goto L13
	}
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
	goto L6
L5:
	;
	goto L3
L6:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v6, v10)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v14 != 0 {
		v10 = v14
		goto L4
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	goto L5
L13:
	;
	return
}
func F__ZN15Cached_item_int13cmp_read_onlyEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v28 int64
	_ = v28
	var v33 int32
	_ = v33
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int64)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = int32(1)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
		if v16 == v13 {
			return int32(0) - (v15^int32(1))&int32(255)
		} else {
			if v15&int32(1) != 0 {
				v33 = v13
			} else {
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				v33 = base.B2i32(v9 < v28) - base.B2i32(v28 < v9)
			}
			return v33
		}
	}
}
func F__ZN15Opt_hints_table21append_hint_argumentsEP3THD14opt_hints_enumP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v6 = l2 - int32(16)
	if base.Ui32(v6) <= base.Ui32(int32(4)) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6<<(uint(int32(4))%32))), 92, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		m.T0[v14].(func(*base.Module, int32, int32, int32))(m, v12, l1, l3)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v54 int64
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int64
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v176, v176__h uint64
	_, _ = v176, v176__h
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	v15 = m.G0
	if base.Ui32(int32(2)) <= base.Ui32(l3-int32(71)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	if int32(1)<<(uint(l3)%32)&int32(209) != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v29 = int32(1)
	goto L4
L4:
	;
	if v29 == int32(0) {
		goto L1
	} else {
		goto L8
	}
L5:
	;
	v27 = base.B2i32(base.Ui32(l3) <= base.Ui32(int32(7)))
	goto L7
L6:
	;
	v27 = int32(0)
	goto L7
L7:
	;
	v29 = v27
	goto L4
L8:
	;
	if l2 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 17029944, 0, 8)))
	v46 = l2
	goto L12
L10:
	;
	goto L11
L11:
	;
	if l3 != int32(31) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 224, 4)))
	if v52 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(int64(32))%64))), base.I32_wrap_i64(v54), base.I32_wrap_i64(int64(base.Ui64(v54)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v68 != 0 {
		v46 = v68
		goto L12
	} else {
		goto L20
	}
L17:
	;
	return
L18:
	;
	if v63 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	goto L13
L21:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10348, 4)))
	if v123 != 0 {
		goto L1
	} else {
		goto L28
	}
L22:
	;
	v89 = l4
	goto L23
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	if v100 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L24:
	;
	goto L1
L25:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 24, 4)))
	v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v100)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	if v105 == int32(0) {
		v89 = v99
		goto L23
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4)))
	if v125 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4))) = v126 + int32(1)
	return
L30:
	;
	goto L31
L31:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2224, 4)))
	v132 = F__Znwm(m, int32(40))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = int32(18521900)
	v136, v136__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v132, int32(8), v136, v136__h)
	v139 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 24, 2))) = uint16(v139)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v124
	goto L33
L33:
	;
	v145 = F__Znwm(m, int32(136))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 104, 4))) = int32(18521900)
	v168 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v168
	v170 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 6, 1))) = uint8(v170)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 2))) = uint16(v170)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v168
	v176, v176__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v145, int32(108), v176, v176__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 124, 2))) = uint16(v168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 132, 4))) = v168
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 36, 4))) = v168
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 32, 1))) = uint8(v168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 28, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 92, 4))) = v145 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 100, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 32, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 128, 4))) = v130
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 28, 4)))
	v199 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v196+int32(4), l5, l6, l7)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L17
	} else {
		goto L42
	}
L35:
	;
	v147 = int32(m.ExcTag)
	v148 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN6StringD2Ev(m, v132+int32(4))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L17
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	if v132 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	{
		m.ExcTag = uint32(v147)
		m.ExcVals[0] = uint64(v148)
		m.ExcPending = 1
	}
	goto L17
L39:
	;
	F_dlfree(m, v132)
	mBase = m.M
	goto L38
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v156 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v160 = F_malloc_usable_size(m, v132)
	mBase = m.M
	v163 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v160))
	goto L39
L42:
	;
	v201 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v201)
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1872, 1))))
	if v203&v201 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v282 = int32(0)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 28, 4)))
	if v284 == v282 {
		v289 = v282
		goto L65
	} else {
		goto L66
	}
L44:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10348, 4)))
	if v208 != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v209 == int32(0) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 36, 4)))
	if v212 != 0 {
		goto L43
	} else {
		goto L47
	}
L47:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4))) = l1 + int32(5440)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 16, 4)))
	if v218 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v221 = v219
	goto L50
L49:
	;
	v221 = int32(0)
	goto L50
L50:
	;
	if l2 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4))) = v213
	goto L43
L52:
	;
	if l2 == v221 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v227 = l2
	goto L54
L54:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 180, 4)))
	if v239 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L51
L56:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	if v249 == int32(0) {
		goto L51
	} else {
		goto L63
	}
L57:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 244, 4)))
	if v240 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 64, 4)))
	if v243 != 0 {
		goto L56
	} else {
		goto L61
	}
L60:
	;
	goto L59
L61:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 504, 1))))
	if v244&int32(1) != 0 {
		goto L56
	} else {
		goto L62
	}
L62:
	;
	v247 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 32, 1))) = uint8(v247)
	goto L51
L63:
	;
	if v249 != v221 {
		v227 = v249
		goto L54
	} else {
		goto L64
	}
L64:
	;
	goto L55
L65:
	;
	F__ZN11Json_writer12start_objectEv(m, v289)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L17
	} else {
		goto L68
	}
L66:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 36, 4)))
	if v287 != 0 {
		v289 = v282
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 28, 4)))
	v289 = v288
	goto L65
L68:
	;
	v293 = F__ZN11Json_writer10add_memberEPKc(m, v289, int32(8469046))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L17
	} else {
		goto L69
	}
L69:
	;
	F__ZN11Json_writer11start_arrayEv(m, v293)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L17
	} else {
		goto L70
	}
L70:
	;
	goto L1
}
func F__ZN15PolyLock_rwlock6rdlockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = F___pthread_rwlock_tryrdlock(m, v2)
	mBase = m.M
	if v5 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	goto L1
L3:
	;
	v10 = int32(-100)
	goto L4
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	if v12 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v25 = F___pthread_rwlock_tryrdlock(m, v2)
	mBase = m.M
	if v25 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	if v15 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v16 = base.AtomicFence(m)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	if v17 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v21 = base.AtomicFence(m)
	v23 = v10 + int32(2)
	if v23 != 0 {
		v10 = v23
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v32 = int32(2147483647)
	if v31&v32 != v32 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v67 = F___pthread_rwlock_tryrdlock(m, v2)
	mBase = m.M
	if v67 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	v43 = base.AtomicRmwCmpxchg32(m, v2, int32(4), v39, v39+int32(1))
	if v39 != v43 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v45 = int32(-1)
	v47 = base.AtomicRmwCmpxchg32(m, v2, int32(0), v31, v45)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 8, 4)))
	v50 = F___timedwait(m, v2, v45)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	v58 = base.AtomicRmwCmpxchg32(m, v2, int32(4), v54, v54-int32(1))
	if v54 != v58 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v50 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v50 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
}
func F__ZN15PolyLock_rwlock6unlockEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	for {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
		v14 = int32(1)
		v18 = v13 & int32(2147483647)
		if v18 != v14 {
			v21 = v13 - v14
		} else {
			v21 = int32(0)
		}
		if v18 != int32(2147483647) {
			v25 = v21
		} else {
			v25 = int32(0)
		}
		v27 = base.AtomicRmwCmpxchg32(m, v2, int32(0), v13, v25)
		if v27 != v13 {
			continue
		} else {
			break
		}
		break
	}
	if v25 != 0 {
	} else {
		v29 = int32(0)
		if base.B2i32(v12 == v29)&base.B2i32(v29 <= v13) != 0 {
		} else {
			F___wasilibc_futex_wake_wasix(m, v2, v18)
			mBase = m.M
		}
	}
	return
}
func F__ZN15Query_log_event11is_rollbackEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8764552, 0, 1))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 1))))
	if v7 == int32(0) {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return base.B2i32(v31-v30 == int32(0))
L2:
	;
	goto L1
L3:
	;
	if v6 != v7 {
		v30 = v6
		v31 = v7
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v15 = v2 + int32(1)
	v16 = int32(8764553)
	goto L5
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v20 == int32(0) {
		v30 = v19
		v31 = v20
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v30 = v19
	v31 = v20
	goto L2
L7:
	;
	v23 = int32(1)
	if v19 == v20 {
		v15 = v15 + v23
		v16 = v16 + v23
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
}
func F__ZN15page_hash_latch15write_lock_waitEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	v9 = base.AtomicRmwOr32(m, l0, int32(0), int32(1073741824))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v14 = v11
	goto L5
L3:
	;
	goto L4
L4:
	;
	goto L15
L5:
	;
	v17 = int32(1073741824)
	v20 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v17, int32(-2147483648))
	v22 = base.B2i32(v20 == v17)
	if v20 == v17 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	if v20 == v17 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	if v20&int32(1073741824) != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v27 = base.AtomicRmwOr32(m, l0, int32(0), int32(1073741824))
	goto L7
L10:
	;
	v29 = v14 - int32(1)
	v32 = int32(-200)
	goto L11
L11:
	;
	v37 = v32 + int32(10)
	if v37 != 0 {
		v32 = v37
		goto L11
	} else {
		goto L13
	}
L12:
	;
	if v29 != 0 {
		v14 = v29
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	goto L6
L15:
	;
	goto L17
L16:
	;
	goto L1
L17:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L18
L18:
	;
	v52 = int32(1073741824)
	v55 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v52, int32(-2147483648))
	v57 = base.B2i32(v55 == v52)
	if v55 == v52 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if v57 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L21:
	;
	if v55&int32(1073741824) != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v62 = base.AtomicRmwOr32(m, l0, int32(0), int32(1073741824))
	goto L20
L23:
	;
	goto L16
}
func F__ZN15start_new_transD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	if v4 != 0 {
		F__ZN15start_new_trans23restore_old_transactionEv(m, l0)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F_free_root(m, l0+int32(2324), int32(0))
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		}
	} else {
		F_free_root(m, l0+int32(2324), int32(0))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 4)))
	if v12 == v3 {
		v29 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v32 = l0 + int32(28)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	m.T0[v40].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, v32, l0, int32(18550216), v10+int32(4), int32(8800898), int32(8702806), int32(8686))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L6
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if v15 == int32(0) {
		v29 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l1+int32(296), v15)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = int32(0)
	v29 = int32(1)
	goto L1
L6:
	;
	v44 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4)))))
	if v44 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	m.G0 = v10 + int32(16)
	return v249
L8:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 20, 4)))
	m.T0[v230].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, v10+int32(4), int32(8800898), int32(8702806), int32(8740))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L4
	} else {
		goto L60
	}
L9:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 80, 4)))
	if v116 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L10:
	;
	v112 = int32(0)
	F_my_error(m, int32(1964), v112, v112)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L31
	}
L11:
	;
	v85 = F___pthread_mutex_lock(m, v81)
	mBase = m.M
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 100, 1))))
	if v86 != int32(1) {
		goto L9
	} else {
		goto L25
	}
L12:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v77 != 0 {
		goto L10
	} else {
		goto L24
	}
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v47 != 0 {
		v81 = v44
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L15
L15:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10632, 4)))
	if v57 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v81 = v64
	goto L11
L17:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, l1+int32(10624), int32(0))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v62 = F___pthread_cond_timedwait(m, v32, l0, int32(0))
	mBase = m.M
	goto L21
L20:
	;
	goto L19
L21:
	;
	v64 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4)))))
	if v64 == int32(0) {
		goto L12
	} else {
		goto L22
	}
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v67 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	goto L16
L24:
	;
	goto L8
L25:
	;
	v89 = F___pthread_mutex_unlock(m, v81)
	mBase = m.M
	goto L26
L26:
	;
	v98 = F___pthread_cond_timedwait(m, v32, l0, int32(0))
	mBase = m.M
	goto L28
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v101 == int32(0) {
		goto L8
	} else {
		goto L30
	}
L28:
	;
	v100 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4)))))
	if v100 != 0 {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	goto L10
L31:
	;
	goto L8
L32:
	;
	v152 = int32(0)
	v153 = int32(88)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4))), uint32(v152))
	v155 = F___pthread_mutex_unlock(m, v81)
	mBase = m.M
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4))), uint32(v152))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10408, 4)))
	if v159 == v152 {
		goto L42
	} else {
		goto L43
	}
L33:
	;
	if l0 == v116 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v142 = v81 + int32(80)
	goto L36
L35:
	;
	v124 = v116
	goto L37
L36:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v143
	goto L32
L37:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 84, 4)))
	if v129 == int32(0) {
		goto L32
	} else {
		goto L39
	}
L38:
	;
	v142 = v124 + int32(84)
	goto L36
L39:
	;
	if l0 != v129 {
		v124 = v129
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v180 = int32(1000)
	v183 = base.I32_div_s(v177-v180, v180)
	v184 = int32(2)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v183<<(uint(v184)%32))), 0, 4)))
	v189 = base.I32_rem_s(v177, v180)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v189<<(uint(v184)%32))), 0, 4)))
	F_my_message(m, v177, v193, int32(0))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L4
	} else {
		goto L56
	}
L42:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	switch v163 - int32(8) {
	case 0, 1:
		goto L49
	case 2:
		goto L47
	default:
		v177 = int32(1317)
		goto L41
	case 4, 5, 6, 7:
		goto L45
	case 8, 9:
		goto L48
	case 10, 11:
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v174 != 0 {
		goto L53
	} else {
		goto L54
	}
L45:
	;
	v177 = int32(1927)
	goto L41
L46:
	;
	v177 = int32(1159)
	goto L41
L47:
	;
	v177 = int32(4052)
	goto L41
L48:
	;
	v177 = int32(1053)
	goto L41
L49:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v168 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v169 = int32(4192)
	goto L52
L51:
	;
	v169 = int32(1969)
	goto L52
L52:
	;
	v177 = v169
	goto L41
L53:
	;
	v176 = v174
	goto L55
L54:
	;
	v176 = int32(1317)
	goto L55
L55:
	;
	v177 = v176
	goto L41
L56:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 20, 4)))
	m.T0[v203].(func(*base.Module, int32, int32, int32, int32, int32))(m, l1, v10+int32(4), int32(8800898), int32(8702806), int32(8724))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	v207 = l0 + int32(96)
	if v29 == int32(0) {
		v242 = v207
		goto L7
	} else {
		goto L58
	}
L58:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
	v215 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l1+int32(296), v212, base.F64_convert_i32_u(v213))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L4
	} else {
		goto L59
	}
L59:
	;
	v242 = v207
	goto L7
L60:
	;
	if v29 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2128, 4)))
	v238 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l1+int32(296), v235, base.F64_convert_i32_u(v236))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L4
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v242 = l0 + int32(96)
	goto L7
L64:
	;
	goto L63
}
func F__ZN16Assoc_array_dataD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v3 = m.G0
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v4 == int32(1) {
		v7 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v7)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
			if v18 == int32(1) {
				v21 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v21)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				F_my_free(m, v23)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
		if v18 == int32(1) {
			v21 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v21)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			F_my_free(m, v23)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Diagnostics_area22reset_diagnostics_areaEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	v2 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 8))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v2
	v6 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 2))) = uint16(v6)
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
	if v8 == v6 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 536, 8))) = int64(0)
	} else {
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	v16 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v16
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v16)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 1))))
	if v22 != 0 {
		v23 = v20
	} else {
		v23 = v16
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4))) = v23
	return
}
func F__ZN16Json_schema_enumD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16747884)
	F_my_hash_free(m, l0+int32(32))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F__ZN16cmp_item_decimal12cmp_not_nullEPK5Value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = l0 + int32(12)
	v6 = l1 + int32(72)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 1))))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))))
	if v9 == v10 {
		v13 = F_do_sub(m, v4, v6, int32(0))
		mBase = m.M
		v20 = v13
	} else {
		if base.I32_extend8_s(v10) < base.I32_extend8_s(v9) {
			v19 = int32(-1)
		} else {
			v19 = int32(1)
		}
		v20 = v19
	}
	return v20
}
func F__ZN16cmp_item_decimal9make_sameEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(68))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(24), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(8), v3, v3__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 8))) = int64(0)
			base.Simd_p_v128_store(m, v7, int32(40), v3, v3__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16255684)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v7 + int32(32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(9)
		} else {
		}
		return v7
	}
}
func F__ZN16row_merge_bulk_t17write_to_tmp_fileEm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v109 int64
	_ = v109
	var v111 int64
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	var v193 int64
	_ = v193
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v306 int64
	_ = v306
	var v308 int64
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - int32(672)
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v22 = v19 + l1<<(uint(int32(4))%32)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v23 != int32(-1) {
		v223 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(672)
	if v223 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+l1*int32(28))), 12, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = int64(0)
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v33
	v37 = int32(27405984)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v41 == v33 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	F__ZN2ib5errorD2Ev(m, v81)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L11
	} else {
		goto L50
	}
L4:
	;
	v68 = F_create_temp_file(m, v16+int32(144), v66, int32(8707858))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v66 = v45
	goto L4
L6:
	;
	goto L7
L7:
	;
	v47 = int32(27406024)
	v48 = F___pthread_mutex_lock(m, v47)
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v50<<(uint(int32(2))%32))), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v50 != v58 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v60 = v50 + int32(1)
	goto L10
L9:
	;
	v60 = int32(0)
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v60
	v62 = F___pthread_mutex_unlock(m, v47)
	mBase = m.M
	v66 = v54
	goto L4
L11:
	;
	return int32(0)
L12:
	;
	if v68 == int32(-1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v75 = v16 + int32(4)
	base.MemoryFill(m, v75, int32(0), int32(140))
	v81 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v75)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v68
	v98 = int32(0)
	v99 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v99&int32(268435456) == v98 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 668, 4))) = int32(8640459)
	goto L17
L17:
	;
	v87 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v81, v16+int32(668))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v89 = int32(m.ExcTag)
	v90 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib5errorD2Ev(m, v81)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L11
	} else {
		goto L21
	}
L20:
	;
	goto L3
L21:
	;
	{
		m.ExcTag = uint32(v89)
		m.ExcVals[0] = uint64(v90)
		m.ExcPending = 1
	}
	goto L11
L22:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v116 != int32(-1) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v105 = int64(1)
	v107 = base.AtomicRmwAdd64(m, int32(18072), int32(27550640), v105)
	v109 = v107 + v105
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568720, 0, 8)))
	if base.Ui64(v109) <= base.Ui64(v111) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568720, 0, 8))) = v109
	goto L22
L25:
	;
	F__ZN2ib5errorD2Ev(m, v163)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L11
	} else {
		goto L49
	}
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 8))) = v30
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v223 = base.B2i32(v205 != int32(-1))
	goto L1
L27:
	;
	v121 = int32(27405984)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v125 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v152 = F_create_temp_file(m, v16+int32(144), v150, int32(8707858))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L11
	} else {
		goto L35
	}
L29:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v150 = v129
	goto L28
L30:
	;
	goto L31
L31:
	;
	v131 = int32(27406024)
	v132 = F___pthread_mutex_lock(m, v131)
	mBase = m.M
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v134<<(uint(int32(2))%32))), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v134 != v142 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v144 = v134 + int32(1)
	goto L34
L33:
	;
	v144 = int32(0)
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v144
	v146 = F___pthread_mutex_unlock(m, v131)
	mBase = m.M
	v150 = v138
	goto L28
L35:
	;
	if v152 == int32(-1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v157 = v16 + int32(4)
	base.MemoryFill(m, v157, int32(0), int32(140))
	v163 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v157)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L11
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v152
	v180 = int32(0)
	v181 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v181&int32(268435456) == v180 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 668, 4))) = int32(8640459)
	goto L40
L40:
	;
	v169 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v163, v16+int32(668))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v171 = int32(m.ExcTag)
	v172 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN2ib5errorD2Ev(m, v163)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L11
	} else {
		goto L44
	}
L43:
	;
	goto L25
L44:
	;
	{
		m.ExcTag = uint32(v171)
		m.ExcVals[0] = uint64(v172)
		m.ExcPending = 1
	}
	goto L11
L45:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v198 != int32(-1) {
		goto L26
	} else {
		goto L48
	}
L46:
	;
	v187 = int64(1)
	v189 = base.AtomicRmwAdd64(m, int32(18072), int32(27550640), v187)
	v191 = v189 + v187
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568720, 0, 8)))
	if base.Ui64(v191) <= base.Ui64(v193) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568720, 0, 8))) = v191
	goto L45
L48:
	;
	v223 = int32(0)
	goto L1
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(-1)
	v223 = int32(0)
	goto L1
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(-1)
	v223 = int32(0)
	goto L1
L51:
	;
	m.G0 = v12 + int32(16)
	return v342
L52:
	;
	v342 = int32(13)
	goto L51
L53:
	;
	goto L54
L54:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v235 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l1 != 0 {
		goto L70
	} else {
		goto L71
	}
L56:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	if v237 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v237 * int32(3)
	v246 = F_my_large_malloc(m, v12+int32(8), int32(0))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L11
	} else {
		goto L58
	}
L58:
	;
	if v246 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L55
L60:
	;
	goto L61
L61:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v252
	v254 = int32(0)
	v256 = base.AtomicRmwAdd32(m, v254, int32(27549892), v252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v246
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v261 == v254 {
		goto L55
	} else {
		goto L62
	}
L62:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	if v265 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	goto L55
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v265 * int32(3)
	v276 = F_my_large_malloc(m, v12+int32(12), int32(0))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L11
	} else {
		goto L66
	}
L66:
	;
	if v276 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	goto L55
L68:
	;
	goto L69
L69:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v282
	v286 = base.AtomicRmwAdd32(m, int32(0), int32(27549892), v282)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v276
	goto L55
L70:
	;
	v294 = int32(0)
	goto L72
L71:
	;
	v294 = l0 + int32(32)
	goto L72
L72:
	;
	v295 = F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m, v230+l1*int32(28), v290, v294)
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L11
	} else {
		goto L73
	}
L73:
	;
	if v295 != 0 {
		v342 = v295
		goto L51
	} else {
		goto L74
	}
L74:
	;
	v299 = v234 + l1<<(uint(int32(4))%32)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4, 4))) = v300 + int32(1)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621236, 0, 4)))
	v306 = base.I64_extend_i32_u(v305)
	v308 = v306 * base.I64_extend_i32_u(v300)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746560, 0, 1))))
	if v311 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v329 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16859824), int32(8880238), v328, v325, v308, v305)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L11
	} else {
		goto L83
	}
L76:
	;
	v325 = v309
	goto L75
L77:
	;
	goto L78
L78:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v316 = F__Z21log_tmp_block_encryptPKhmPhyb(m, v309, v305, v314, v308, int32(1))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L11
	} else {
		goto L79
	}
L79:
	;
	if v316 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v342 = int32(59)
	goto L51
L81:
	;
	goto L82
L82:
	;
	v324 = base.AtomicRmwAdd32(m, int32(27678784), int32(0), int32(1))
	v325 = v314
	goto L75
L83:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	F_posix_fadvise(m, v331, v308, v306, int32(4))
	mBase = m.M
	if v329 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v336 = int32(59)
	goto L86
L85:
	;
	v336 = int32(0)
	goto L86
L86:
	;
	v342 = v336
	goto L51
}
func F__ZN17TRP_GROUP_MIN_MAX10make_quickEP5PARAMbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 float64
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int64
	_ = v115
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int64
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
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
	var v187 int32
	_ = v187
	var v207 int32
	_ = v207
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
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
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int64
	_ = v403
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int64
	_ = v420
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v26 = F__Znwm(m, int32(208))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v32 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2320, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 144, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3220, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3236, 2))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3238, 1))))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3224, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3239, 1))))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 1))) = uint8(v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16757816)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 1))) = uint8(v45)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 152, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 4))) = l0 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = v43
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 87, 1))) = uint8(v47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 86, 1))) = uint8(v42)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 2))) = uint16(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = v46
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = v73
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 140, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4))) = v39 + v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v47
	if v43 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v87 = v85
	goto L5
L4:
	;
	v87 = int32(0)
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v87
	if l3 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	m.G0 = v23 + int32(16)
	return v688
L7:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 4, 4)))
	m.T0[v680].(func(*base.Module, int32))(m, v26)
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L1
	} else {
		goto L146
	}
L8:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	v133 = m.T0[v132].(func(*base.Module, int32) int32)(m, v26)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L1
	} else {
		goto L21
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 20, 4))) = v94
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v131 = v128
	goto L8
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 196, 4))) = int32(0)
	v120, v120__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(180), v120, v120__h)
	base.Simd_p_v128_store(m, v26, int32(164), v120, v120__h)
	v131 = int32(16757816)
	goto L8
L13:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414860, 0, 4)))
	v94 = v26 + int32(164)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 368, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 2284, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v92, v94, v96, int32(0), int32(65536))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v101 = int32(m.ExcTag)
	v102 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	if v26 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L9
L17:
	;
	{
		m.ExcTag = uint32(v101)
		m.ExcVals[0] = uint64(v102)
		m.ExcPending = 1
	}
	goto L1
L18:
	;
	F_dlfree(m, v26)
	mBase = m.M
	goto L17
L19:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v108 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v112 = F_malloc_usable_size(m, v26)
	mBase = m.M
	v115 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v112))
	goto L18
L21:
	;
	if v133 != 0 {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3228, 4)))
	if v135 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v497 = m.G0
	v499 = v497 - int32(16)
	m.G0 = v499
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v501
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 112, 4)))
	if v503 != 0 {
		goto L106
	} else {
		goto L107
	}
L24:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3240, 8)))
	if v136 == int64(-1) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4))) = int32(0)
	goto L23
L27:
	;
	v148 = int32(0)
	goto L29
L28:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3232, 4)))
	v146 = F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m, l1, v140, v141, int32(64), int32(0), v26+int32(164))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L1
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4))) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3224, 4)))
	if v150 == int32(0) {
		goto L23
	} else {
		goto L31
	}
L30:
	;
	v148 = v146
	goto L29
L31:
	;
	v153 = int32(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3232, 4)))
	if v154 == v153 {
		v187 = v153
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v207 = v187
	goto L41
L33:
	;
	v162 = v154
	goto L34
L34:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3224, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 144, 4)))
	v182 = m.T0[v181].(func(*base.Module, int32, int32) int32)(m, v177, v179)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L36
	}
L35:
	;
	v187 = v153
	goto L32
L36:
	;
	if v182 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v187 = v162
	goto L32
L38:
	;
	goto L39
L39:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 48, 4)))
	if v184 != 0 {
		v162 = v184
		goto L34
	} else {
		goto L40
	}
L40:
	;
	goto L35
L41:
	;
	if v207 == int32(0) {
		goto L23
	} else {
		goto L43
	}
L42:
	;
	v228 = v207
	goto L45
L43:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 40, 4)))
	if v227 != 0 {
		v207 = v227
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v248 = int32(0)
	v249 = m.G0
	v251 = v249 - int32(6368)
	m.G0 = v251
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 1, 1))))
	v255 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	v256 = v254 | v255
	v257 = int32(3)
	if v256&v257 == v257 {
		v470 = v248
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L23
L47:
	;
	m.G0 = v251 + int32(6368)
	if v470 != 0 {
		goto L7
	} else {
		goto L103
	}
L48:
	;
	v262 = v256 & int32(255)
	v263 = int32(1)
	if v255&v263 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v358 = v254 & int32(2)
	if v358 != 0 {
		goto L80
	} else {
		goto L81
	}
L50:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 20, 4)))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 1))))
	if v329 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L51:
	;
	if v254&int32(2) != 0 {
		v316 = v262
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v321 = v26 + int32(96)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	if int32(0) <= v255 {
		v352 = v322
		v354 = v262
		v355 = v263
		v356 = v321
		goto L49
	} else {
		goto L72
	}
L54:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v325 = v319
	v326 = v316
	v327 = v26 + int32(96)
	goto L50
L55:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 20, 4)))
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 1))))
	if v271 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 24, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	v287 = int32(0)
	if v286 == v287 {
		v311 = v287
		goto L61
	} else {
		goto L62
	}
L57:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	if v274 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 24, 4)))
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	if v278 == int32(0) {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v316 = v262 | int32(64)
	goto L54
L60:
	;
	if v311 != 0 {
		goto L69
	} else {
		goto L70
	}
L61:
	;
	goto L60
L62:
	;
	v292 = v270
	v293 = v285
	v294 = v286
	goto L63
L63:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))))
	if v298 == v299 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v311 = v298 - v299
	goto L61
L65:
	;
	v301 = int32(1)
	v306 = v294 - v301
	if v306 != 0 {
		v292 = v292 + v301
		v293 = v293 + v301
		v294 = v306
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	v311 = v287
	goto L61
L69:
	;
	v314 = v262
	goto L71
L70:
	;
	v314 = v262 | int32(32)
	goto L71
L71:
	;
	v316 = v314
	goto L54
L72:
	;
	v325 = v322
	v326 = v262
	v327 = v321
	goto L50
L73:
	;
	if v325 != 0 {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	if v332 == int32(0) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v335 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 3184, 1))) = uint8(v335)
	v337 = int32(0)
	v339 = v325 - v335
	if v339 == v337 {
		v352 = v325
		v354 = v326
		v355 = v337
		v356 = v327
		goto L49
	} else {
		goto L76
	}
L76:
	;
	base.MemoryFill(m, v251+int32(3184)|int32(1), int32(0), v339)
	v352 = v325
	v354 = v326
	v355 = v337
	v356 = v327
	goto L49
L77:
	;
	base.MemoryCopy(m, v251+int32(3184), v328, v325)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v352 = v325
	v354 = v326
	v355 = int32(0)
	v356 = v327
	goto L49
L80:
	;
	goto L87
L81:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 24, 4)))
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 1))))
	if v360 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	if v352 == int32(0) {
		goto L80
	} else {
		goto L86
	}
L83:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))))
	if v363 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v366 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))) = uint8(v366)
	v369 = v352 - v366
	if v369 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	base.MemoryFill(m, v251|int32(1), int32(0), v369)
	goto L80
L86:
	;
	base.MemoryCopy(m, v251, v359, v352)
	goto L80
L87:
	;
	v381 = m.G1
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(372))), 0, 4)))
	goto L90
L88:
	;
	if v386 == int32(0) {
		v470 = int32(1)
		goto L47
	} else {
		goto L93
	}
L89:
	;
	m.ExcPending = 0
	m.G0 = v251
	F__ZSt9terminatev(m)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L1
	} else {
		goto L92
	}
L90:
	;
	v386 = F_thd_alloc(m, v384, int32(24))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	goto L88
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4)))
	v398 = int32(0)
	if v355 == v398 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v403 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 3, 1))))
	v408 = int32(1)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v413 = v412
	v414 = (base.I32_wrap_i64(int64(-1)<<(uint(v403)%64))^int32(-1))<<(uint(v408)%32) | v408
	goto L96
L95:
	;
	v413 = v398
	v414 = v248
	goto L96
L96:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 368, 4)))
	v416 = int32(0)
	if v358 == v416 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v420 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 3, 1))))
	v425 = int32(1)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v430 = v429
	v431 = (base.I32_wrap_i64(int64(-1)<<(uint(v420)%64))^int32(-1))<<(uint(v425)%32) | v425
	goto L99
L98:
	;
	v430 = v398
	v431 = v416
	goto L99
L99:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 20, 4)))
	v437 = F_memdup_root(m, v432, v251+int32(3184), v413+int32(1))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L1
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v437
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 20, 4)))
	v443 = F_memdup_root(m, v440, v251, v430+int32(1))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 20, 4))) = v431
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 4))) = v414
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 12, 2))) = uint16(v354)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 10, 2))) = uint16(v430)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 2))) = uint16(v413)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 4, 4))) = v443
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 6364, 4))) = v386
	v456 = F_insert_dynamic(m, v26+int32(108), v251+int32(6364))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L1
	} else {
		goto L102
	}
L102:
	;
	v470 = base.B2i32(v456 != int32(0))
	goto L47
L103:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 36, 4)))
	if v474 != 0 {
		v228 = v474
		goto L45
	} else {
		goto L104
	}
L104:
	;
	goto L46
L105:
	;
	m.G0 = v499 + int32(16)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 200, 4)))
	if v597 == int32(0) {
		v688 = v26
		goto L6
	} else {
		goto L133
	}
L106:
	;
	v505 = v26 + int32(108)
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 1))))
	if v506 == int32(1) {
		goto L110
	} else {
		goto L111
	}
L107:
	;
	goto L108
L108:
	;
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 1))))
	if v575 != int32(1) {
		goto L105
	} else {
		goto L130
	}
L109:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v567 + v568
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v571 + int32(1)
	goto L105
L110:
	;
	v510 = v499 + int32(12)
	v512 = v503 - int32(1)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	if base.Ui32(v514) <= base.Ui32(v512) {
		goto L115
	} else {
		goto L116
	}
L111:
	;
	goto L112
L112:
	;
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 85, 1))))
	if v538 != int32(1) {
		goto L105
	} else {
		goto L121
	}
L113:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 12, 4)))
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 12, 1))))
	if v533&int32(1) == int32(0) {
		goto L109
	} else {
		goto L120
	}
L114:
	;
	goto L113
L115:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 16, 4)))
	if v516 == int32(0) {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 16, 4)))
	if v521 == int32(0) {
		goto L114
	} else {
		goto L119
	}
L118:
	;
	base.MemoryFill(m, v510, int32(0), v516)
	goto L113
L119:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	base.MemoryCopy(m, v510, v524+v512*v521, v521)
	goto L114
L120:
	;
	goto L112
L121:
	;
	v542 = v499 + int32(12)
	v543 = int32(0)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4, 4)))
	if base.Ui32(v545) <= base.Ui32(v543) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 12, 4)))
	v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 12, 1))))
	if v564&int32(2) != 0 {
		goto L105
	} else {
		goto L129
	}
L123:
	;
	goto L122
L124:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 16, 4)))
	if v547 == int32(0) {
		goto L123
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 16, 4)))
	if v552 == int32(0) {
		goto L123
	} else {
		goto L128
	}
L127:
	;
	base.MemoryFill(m, v542, int32(0), v547)
	goto L122
L128:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4)))
	base.MemoryCopy(m, v542, v555+v543*v552, v552)
	goto L123
L129:
	;
	goto L109
L130:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	if v578 == int32(0) {
		goto L105
	} else {
		goto L131
	}
L131:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 8, 4)))
	if v582 == int32(0) {
		goto L105
	} else {
		goto L132
	}
L132:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 4))) = v585 + v501
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 36, 4))) = v588 + int32(1)
	goto L105
L133:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 32, 4)))
	if base.Ui32(v601) <= base.Ui32(v600) {
		v688 = v26
		goto L6
	} else {
		goto L134
	}
L134:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 128, 4)))
	if v603 == int32(0) {
		v688 = v26
		goto L6
	} else {
		goto L135
	}
L135:
	;
	v607 = v597 + int32(124)
	v609 = int32(0)
	goto L136
L136:
	;
	v630 = v23 + int32(12)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 4)))
	if base.Ui32(v632) <= base.Ui32(v609) {
		goto L140
	} else {
		goto L141
	}
L137:
	;
	v688 = v26
	goto L6
L138:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v651 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 12, 2))))
	v653 = v651 & int32(65523)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 12, 2))) = uint16(v653)
	v656 = v609 + int32(1)
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 128, 4)))
	if base.Ui32(v656) < base.Ui32(v657) {
		v609 = v656
		goto L136
	} else {
		goto L145
	}
L139:
	;
	goto L138
L140:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 16, 4)))
	if v634 == int32(0) {
		goto L139
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 16, 4)))
	if v639 == int32(0) {
		goto L139
	} else {
		goto L144
	}
L143:
	;
	base.MemoryFill(m, v630, int32(0), v634)
	goto L138
L144:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4)))
	base.MemoryCopy(m, v630, v642+v609*v639, v639)
	goto L139
L145:
	;
	goto L137
L146:
	;
	v688 = int32(0)
	goto L6
}
func F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v13
	if v13 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v47
L2:
	;
	v47 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = int32(0)
	v23 = v12
	goto L5
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v20)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 576, 4)))
	v32 = m.T0[v31].(func(*base.Module, int32, int32, int32) int32)(m, v27, l1, v10+int32(12))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v47 = v32
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	if v32 != 0 {
		v47 = v32
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v37
	if v37 != 0 {
		v20 = v20 + int32(4)
		v23 = v36
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN17Virtual_tmp_table4initEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(32))), 0, 4))) = int32(0)
	v21 = l1<<(uint(int32(2))%32) + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(20))), 0, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(28))), 0, 4))) = int32(base.Ui32(l1+int32(63))>>(uint(int32(3))%32)) & int32(536870904) * int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4))) = v8 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 4))) = v8 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = l0 + int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(848)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
	v51 = F_multi_alloc_root(m, v11, v8)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		return int32(0)
	} else {
		if v51 != 0 {
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryFill(m, v55, int32(0), int32(848))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 268, 4))) = v60
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
			F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj(m, l0, v62, l1)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = l1
				m.G0 = v8 + int32(48)
				return base.B2i32(v51 == int32(0))
			}
		} else {
			m.G0 = v8 + int32(48)
			return base.B2i32(v51 == int32(0))
		}
	}
}
func F__ZN17binlog_cache_mngr17engine_cache_dataEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	v3 = int32(8)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1213, 1))))
	if v4 != int32(1) {
		v44 = v3
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 1))))
		if v7 != int32(1) {
			v44 = int32(272)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			if v10 == int32(0) {
				v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))))
				v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				if v13 == v14+base.I64_extend_i32_s(v15-v16) {
					v44 = int32(272)
				} else {
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))))
					if v21&int32(10) == int32(0) {
						v44 = int32(272)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
						if v26 == int32(0) {
							v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4))))
							v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8)))
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
							if v30 == v31+base.I64_extend_i32_s(v32-v33) {
								v44 = v3
							} else {
								v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 1))))
								if v38&int32(10) == int32(0) {
									v44 = v3
								} else {
									v44 = int32(272)
								}
							}
						} else {
							v44 = int32(272)
						}
					}
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
				if v29 != 0 {
					v44 = int32(272)
				} else {
					v30 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 528, 4))))
					v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
					if v30 == v31+base.I64_extend_i32_s(v32-v33) {
						v44 = v3
					} else {
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 1))))
						if v38&int32(10) == int32(0) {
							v44 = v3
						} else {
							v44 = int32(272)
						}
					}
				}
			}
		}
	}
	return l0 + v44
}
func F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v139 int64
	_ = v139
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v167 int32
	_ = v167
	var v172 int64
	_ = v172
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	v8 = base.AtomicLoad32_16u(m, l1, int32(178))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v21 = base.B2i32(base.Ui32(v11) < base.Ui32(int32(14)))
	if base.Ui32(v11) < base.Ui32(int32(14)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v11)%32))+int32(6))>>(uint(int32(3))%32)) + int32(24)
	goto L3
L2:
	;
	v22 = int32(40)
	goto L3
L3:
	;
	v24 = v8 & int32(7)
	if v24 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v27 = v24 + int32(9)
	goto L6
L5:
	;
	v27 = v11
	goto L6
L6:
	;
	if base.Ui32(v11) < base.Ui32(int32(14)) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v32 = int32(20) - v11
	goto L9
L8:
	;
	v32 = int32(6)
	goto L9
L9:
	;
	v33 = int32(base.Ui32(v22<<(uint(v27)%32)) >> (uint(v32) % 32))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v35 = v33 + v34
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l2, l1, v35+int32(188), int32(16875504), int32(6))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v45 = int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(195))), 0, 1))) = uint8(v45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(194))), 0, 1))) = uint8(v42)
	v52 = int32(0)
	base.Simd_p_fx676(m, l0, v35)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v62 = int32(-16711936)
	v64 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(212))), 0, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v45))&v62)>>(uint(v64)%32)) ^ base.I32_rotr(v58, v64)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(216))), 0, 4))) = int32(base.Ui32((v72^base.I32_rotr(v72, v45))&v62)>>(uint(v64)%32)) ^ base.I32_rotr(v72, v64)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(220))), 0, 1))) = uint8(v86)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v93) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v167&int32(1) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L13:
	;
	v96 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v96))
	goto L12
L14:
	;
	goto L15
L15:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v101 = v99 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v101)
	if v99&int32(3) == int32(1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	goto L12
L17:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v107 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v115 = v112
	v116 = v107 << (uint(int32(3)) % 32)
	goto L19
L19:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	if v119 != l1 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L16
L21:
	;
	v151 = int32(8)
	v154 = v116 - v151
	if v154 != 0 {
		v115 = v115 + v151
		v116 = v154
		goto L19
	} else {
		goto L29
	}
L22:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(4))), 0, 4)))
	if v123&int32(6) == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if v123&int32(16) != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+int32(4))), 0, 4))) = v123 | int32(16)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v135&int32(8) != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v139 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v139) < base.Ui64(int64(2)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v147 = int32(8)
	goto L28
L27:
	;
	v147 = int32(0)
	goto L28
L28:
	;
	v148 = v140&int32(247) | v147
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v148)
	goto L12
L29:
	;
	goto L20
L30:
	;
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v176 = v33 + int32(194)
	v179 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v172, l1, int32(27), int32(1), v176&int32(65535))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L10
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	return
L33:
	;
	v181 = v176 + v88
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 23, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 23, 4))) = v182
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16, 8))) = v184
	v186 = int32(0)
	base.Simd_p_fx0(m, v181, v179)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 516, 4))) = v179 - v190 + int32(19)
	v196 = v33 + int32(221)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v196)
	goto L32
}
func F__ZN17fsp_xdes_old_pageD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int64
	_ = v50
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 != v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v8
	v12 = v7
	v13 = v2
	v15 = v2
	goto L4
L2:
	;
	v33 = v8
	goto L3
L3:
	;
	if v33 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v13)), 0, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v33 = v22
	goto L3
L6:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v22 = v11
	v23 = v12
	goto L8
L8:
	;
	v27 = v15 + int32(1)
	if base.Ui32(v27) < base.Ui32((v23-v22)>>(uint(int32(2))%32)) {
		v11 = v22
		v12 = v23
		v13 = v13 + int32(4)
		v15 = v27
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = v21
	v23 = v20
	goto L8
L11:
	;
	goto L5
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v33
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v33 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	goto L14
L16:
	;
	F_dlfree(m, v33)
	mBase = m.M
	goto L15
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v43 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v47 = F_malloc_usable_size(m, v33)
	mBase = m.M
	v50 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v47))
	goto L16
}
func F__ZN18Range_rowid_filterD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17026888)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		m.T0[v7].(func(*base.Module, int32))(m, v5)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v14 != 0 {
				F__ZN10SQL_SELECTD2Ev(m, v14)
				mBase = m.M
				v16 = m.ExcPending
				if v16 != 0 {
					return int32(0)
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v14 != 0 {
			F__ZN10SQL_SELECTD2Ev(m, v14)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	v5 = int32(0)
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1392, 8)))
	if base.Ui64(l3) < base.Ui64(v6) {
		v46 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v46
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1428, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 10404, 4)))
	if v9 == int32(6) {
		v46 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9964, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 1))))
	if v20&int32(128) == int32(0) {
		v46 = v14
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v25 == int32(0) {
		v46 = v14
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v30 = v25
	goto L8
L8:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 1))))
	if v33&int32(4) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v46 = v14
	goto L1
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 180, 4)))
	m.T0[v38].(func(*base.Module, int32, int32, int32))(m, v30, v18, int32(1))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 4)))
	if v41 != 0 {
		v30 = v41
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	goto L9
}
func F__ZN19DTCollation_numeric9singletonEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	v3 = base.AtomicLoad32_8u(m, int32(27751404), int32(0))
	if v3&int32(1) != 0 {
		return int32(27751392)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(27751404))
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(27751392)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27751396, 0, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751392, 0, 4))) = int32(18522012)
				F___cxa_guard_release(m, int32(27751404))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					return int32(27751392)
				}
			}
		}
	}
}
func F__ZN19Natural_join_column5fieldEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		v6 = int32(0)
	} else {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
		v6 = v5
	}
	return v6
}
func F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
		m.T0[v4].(func(*base.Module, int32, int32))(m, l1, l0)
		mBase = m.M
		v6 = m.ExcPending
		if v6 != 0 {
			return
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			m.T0[v8].(func(*base.Module, int32))(m, l1)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F__ZN19Sql_condition_itemsD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	v3 = m.G0
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))))
	if v4 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v7)
	goto L4
L2:
	;
	goto L3
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	if v18 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	F_my_free(m, v9)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v21)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))))
	if v32 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	F_my_free(m, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L8
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 1))) = uint8(v35)
	goto L21
L19:
	;
	goto L20
L20:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 1))))
	if v46 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	F_my_free(m, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L8
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	v49 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 1))) = uint8(v49)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v60 == int32(1) {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	F_my_free(m, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L33
	}
L32:
	;
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))) = uint8(v63)
	goto L37
L35:
	;
	goto L36
L36:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	if v74 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	F_my_free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L8
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v77)
	goto L45
L43:
	;
	goto L44
L44:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v88 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	F_my_free(m, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L8
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v91 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v91)
	goto L53
L51:
	;
	goto L52
L52:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v102 == int32(1) {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	F_my_free(m, v93)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	goto L52
L55:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L8
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))) = uint8(v105)
	goto L61
L59:
	;
	goto L60
L60:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	if v116 == int32(1) {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	F_my_free(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L8
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v119 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))) = uint8(v119)
	goto L69
L67:
	;
	goto L68
L68:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v130 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L69:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	F_my_free(m, v121)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L68
L71:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L8
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v133)
	goto L77
L75:
	;
	goto L76
L76:
	;
	return
L77:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_my_free(m, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L76
L79:
	;
	m.ExcPending = 0
	m.G0 = v3
	F__ZSt9terminatev(m)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L8
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
