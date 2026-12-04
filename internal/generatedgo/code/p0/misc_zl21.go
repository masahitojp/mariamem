package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL21add_key_fields_for_njP4JOINP10TABLE_LISTPP9KEY_FIELDPjPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	v20 = v13
	v21 = int64(0)
	v22 = int32(0)
	v23 = v13
	goto L1
L1:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v27 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L3:
	;
	goto L2
L4:
	;
	if v22 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	v37 = v27
	v38 = v26
	v39 = v22
	goto L6
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 600, 4)))
	if v41 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v32 = int32(0)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v34 == v32 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v37 = v34
	v38 = v33
	v39 = v32
	goto L6
L9:
	;
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if v40 != 0 {
		v20 = v38
		v22 = v39
		goto L1
	} else {
		goto L17
	}
L12:
	;
	v20 = v41
	v22 = int32(1)
	v23 = v38
	goto L1
L13:
	;
	goto L14
L14:
	;
	F__ZL21add_key_fields_for_njP4JOINP10TABLE_LISTPP9KEY_FIELDPjPP14SARGABLE_PARAM(m, l0, v37, l2, l3, l4)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	v20 = v38
	v22 = v39
	goto L1
L17:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 440, 8)))
	v20 = v38
	v21 = v48 | v21
	v22 = v39
	goto L1
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 316, 4)))
	m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int64, int32))(m, v53, l0, l2, l3, v21, l4)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	return
L21:
	;
	goto L20
}
func F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v51 int32
	_ = v51
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v134 int64
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v161 int64
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v198 int32
	_ = v198
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int64
	_ = v234
	var v236 int64
	_ = v236
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v280 int64
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v315 int32
	_ = v315
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v335 int32
	_ = v335
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(768)
	m.G0 = v14
	v17 = v14 + int32(48)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v14 + int32(80)
	v33 = v14 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4))) = v33
	v36 = v14 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4))) = v33
	goto L1
L1:
	;
	goto L2
L2:
	;
	goto L6
L4:
	;
	v330 = int32(m.ExcTag)
	v331 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN5mtr_tD2Ev(m, v17)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L50
	} else {
		goto L51
	}
L5:
	;
	F__ZN5mtr_tD2Ev(m, v17)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L4
	} else {
		goto L49
	}
L6:
	;
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = v51
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 2))) = uint16(v51)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v51
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 712, 4))) = v51
	v68 = v14 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4))) = v68
	v71 = v14 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4))) = v68
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v77 = v75 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))) = uint8(v77)
	goto L8
L7:
	;
	goto L31
L8:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v85 = v79&int32(252) | v82&int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))) = uint8(v85)
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v89 = int64(base.Ui64(v87) >> (uint(int64(32)) % 64))
	if v89 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(82))), 0, 2))))
	v103 = int32(8)
	v109 = (v102<<(uint(v103)%32) | int32(base.Ui32(v102)>>(uint(v103)%32))) & int32(65535)
	if base.Ui32(v109) < base.Ui32(int32(38)) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v98 = v93
	goto L9
L11:
	;
	goto L12
L12:
	;
	v95 = F__Z13fil_space_getj(m, base.I32_wrap_i64(v89))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v95
	v98 = v95
	goto L9
L14:
	;
	v181 = F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m, l0, int32(74), v17, l2)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L4
	} else {
		goto L28
	}
L15:
	;
	F__ZN5mtr_t6commitEv(m, v17)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L4
	} else {
		goto L27
	}
L16:
	;
	v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(92))), 0, 2))))
	v147 = int32(8)
	v153 = (v146<<(uint(v147)%32) | int32(base.Ui32(v146)>>(uint(v147)%32))) & int32(65535)
	if base.Ui32(v153) < base.Ui32(int32(38)) {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 52, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(74)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v136
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v134)
	F__Z15sql_print_errorPKcz(m, int32(8424189), v14)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L21
	}
L18:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v115 = v113 - int32(8)
	if base.Ui32(v115) < base.Ui32(v109) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 32, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(74))), 0, 4)))
	v126 = int32(8)
	if v117 == int32(base.Ui32((v120^base.I32_rotr(v120, int32(16)))&int32(-16711936))>>(uint(v126)%32))^base.I32_rotr(v120, v126) {
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	goto L15
L22:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 52, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v163
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = uint32(v161)
	F__Z15sql_print_errorPKcz(m, int32(8424189), v14+int32(16))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L4
	} else {
		goto L26
	}
L23:
	;
	if base.Ui32(v115) < base.Ui32(v153) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(84))), 0, 4)))
	if v159 == v120 {
		goto L14
	} else {
		goto L25
	}
L25:
	;
	goto L22
L26:
	;
	goto L15
L27:
	;
	goto L5
L28:
	;
	F__ZN5mtr_t6commitEv(m, v17)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	if v181 == int32(0) {
		goto L6
	} else {
		goto L30
	}
L30:
	;
	goto L7
L31:
	;
	v198 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 688, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = v198
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 2))) = uint16(v198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v198
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 712, 4))) = v198
	v215 = v14 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 4))) = v215
	v218 = v14 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4))) = v218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4))) = v215
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v224 = v222 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))) = uint8(v224)
	goto L33
L32:
	;
	goto L5
L33:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v232 = v226&int32(252) | v229&int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 6, 1))) = uint8(v232)
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v236 = int64(base.Ui64(v234) >> (uint(int64(32)) % 64))
	if v236 == int64(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(92))), 0, 2))))
	v250 = int32(8)
	v256 = (v249<<(uint(v250)%32) | int32(base.Ui32(v249)>>(uint(v250)%32))) & int32(65535)
	if base.Ui32(v256) < base.Ui32(int32(38)) {
		goto L41
	} else {
		goto L42
	}
L35:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	v245 = v240
	goto L34
L36:
	;
	goto L37
L37:
	;
	v242 = F__Z13fil_space_getj(m, base.I32_wrap_i64(v236))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v242
	v245 = v242
	goto L34
L39:
	;
	F__ZN5mtr_t6commitEv(m, v17)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L4
	} else {
		goto L47
	}
L40:
	;
	v294 = F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb(m, l0, int32(84), v17, l2)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L4
	} else {
		goto L46
	}
L41:
	;
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 52, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v282
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = uint32(v280)
	F__Z15sql_print_errorPKcz(m, int32(8424189), v14+int32(32))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L45
	}
L42:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v260-int32(8)) < base.Ui32(v256) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 32, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+int32(84))), 0, 4)))
	v273 = int32(8)
	if v264 == int32(base.Ui32((v267^base.I32_rotr(v267, int32(16)))&int32(-16711936))>>(uint(v273)%32))^base.I32_rotr(v267, v273) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L41
L45:
	;
	v297 = int32(1)
	goto L39
L46:
	;
	v297 = v294
	goto L39
L47:
	;
	if v297 == int32(0) {
		goto L31
	} else {
		goto L48
	}
L48:
	;
	goto L32
L49:
	;
	m.G0 = v14 + int32(768)
	return
L50:
	;
	return
L51:
	;
	{
		m.ExcTag = uint32(v330)
		m.ExcVals[0] = uint64(v331)
		m.ExcPending = 1
	}
	goto L50
}
func F__ZL21btr_node_ptr_max_sizePK12dict_index_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v137 int32
	_ = v137
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v331 int32
	_ = v331
	v2 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	v23 = v21 & int32(1)
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = int32(10)
	v40 = int32(base.Ui32(int32(base.Ui32(v19)>>(uint(v24)%32))&int32(1023)+int32(7))>>(uint(int32(3))%32)) + v24
	goto L3
L2:
	;
	v40 = v19<<(uint(int32(1))%32)&int32(2046) + int32(12)
	goto L3
L3:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v43 == int32(65536) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v50 = int32(16383)
	goto L6
L5:
	;
	v50 = int32(base.Ui32(v43-int32(137)) >> (uint(int32(1)) % 32))
	goto L6
L6:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v59 = v40
	v61 = v2
	v64 = v2
	goto L8
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L32
	} else {
		goto L101
	}
L8:
	;
	if v51&int32(64) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	return v59
L10:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 4)))
	v77 = int32(base.Ui32(v74) >> (uint(int32(10)) % 32))
	goto L12
L11:
	;
	v77 = v19
	goto L12
L12:
	;
	if base.Ui32(v64) < base.Ui32(v77&int32(1023)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v82 = v81 + v61
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(4))), 0, 4)))
	v90 = int32(base.Ui32(v86)>>(uint(int32(8))%32)) & int32(65535)
	v91 = int32(2)
	v92 = int32(-2)
	v94 = v86 & int32(255)
	switch v94 - int32(1) {
	case 0, 3, 10, 11:
		goto L18
	case 1, 2, 5, 7, 8, 9:
		goto L19
	case 4, 13:
		v300 = v92
		v301 = v59
		v302 = v91
		goto L17
	default:
		goto L7
	case 12:
		goto L20
	}
L14:
	;
	goto L15
L15:
	;
	goto L9
L16:
	;
	v59 = v321
	v61 = v61 + int32(12)
	v64 = v64 + int32(1)
	goto L8
L17:
	;
	if v21&int32(1) != 0 {
		goto L92
	} else {
		goto L93
	}
L18:
	;
	if v90 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	if v90 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	if (int32(base.Ui32(v86)>>(uint(int32(24))%32))^int32(base.Ui32(v86)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	if v23 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v108&int32(1024) == int32(0) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	if base.Ui32(v94) <= base.Ui32(int32(13)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(9))), 0, 2))))
	if v117&int32(16368) == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v321 = v90 + v59
	goto L16
L27:
	;
	if int32(1)<<(uint(v94)%32)&int32(16220) != 0 {
		goto L18
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(323))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	if v94 == int32(5) {
		v300 = v92
		v301 = v59
		v302 = v91
		goto L17
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	return int32(0)
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	if base.Ui32(int32(13)) < base.Ui32(v94) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	if v90 != int32(192) {
		goto L61
	} else {
		goto L62
	}
L37:
	;
	v300 = int32(0)
	v301 = v59 + v50
	v302 = int32(1)
	goto L17
L38:
	;
	if int32(1)<<(uint(v94)%32)&int32(12316) != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v321 = v59 + v23
	goto L16
L40:
	;
	if v94 != int32(1) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	if v21&int32(1) != 0 {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8756444, 0, 1))))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v155 == int32(0) {
		v178 = v154
		v179 = v155
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v179-v178 == int32(0) {
		goto L37
	} else {
		goto L51
	}
L44:
	;
	goto L43
L45:
	;
	if v154 != v155 {
		v178 = v154
		v179 = v155
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v163 = v150 + int32(1)
	v164 = int32(8756445)
	goto L47
L47:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v168 == int32(0) {
		v178 = v167
		v179 = v168
		goto L44
	} else {
		goto L49
	}
L48:
	;
	v178 = v167
	v179 = v168
	goto L44
L49:
	;
	v171 = int32(1)
	if v167 == v168 {
		v163 = v163 + v171
		v164 = v164 + v171
		goto L47
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8735615, 0, 1))))
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v187 == int32(0) {
		v210 = v186
		v211 = v187
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v211-v210 == int32(0) {
		goto L37
	} else {
		goto L60
	}
L53:
	;
	goto L52
L54:
	;
	if v186 != v187 {
		v210 = v186
		v211 = v187
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v195 = v150 + int32(1)
	v196 = int32(8735616)
	goto L56
L56:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))))
	if v200 == int32(0) {
		v210 = v199
		v211 = v200
		goto L53
	} else {
		goto L58
	}
L57:
	;
	v210 = v199
	v211 = v200
	goto L53
L58:
	;
	v203 = int32(1)
	if v199 == v200 {
		v195 = v195 + v203
		v196 = v196 + v203
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	goto L39
L61:
	;
	if base.Ui32(v90) < base.Ui32(int32(256)) {
		goto L89
	} else {
		goto L90
	}
L62:
	;
	if v61 != int32(12) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8464872, 0, 1))))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	if v230 == int32(0) {
		v253 = v229
		v254 = v230
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v254-v253 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	goto L64
L66:
	;
	if v229 != v230 {
		v253 = v229
		v254 = v230
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v238 = v225 + int32(1)
	v239 = int32(8464873)
	goto L68
L68:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	if v243 == int32(0) {
		v253 = v242
		v254 = v243
		goto L65
	} else {
		goto L70
	}
L69:
	;
	v253 = v242
	v254 = v243
	goto L65
L70:
	;
	v246 = int32(1)
	if v242 == v243 {
		v238 = v238 + v246
		v239 = v239 + v246
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v300 = int32(597)
	v301 = v59
	v302 = v91
	goto L17
L73:
	;
	goto L74
L74:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8464794, 0, 1))))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	if v265 == int32(0) {
		v288 = v264
		v289 = v265
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v290 != 0 {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	v290 = v289 - v288
	goto L75
L77:
	;
	if v264 != v265 {
		v288 = v264
		v289 = v265
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v273 = v225 + int32(1)
	v274 = int32(8464795)
	goto L79
L79:
	;
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))))
	if v278 == int32(0) {
		v288 = v277
		v289 = v278
		goto L76
	} else {
		goto L81
	}
L80:
	;
	v288 = v277
	v289 = v278
	goto L76
L81:
	;
	v281 = int32(1)
	if v277 == v278 {
		v273 = v273 + v281
		v274 = v274 + v281
		goto L79
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	v291 = int32(1)
	goto L85
L84:
	;
	v291 = int32(2)
	goto L85
L85:
	;
	if v290 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v294 = int32(192)
	goto L88
L87:
	;
	v294 = int32(597)
	goto L88
L88:
	;
	v300 = v294
	v301 = v59
	v302 = v291
	goto L17
L89:
	;
	v299 = int32(1)
	goto L91
L90:
	;
	v299 = int32(2)
	goto L91
L91:
	;
	v300 = v90
	v301 = v59
	v302 = v299
	goto L17
L92:
	;
	v306 = v302
	goto L94
L93:
	;
	v306 = int32(0)
	goto L94
L94:
	;
	v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(8))), 0, 2))))
	v312 = v310 & int32(4095)
	if base.Ui32(v300) < base.Ui32(v312) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v314 = v300
	goto L97
L96:
	;
	v314 = v312
	goto L97
L97:
	;
	if v312 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v315 = v314
	goto L100
L99:
	;
	v315 = v300
	goto L100
L100:
	;
	v321 = v306 + v301 + v315
	goto L16
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL21build_trig_stmt_queryP3THDP10TABLE_LISTP6StringS4_P25st_mysql_const_lex_stringPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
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
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v21 = F__ZN6String6appendEPKcm(m, l1, int32(8927713), int32(7))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
	v25 = int32(4)
	v29 = F__ZN13Binary_string4copyERKS_(m, l2+v25, l1+v25)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3528, 1))))
	if v31&int32(16) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v36 = F__ZN6String6appendEPKcm(m, l1, int32(8927900), int32(11))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4396, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 236, 4)))
	if v39 != int32(1) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L6
L8:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4512, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4508, 4)))
	v111 = v109 - v110
	v112 = int32(0)
	if v109 == v110 {
		goto L32
	} else {
		goto L33
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2540, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v44 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786528, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v104
	goto L8
L12:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2540, 4)))
	v96 = F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_(m, l0, l1, v93, v93+int32(8))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L29
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = l4
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(8800462)
	v62 = m.G0
	v64 = v62 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v16
	if v53 != 0 {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	if v47 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v48 != 0 {
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v49
	goto L12
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v82 - l4
	goto L12
L20:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4)))
	v67 = l4
	v68 = v53
	v69 = v66
	goto L23
L21:
	;
	v82 = l4
	goto L22
L22:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))) = uint8(v87)
	goto L19
L23:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v72)
	if v72 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v82 = v67
	goto L22
L25:
	;
	v74 = int32(1)
	v67 = v67 + v74
	v68 = v68 + v74
	goto L23
L26:
	;
	goto L27
L27:
	;
	v79 = v69 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 4))) = v79
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v81 != 0 {
		v68 = v81
		v69 = v79
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2540, 4)))
	v101 = F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_(m, l0, l2, v98, v98+int32(8))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L8
L31:
	;
	v189 = F__ZN6String6appendEPKcm(m, l1, v176, v180)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L1
	} else {
		goto L46
	}
L32:
	;
	v176 = v110
	v180 = v112
	goto L31
L33:
	;
	goto L34
L34:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 40, 4)))
	v119 = v117 + int32(1)
	v120 = v110
	v123 = v110 - v109
	goto L36
L35:
	;
	v176 = v120
	v180 = v148 - v123
	goto L31
L36:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v133)), 0, 1))))
	if v135&int32(8) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v176 = v110 + v111
	v180 = v112
	goto L31
L38:
	;
	v140 = int32(1)
	v148 = v112
	goto L41
L39:
	;
	goto L40
L40:
	;
	v171 = int32(1)
	v174 = v123 + v171
	if v174 != 0 {
		v120 = v120 + v171
		v123 = v174
		goto L36
	} else {
		goto L45
	}
L41:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+(v109-v140))), 0, 1))))
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v158)), 0, 1))))
	if v160&int32(8) == int32(0) {
		goto L35
	} else {
		goto L43
	}
L42:
	;
	v176 = v120
	v180 = int32(0)
	goto L31
L43:
	;
	if base.B2i32(v148 == v123+v140) == int32(0) {
		v148 = v148 - int32(1)
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	goto L37
L46:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4476, 4)))
	if v191 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	m.G0 = v16 + int32(16)
	return
L48:
	;
	v194 = F__ZN6String6appendEPKcm(m, l2, v176, v180)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L1
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4496, 4)))
	v197 = v176 - v110
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4508, 4)))
	v201 = F__ZN6String6appendEPKcm(m, l2, v176, v196-(v197+v198))
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L1
	} else {
		goto L52
	}
L51:
	;
	goto L47
L52:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4500, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4508, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4512, 4)))
	v213 = F__ZN6String6appendEPKcm(m, l2, v176+(v203-v204)-v197, v208+(v197+v180-(v203+v111)))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	goto L47
}
func F__ZL21emb_read_query_resultP8st_mysql(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 556, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 556, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 548, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v67
	if v67 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 544, 4)))
	if v15 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v12
	goto L6
L4:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 611, 2))) = uint16(v47)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 607, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v51
	F_my_free(m, v7)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	goto L4
L6:
	;
	v23 = l0 + int32(95)
	v24 = v11 + int32(32)
	v25 = int32(511)
	goto L9
L8:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v41)
	goto L5
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
	if v27 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v31 = int32(1)
	v32 = v23 + v31
	v36 = v25 - v31
	if v36 != 0 {
		v23 = v32
		v24 = v24 + v31
		v25 = v36
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	return int32(1)
L15:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v72
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = v75
	goto L17
L16:
	;
	goto L17
L17:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v77
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
	v85 = F_strcpy(m, l0+int32(607), v84)
	mBase = m.M
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = int32(0)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 1))))
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4)))
	goto L24
L20:
	;
	v122 = v88
	goto L21
L21:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 544, 4)))
	if v123 != 0 {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	v122 = v121
	goto L21
L23:
	;
	goto L22
L24:
	;
	v95 = v90
	v96 = v88 + int32(32)
	v97 = int32(511)
	goto L27
L26:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v113)
	goto L23
L27:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))) = uint8(v99)
	if v99 == int32(0) {
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	v103 = int32(1)
	v104 = v95 + v103
	v108 = v97 - v103
	if v108 != 0 {
		v95 = v104
		v96 = v96 + v103
		v97 = v108
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 552, 4))) = v7
	return int32(0)
L32:
	;
	goto L33
L33:
	;
	F_my_free(m, v7)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L13
	} else {
		goto L34
	}
L34:
	;
	return int32(0)
}
func F__ZL21fsp_table_inodes_rootP10inode_infoj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	if l1 == int32(-1) {
		v144 = int32(0)
		m.G0 = v9 + int32(32)
		return v144
	} else {
		v14 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v14
		v21 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, base.I64_extend_i32_u(l1), v9+int32(12), v14, v14)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 2))))
				v27 = int32(8)
				v31 = v26<<(uint(v27)%32) | int32(base.Ui32(v26)>>(uint(v27)%32))
				if base.Ui32(v31&int32(65535)) < base.Ui32(int32(38)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
					v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 82, 2))))
					v81 = int32(8)
					v85 = v80<<(uint(v81)%32) | int32(base.Ui32(v80)>>(uint(v81)%32))
					if base.Ui32(v85&int32(65535)) < base.Ui32(int32(38)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
						v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
						v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v144 = v139
						m.G0 = v9 + int32(32)
						return v144
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 78, 4)))
						v96 = int32(8)
						v100 = int32(base.Ui32((v90^base.I32_rotr(v90, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v90, v96)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 76, 4)))
						if base.Ui32(v103) <= base.Ui32(v100) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
							v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v144 = v139
							m.G0 = v9 + int32(32)
							return v144
						} else {
							v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
							if base.Ui32(v106-int32(8)) <= base.Ui32(v85&int32(65535)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
								v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v144 = v139
								m.G0 = v9 + int32(32)
								return v144
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_extend_i32_u(v85)&int64(65535) | base.I64_extend_i32_u(v100)<<(uint(int64(32))%64)
								v123 = v9 + int32(16)
								F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v9+int32(24), l0, v123, v123)
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
									if v128 != 0 {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
									}
									v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v144 = v139
									m.G0 = v9 + int32(32)
									return v144
								}
							}
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4)))
					v42 = int32(8)
					v46 = int32(base.Ui32((v36^base.I32_rotr(v36, int32(16)))&int32(-16711936))>>(uint(v42)%32)) ^ base.I32_rotr(v36, v42)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 76, 4)))
					if base.Ui32(v49) <= base.Ui32(v46) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 82, 2))))
						v81 = int32(8)
						v85 = v80<<(uint(v81)%32) | int32(base.Ui32(v80)>>(uint(v81)%32))
						if base.Ui32(v85&int32(65535)) < base.Ui32(int32(38)) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
							v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							v144 = v139
							m.G0 = v9 + int32(32)
							return v144
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 78, 4)))
							v96 = int32(8)
							v100 = int32(base.Ui32((v90^base.I32_rotr(v90, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v90, v96)
							v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 76, 4)))
							if base.Ui32(v103) <= base.Ui32(v100) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
								v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v144 = v139
								m.G0 = v9 + int32(32)
								return v144
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
								if base.Ui32(v106-int32(8)) <= base.Ui32(v85&int32(65535)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
									v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v144 = v139
									m.G0 = v9 + int32(32)
									return v144
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_extend_i32_u(v85)&int64(65535) | base.I64_extend_i32_u(v100)<<(uint(int64(32))%64)
									v123 = v9 + int32(16)
									F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v9+int32(24), l0, v123, v123)
									mBase = m.M
									v127 = m.ExcPending
									if v127 != 0 {
										return int32(0)
									} else {
										v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
										if v128 != 0 {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
										}
										v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v144 = v139
										m.G0 = v9 + int32(32)
										return v144
									}
								}
							}
						}
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
						if base.Ui32(v52-int32(8)) <= base.Ui32(v31&int32(65535)) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
							v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 82, 2))))
							v81 = int32(8)
							v85 = v80<<(uint(v81)%32) | int32(base.Ui32(v80)>>(uint(v81)%32))
							if base.Ui32(v85&int32(65535)) < base.Ui32(int32(38)) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
								v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v144 = v139
								m.G0 = v9 + int32(32)
								return v144
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 78, 4)))
								v96 = int32(8)
								v100 = int32(base.Ui32((v90^base.I32_rotr(v90, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v90, v96)
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 76, 4)))
								if base.Ui32(v103) <= base.Ui32(v100) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
									v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v144 = v139
									m.G0 = v9 + int32(32)
									return v144
								} else {
									v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
									if base.Ui32(v106-int32(8)) <= base.Ui32(v85&int32(65535)) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
										v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v144 = v139
										m.G0 = v9 + int32(32)
										return v144
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_extend_i32_u(v85)&int64(65535) | base.I64_extend_i32_u(v100)<<(uint(int64(32))%64)
										v123 = v9 + int32(16)
										F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v9+int32(24), l0, v123, v123)
										mBase = m.M
										v127 = m.ExcPending
										if v127 != 0 {
											return int32(0)
										} else {
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
											if v128 != 0 {
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
											}
											v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v144 = v139
											m.G0 = v9 + int32(32)
											return v144
										}
									}
								}
							}
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_extend_i32_u(v31)&int64(65535) | base.I64_extend_i32_u(v46)<<(uint(int64(32))%64)
							v69 = v9 + int32(16)
							F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v9+int32(24), l0, v69, v69)
							mBase = m.M
							v73 = m.ExcPending
							if v73 != 0 {
								return int32(0)
							} else {
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
								if v74 != 0 {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
								}
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
								v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 82, 2))))
								v81 = int32(8)
								v85 = v80<<(uint(v81)%32) | int32(base.Ui32(v80)>>(uint(v81)%32))
								if base.Ui32(v85&int32(65535)) < base.Ui32(int32(38)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
									v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
									v144 = v139
									m.G0 = v9 + int32(32)
									return v144
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 78, 4)))
									v96 = int32(8)
									v100 = int32(base.Ui32((v90^base.I32_rotr(v90, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v90, v96)
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 76, 4)))
									if base.Ui32(v103) <= base.Ui32(v100) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
										v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
										v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
										v144 = v139
										m.G0 = v9 + int32(32)
										return v144
									} else {
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
										if base.Ui32(v106-int32(8)) <= base.Ui32(v85&int32(65535)) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
											v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
											v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
											v144 = v139
											m.G0 = v9 + int32(32)
											return v144
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = base.I64_extend_i32_u(v85)&int64(65535) | base.I64_extend_i32_u(v100)<<(uint(int64(32))%64)
											v123 = v9 + int32(16)
											F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m, v9+int32(24), l0, v123, v123)
											mBase = m.M
											v127 = m.ExcPending
											if v127 != 0 {
												return int32(0)
											} else {
												v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
												if v128 != 0 {
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(37)
												}
												v135 = base.AtomicRmwSub32(m, v21, int32(180), int32(1))
												v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
												v144 = v139
												m.G0 = v9 + int32(32)
												return v144
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				v144 = v139
				m.G0 = v9 + int32(32)
				return v144
			}
		}
	}
}
func F__ZL21trx_undo_truncate_endR10trx_undo_tR5mtr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v45 int32
	_ = v45
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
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
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v377 int64
	_ = v377
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v407 int32
	_ = v407
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v477 int32
	_ = v477
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v22 == int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v543
L2:
	;
	v543 = int32(37)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1512, 8)))
	goto L5
L5:
	;
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 688, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v45
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))) = uint16(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 712, 4))) = v45
	v62 = l1 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = v62
	v65 = l1 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = v62
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v71 = v69 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v71)
	goto L7
L7:
	;
	goto L8
L8:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 32, 4)))
	if v75 == int32(-2) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if v91 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v80 = v78 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v80)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v83 = v82
	goto L13
L12:
	;
	v83 = v73
	goto L13
L13:
	;
	v85 = v83 + int32(4)
	v87 = int32(0)
	v91 = base.AtomicRmwCmpxchg32(m, v85, v87, v87, int32(2147483647))
	goto L15
L14:
	;
	goto L9
L15:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v85)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v100 = int32(0)
	v101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 32, 4))))
	v113 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v101|v104<<(uint(int64(32))%64), int32(2), v100, int32(10), l1, v20+int32(8))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L21
	} else {
		goto L25
	}
L21:
	;
	return int32(0)
L22:
	;
	goto L20
L23:
	;
	F__ZN5mtr_t6commitEv(m, l1)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L21
	} else {
		goto L127
	}
L24:
	;
	goto L106
L25:
	;
	if v113 == int32(0) {
		v477 = v100
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 2))))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if v118 != v119 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v152 = int32(65535)
	v155 = v151 & v152
	if base.Ui32(v155) <= base.Ui32(v148&v152) {
		v407 = v100
		goto L33
	} else {
		goto L34
	}
L28:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 42, 2))))
	v143 = int32(8)
	v148 = v139
	v150 = v141
	v151 = v142<<(uint(v143)%32) | int32(base.Ui32(v142)>>(uint(v143)%32))
	goto L27
L29:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 168, 4)))
	v139 = int32(56)
	v141 = v121
	goto L28
L30:
	;
	goto L31
L31:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 168, 4)))
	v124 = v123 + v117
	v125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 18, 2))))
	v126 = int32(8)
	v130 = v125<<(uint(v126)%32) | int32(base.Ui32(v125)>>(uint(v126)%32))
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 30, 2))))
	if v131 == int32(0) {
		v139 = v130
		v141 = v123
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v134 = int32(8)
	v148 = v130
	v150 = v123
	v151 = v131<<(uint(v134)%32) | int32(base.Ui32(v131)>>(uint(v134)%32))
	goto L27
L33:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v417 == v118 {
		v477 = v407
		goto L24
	} else {
		goto L87
	}
L34:
	;
	if v150 == int32(0) {
		v407 = v100
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v150-int32(2))), 0, 2))))
	v163 = int32(8)
	v171 = v162<<(uint(v163)%32) | int32(base.Ui32(v162)>>(uint(v163)%32))
	v176 = v100
	goto L36
L36:
	;
	v187 = v171 & int32(65535)
	v188 = v150 + v187
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 3, 1))))
	if v189 != int32(255) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v407 = v188
	goto L33
L38:
	;
	if base.Ui64(v377) < base.Ui64(v27) {
		v477 = v176
		goto L24
	} else {
		goto L80
	}
L39:
	;
	if base.I32_extend8_s(v189) < int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v250 = v188 + int32(4)
	v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 1))))
	if int32(0) <= v251 {
		goto L55
	} else {
		goto L56
	}
L42:
	;
	if base.Ui32(v189) <= base.Ui32(int32(191)) {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v247 = v189
	goto L44
L44:
	;
	v377 = base.I64_extend_i32_u(v247)
	goto L38
L45:
	;
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 3, 2))))
	v198 = int32(8)
	v377 = base.I64_extend_i32_u((v197<<(uint(v198)%32) | int32(base.Ui32(v197)>>(uint(v198)%32))) & int32(16383))
	goto L38
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v189) <= base.Ui32(int32(223)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(5))), 0, 1))))
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 3, 2))))
	v377 = base.I64_extend_i32_u(v210 | (v211<<(uint(int32(16))%32)|v211)&int32(2096896))
	goto L38
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v189) <= base.Ui32(int32(239)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 3, 4)))
	v223 = v221 & int32(-241)
	v229 = int32(8)
	v377 = base.I64_extend_i32_u(int32(base.Ui32((v221^base.I32_rotr(v223, int32(16)))&int32(-16711936))>>(uint(v229)%32)) ^ base.I32_rotr(v223, v229))
	goto L38
L52:
	;
	goto L53
L53:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 4)))
	v241 = int32(8)
	v247 = int32(base.Ui32((v235^base.I32_rotr(v235, int32(16)))&int32(-16711936))>>(uint(v241)%32)) ^ base.I32_rotr(v235, v241)
	goto L44
L54:
	;
	v315 = v250 + v310
	v316 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))))
	if int32(0) <= v316 {
		goto L68
	} else {
		goto L69
	}
L55:
	;
	v310 = int32(1)
	v311 = v251 & int32(255)
	goto L54
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v251) <= base.Ui32(int32(-65)) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v260 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 2))))
	v261 = int32(8)
	v310 = int32(2)
	v311 = (v260<<(uint(v261)%32) | int32(base.Ui32(v260)>>(uint(v261)%32))) & int32(16383)
	goto L54
L59:
	;
	goto L60
L60:
	;
	if base.Ui32(v251) <= base.Ui32(int32(-33)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(6))), 0, 1))))
	v274 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 4, 2))))
	v310 = int32(3)
	v311 = v273 | (v274<<(uint(int32(16))%32)|v274)&int32(2096896)
	goto L54
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(v251) <= base.Ui32(int32(-17)) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v286 = v284 & int32(-241)
	v292 = int32(8)
	v310 = int32(4)
	v311 = int32(base.Ui32((v284^base.I32_rotr(v286, int32(16)))&int32(-16711936))>>(uint(v292)%32)) ^ base.I32_rotr(v286, v292)
	goto L54
L65:
	;
	goto L66
L66:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 5, 4)))
	v304 = int32(8)
	v310 = int32(5)
	v311 = int32(base.Ui32((v298^base.I32_rotr(v298, int32(16)))&int32(-16711936))>>(uint(v304)%32)) ^ base.I32_rotr(v298, v304)
	goto L54
L67:
	;
	v377 = base.I64_extend_i32_u(v311)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v370)
	goto L38
L68:
	;
	v370 = v316 & int32(255)
	goto L67
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(v316) <= base.Ui32(int32(-65)) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 2))))
	v324 = int32(8)
	v370 = (v323<<(uint(v324)%32) | int32(base.Ui32(v323)>>(uint(v324)%32))) & int32(16383)
	goto L67
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v316) <= base.Ui32(int32(-33)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+int32(2))), 0, 1))))
	v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 2))))
	v370 = v335 | (v336<<(uint(int32(16))%32)|v336)&int32(2096896)
	goto L67
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v316) <= base.Ui32(int32(-17)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v347 = v345 & int32(-241)
	v353 = int32(8)
	v370 = int32(base.Ui32((v345^base.I32_rotr(v347, int32(16)))&int32(-16711936))>>(uint(v353)%32)) ^ base.I32_rotr(v347, v353)
	goto L67
L78:
	;
	goto L79
L79:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 1, 4)))
	v364 = int32(8)
	v370 = int32(base.Ui32((v358^base.I32_rotr(v358, int32(16)))&int32(-16711936))>>(uint(v364)%32)) ^ base.I32_rotr(v358, v364)
	goto L67
L80:
	;
	if v118 == v119 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v150)), 18, 2))))
	v382 = int32(8)
	v390 = (v381<<(uint(v382)%32) | int32(base.Ui32(v381)>>(uint(v382)%32))) & int32(65535)
	goto L83
L82:
	;
	v390 = int32(56)
	goto L83
L83:
	;
	if v390 == v187 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	goto L86
L85:
	;
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188-int32(2))), 0, 2))))
	v395 = int32(8)
	v171 = v394<<(uint(v395)%32) | int32(base.Ui32(v394)>>(uint(v395)%32))
	v176 = v188
	goto L36
L86:
	;
	goto L37
L87:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v419 - int32(1)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v427 = F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t(m, v423, int32(0), v118, v417, l1, v20+int32(12))
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L21
	} else {
		goto L88
	}
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v427
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v430
	if v430 != 0 {
		v477 = v407
		goto L24
	} else {
		goto L89
	}
L89:
	;
	goto L90
L90:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v434 = v432 + int32(4)
	goto L94
L93:
	;
	goto L23
L94:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 4, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	v446 = int32(1)
	v450 = v445 & int32(2147483647)
	if v450 != v446 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v457 != 0 {
		goto L103
	} else {
		goto L104
	}
L96:
	;
	v453 = v445 - v446
	goto L98
L97:
	;
	v453 = int32(0)
	goto L98
L98:
	;
	if v450 != int32(2147483647) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v457 = v453
	goto L101
L100:
	;
	v457 = int32(0)
	goto L101
L101:
	;
	v459 = base.AtomicRmwCmpxchg32(m, v434, int32(0), v445, v457)
	if v459 != v445 {
		goto L94
	} else {
		goto L102
	}
L102:
	;
	goto L95
L103:
	;
	goto L93
L104:
	;
	v461 = int32(0)
	if base.B2i32(v444 == v461)&base.B2i32(v461 <= v445) != 0 {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	F___wasilibc_futex_wake_wasix(m, v434, v450)
	mBase = m.M
	goto L103
L106:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v489 = v487 + int32(4)
	goto L110
L107:
	;
	if v477 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L109:
	;
	goto L107
L110:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 4, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 4)))
	v501 = int32(1)
	v505 = v500 & int32(2147483647)
	if v505 != v501 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v512 != 0 {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	v508 = v500 - v501
	goto L114
L113:
	;
	v508 = int32(0)
	goto L114
L114:
	;
	if v505 != int32(2147483647) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v512 = v508
	goto L117
L116:
	;
	v512 = int32(0)
	goto L117
L117:
	;
	v514 = base.AtomicRmwCmpxchg32(m, v489, int32(0), v500, v512)
	if v514 != v500 {
		goto L110
	} else {
		goto L118
	}
L118:
	;
	goto L111
L119:
	;
	goto L109
L120:
	;
	v516 = int32(0)
	if base.B2i32(v499 == v516)&base.B2i32(v516 <= v500) != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	F___wasilibc_futex_wake_wasix(m, v489, v505)
	mBase = m.M
	goto L119
L122:
	;
	F__ZN5mtr_t6commitEv(m, l1)
	mBase = m.M
	v536 = m.ExcPending
	if v536 != 0 {
		goto L21
	} else {
		goto L126
	}
L123:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v527 != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 168, 4)))
	v532 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l1, v113, v528+int32(42), v477-v528)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L21
	} else {
		goto L125
	}
L125:
	;
	goto L122
L126:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v543 = v537
	goto L1
L127:
	;
	goto L5
}
