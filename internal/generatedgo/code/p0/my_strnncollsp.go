package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_strnncollsp_nchars_sjis_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v62 int32
	_ = v62
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v117 int32
	_ = v117
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v15 = l3 + l4
	v16 = l1 + l2
	v18 = l1
	v20 = l3
	v22 = l5
	goto L4
L4:
	;
	v27 = int32(0)
	v28 = int32(8192)
	v31 = base.B2i32(base.Ui32(v16) <= base.Ui32(v18))
	if base.Ui32(v16) <= base.Ui32(v18) {
		v83 = v28
		v85 = v27
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v150
L6:
	;
	if base.Ui32(v15) <= base.Ui32(v20) {
		v138 = v27
		v139 = v28
		goto L24
	} else {
		goto L25
	}
L7:
	;
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v34 = v32 & int32(255)
	if v32 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v83 = v81
	v85 = int32(1)
	goto L6
L9:
	;
	if base.Ui32(v16) < base.Ui32(v18+int32(2)) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	if base.Ui32(int32(62)) < base.Ui32((v32+int32(95))&int32(255)) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 15570624, 1))))
	v81 = v43 << (uint(int32(8)) % 32)
	goto L8
L13:
	;
	goto L12
L14:
	;
	v81 = v34 | int32(65280)
	goto L8
L15:
	;
	if base.B2i32(v32 != int32(-128))&base.B2i32(base.Ui32(v32) < base.Ui32(int32(-96))) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(int32(28)) < base.Ui32((v32+int32(32))&int32(255)) {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	if int32(-3) <= v62 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	if base.Ui32(int32(62)) < base.Ui32((v62+int32(-64))&int32(255)) {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v83 = v62&int32(255) | v34<<(uint(int32(8))%32)
	v85 = int32(2)
	goto L6
L23:
	;
	goto L22
L24:
	;
	v140 = v83 - v139
	if v140 != 0 {
		v150 = v140
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v87 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	v89 = v87 & int32(255)
	if v87 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v138 = int32(1)
	v139 = v136
	goto L24
L27:
	;
	if base.Ui32(v15) < base.Ui32(v20+int32(2)) {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	if base.Ui32(int32(62)) < base.Ui32((v87+int32(95))&int32(255)) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 15570624, 1))))
	v136 = v98 << (uint(int32(8)) % 32)
	goto L26
L31:
	;
	goto L30
L32:
	;
	v136 = v89 | int32(65280)
	goto L26
L33:
	;
	if base.B2i32(v87 != int32(-128))&base.B2i32(base.Ui32(v87) < base.Ui32(int32(-96))) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if base.Ui32(int32(28)) < base.Ui32((v87+int32(32))&int32(255)) {
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v117 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))))
	if int32(-3) <= v117 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	if base.Ui32(int32(62)) < base.Ui32((v117+int32(-64))&int32(255)) {
		goto L32
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v138 = int32(2)
	v139 = v117&int32(255) | v89<<(uint(int32(8))%32)
	goto L24
L41:
	;
	goto L40
L42:
	;
	goto L5
L43:
	;
	v141 = int32(0)
	if v31&base.B2i32(base.Ui32(v15) <= base.Ui32(v20)) != 0 {
		v150 = v141
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v147 = v22 - int32(1)
	if v147 != 0 {
		v18 = v18 + v85
		v20 = v138 + v20
		v22 = v147
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v150 = v141
	goto L42
}
func F_my_strnncollsp_nchars_ujis_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v101 int32
	_ = v101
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
	var v119 int32
	_ = v119
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v16 = l3 + l4
	v17 = l1 + l2
	v19 = l1
	v21 = l3
	v23 = l5
	goto L4
L4:
	;
	v29 = int32(32)
	v32 = base.B2i32(base.Ui32(v17) <= base.Ui32(v19))
	if base.Ui32(v17) <= base.Ui32(v19) {
		v105 = v29
		v107 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v195
L6:
	;
	if base.Ui32(v16) <= base.Ui32(v21) {
		v182 = v29
		v184 = int32(0)
		goto L25
	} else {
		goto L26
	}
L7:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v34 = base.I32_extend8_s(v33)
	if v34 < int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v38 = v19 + int32(2)
	if base.Ui32(v17) < base.Ui32(v38) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v101 = v33
	goto L10
L10:
	;
	v105 = v101
	v107 = int32(1)
	goto L6
L11:
	;
	v101 = v33 | int32(16711680)
	goto L10
L12:
	;
	if v34 == int32(-114) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if base.Ui32(v17) < base.Ui32(v19+int32(3)) {
		goto L11
	} else {
		goto L21
	}
L14:
	;
	v105 = v62&int32(255)<<(uint(int32(8))%32) | v33<<(uint(int32(16))%32)
	v107 = int32(2)
	goto L6
L15:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v42+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v62 = v42
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32((v34+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L11
L19:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v55+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v62 = v55
	goto L14
L21:
	;
	if v34 != int32(-113) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	if base.Ui32((v76+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if base.Ui32((v83+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v105 = v76<<(uint(int32(8))%32) | v83 | int32(9371648)
	v107 = int32(3)
	goto L6
L25:
	;
	v185 = v105 - v182
	if v185 != 0 {
		v195 = v185
		goto L44
	} else {
		goto L45
	}
L26:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v111 = base.I32_extend8_s(v110)
	if v111 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v115 = v21 + int32(2)
	if base.Ui32(v16) < base.Ui32(v115) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v178 = v110
	goto L29
L29:
	;
	v182 = v178
	v184 = int32(1)
	goto L25
L30:
	;
	v178 = v110 | int32(16711680)
	goto L29
L31:
	;
	if v111 == int32(-114) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	if base.Ui32(v16) < base.Ui32(v21+int32(3)) {
		goto L30
	} else {
		goto L40
	}
L33:
	;
	v182 = v139&int32(255)<<(uint(int32(8))%32) | v110<<(uint(int32(16))%32)
	v184 = int32(2)
	goto L25
L34:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v119+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v139 = v119
		goto L33
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32((v111+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L32
	} else {
		goto L38
	}
L37:
	;
	goto L30
L38:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v132+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	v139 = v132
	goto L33
L40:
	;
	if v111 != int32(-113) {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if base.Ui32((v153+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L42
	}
L42:
	;
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	if base.Ui32((v160+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L30
	} else {
		goto L43
	}
L43:
	;
	v182 = v153<<(uint(int32(8))%32) | v160 | int32(9371648)
	v184 = int32(3)
	goto L25
L44:
	;
	goto L5
L45:
	;
	v186 = int32(0)
	if v32&base.B2i32(base.Ui32(v16) <= base.Ui32(v21)) != 0 {
		v195 = v186
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v192 = v23 - int32(1)
	if v192 != 0 {
		v19 = v19 + v107
		v21 = v184 + v21
		v23 = v192
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v195 = v186
	goto L44
}
func F_my_strnncollsp_nchars_utf8mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	if l5 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v19 = l3 + l4
	v20 = l1 + l2
	v22 = l1
	v24 = l3
	v26 = l5
	goto L4
L4:
	;
	v35 = int32(32)
	v38 = base.B2i32(base.Ui32(v20) <= base.Ui32(v22))
	if base.Ui32(v20) <= base.Ui32(v22) {
		v154 = v35
		v156 = int32(0)
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v291
L6:
	;
	if base.Ui32(v19) <= base.Ui32(v24) {
		v275 = int32(0)
		v276 = v35
		goto L35
	} else {
		goto L36
	}
L7:
	;
	v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v41 = v39 & int32(255)
	if int32(0) <= v39 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v44 = int32(1)
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41<<(uint(v44)%32))), 8964432, 2))))
	v154 = v47
	v156 = v44
	goto L6
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(v39) < base.Ui32(int32(-62)) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v154 = v41 | int32(16711680)
	v156 = int32(1)
	goto L6
L12:
	;
	v51 = v22 + int32(2)
	if base.Ui32(v20) < base.Ui32(v51) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v39) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v75 = v22 + int32(3)
	if base.Ui32(v20) < base.Ui32(v75) {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v55 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39&int32(28))), 18127264, 4)))
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+(v55&int32(63)|v39<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v154 = v71
	v156 = int32(2)
	goto L6
L17:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v39) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if base.Ui32(v20) < base.Ui32(v22+int32(4)) {
		goto L11
	} else {
		goto L27
	}
L19:
	;
	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v79 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if int32(-65) < v82 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	if base.B2i32(base.Ui32(v79) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v39) <= base.Ui32(int32(-32))) != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v91 = int32(255)
	v99 = int32(128)
	v101 = int32(6)
	v103 = v41<<(uint(int32(12))%32)&int32(61440) | (v79&v91^v99)<<(uint(v101)%32)
	v106 = v103 | (v82&v91 ^ v99)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v103)>>(uint(v101)%32))&int32(1020))), 18127264, 4)))
	if v111 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v154 = v118
	v156 = int32(3)
	goto L6
L24:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+v106&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v118 = v117
	goto L26
L25:
	;
	v118 = v106
	goto L26
L26:
	;
	goto L23
L27:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v39) {
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1, 1))))
	if int32(-65) < v126 {
		goto L11
	} else {
		goto L29
	}
L29:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if int32(-65) < v129 {
		goto L11
	} else {
		goto L30
	}
L30:
	;
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	if int32(-65) < v132 {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	if base.B2i32(base.Ui32(v126) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v39) <= base.Ui32(int32(-16))) != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v140 = int32(4)
	v141 = int32(65533)
	if base.Ui32(v39) < base.Ui32(int32(-12)) {
		v154 = v141
		v156 = v140
		goto L6
	} else {
		goto L33
	}
L33:
	;
	if base.Ui32(v126) < base.Ui32(int32(-112)) {
		v154 = v141
		v156 = v140
		goto L6
	} else {
		goto L34
	}
L34:
	;
	goto L11
L35:
	;
	v281 = v154 - v276
	if v281 != 0 {
		v291 = v281
		goto L64
	} else {
		goto L65
	}
L36:
	;
	v161 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v163 = v161 & int32(255)
	if int32(0) <= v161 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v166 = int32(1)
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v166)%32))), 8964432, 2))))
	v275 = v166
	v276 = v169
	goto L35
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v161) < base.Ui32(int32(-62)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v275 = int32(1)
	v276 = v163 | int32(16711680)
	goto L35
L41:
	;
	v173 = v24 + int32(2)
	if base.Ui32(v19) < base.Ui32(v173) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(int32(-33)) < base.Ui32(v161) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v197 = v24 + int32(3)
	if base.Ui32(v19) < base.Ui32(v197) {
		goto L40
	} else {
		goto L46
	}
L44:
	;
	v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v177 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161&int32(28))), 18127264, 4)))
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+(v177&int32(63)|v161<<(uint(int32(6))%32))&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v275 = int32(2)
	v276 = v193
	goto L35
L46:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v161) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if base.Ui32(v19) < base.Ui32(v24+int32(4)) {
		goto L40
	} else {
		goto L56
	}
L48:
	;
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v201 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v204 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if int32(-65) < v204 {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	if base.B2i32(base.Ui32(v201) < base.Ui32(int32(-96)))&base.B2i32(base.Ui32(v161) <= base.Ui32(int32(-32))) != 0 {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v213 = int32(255)
	v221 = int32(128)
	v223 = int32(6)
	v225 = v163<<(uint(int32(12))%32)&int32(61440) | (v201&v213^v221)<<(uint(v223)%32)
	v228 = v225 | (v204&v213 ^ v221)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v225)>>(uint(v223)%32))&int32(1020))), 18127264, 4)))
	if v233 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v275 = int32(3)
	v276 = v240
	goto L35
L53:
	;
	v239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v228&int32(255)<<(uint(int32(1))%32))), 0, 2))))
	v240 = v239
	goto L55
L54:
	;
	v240 = v228
	goto L55
L55:
	;
	goto L52
L56:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v161) {
		goto L40
	} else {
		goto L57
	}
L57:
	;
	v248 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))))
	if int32(-65) < v248 {
		goto L40
	} else {
		goto L58
	}
L58:
	;
	v251 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if int32(-65) < v251 {
		goto L40
	} else {
		goto L59
	}
L59:
	;
	v254 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if int32(-65) < v254 {
		goto L40
	} else {
		goto L60
	}
L60:
	;
	if base.B2i32(base.Ui32(v248) < base.Ui32(int32(-112)))&base.B2i32(base.Ui32(v161) <= base.Ui32(int32(-16))) != 0 {
		goto L40
	} else {
		goto L61
	}
L61:
	;
	v262 = int32(4)
	v263 = int32(65533)
	if base.Ui32(v161) < base.Ui32(int32(-12)) {
		v275 = v262
		v276 = v263
		goto L35
	} else {
		goto L62
	}
L62:
	;
	if base.Ui32(v248) < base.Ui32(int32(-112)) {
		v275 = v262
		v276 = v263
		goto L35
	} else {
		goto L63
	}
L63:
	;
	goto L40
L64:
	;
	goto L5
L65:
	;
	v282 = int32(0)
	if v38&base.B2i32(base.Ui32(v19) <= base.Ui32(v24)) != 0 {
		v291 = v282
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v288 = v26 - int32(1)
	if v288 != 0 {
		v22 = v22 + v156
		v24 = v275 + v24
		v26 = v288
		goto L4
	} else {
		goto L67
	}
L67:
	;
	v291 = v282
	goto L64
}
func F_my_strnncollsp_ujis_japanese_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	v12 = l3 + l4
	v13 = l1 + l2
	v15 = l1
	v17 = l3
	for {
		v25 = int32(32)
		v28 = base.B2i32(base.Ui32(v13) <= base.Ui32(v15))
		if base.Ui32(v13) <= base.Ui32(v15) {
			v100 = v25
			v102 = int32(0)
		} else {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
			v30 = base.I32_extend8_s(v29)
			if int32(0) <= v30 {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 14061680, 1))))
				v100 = v33
				v102 = int32(1)
			} else {
				v36 = v15 + int32(2)
				if base.Ui32(v13) < base.Ui32(v36) {
					v100 = v29 | int32(16711680)
					v102 = int32(1)
				} else {
					if v30 == int32(-114) {
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
						if base.Ui32((v40+int32(95))&int32(255)) < base.Ui32(int32(63)) {
							v60 = v40
							v100 = v60&int32(255)<<(uint(int32(8))%32) | v29<<(uint(int32(16))%32)
							v102 = int32(2)
						} else {
							v100 = v29 | int32(16711680)
							v102 = int32(1)
						}
					} else {
						if base.Ui32((v30+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							if base.Ui32(v13) < base.Ui32(v15+int32(3)) {
								v100 = v29 | int32(16711680)
								v102 = int32(1)
							} else {
								if v30 != int32(-113) {
									v100 = v29 | int32(16711680)
									v102 = int32(1)
								} else {
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
									if base.Ui32((v74+int32(1))&int32(255)) < base.Ui32(int32(162)) {
										v100 = v29 | int32(16711680)
										v102 = int32(1)
									} else {
										v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
										if base.Ui32((v81+int32(1))&int32(255)) < base.Ui32(int32(162)) {
											v100 = v29 | int32(16711680)
											v102 = int32(1)
										} else {
											v100 = v74<<(uint(int32(8))%32) | v81 | int32(9371648)
											v102 = int32(3)
										}
									}
								}
							}
						} else {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
							if base.Ui32((v53+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								v100 = v29 | int32(16711680)
								v102 = int32(1)
							} else {
								v60 = v53
								v100 = v60&int32(255)<<(uint(int32(8))%32) | v29<<(uint(int32(16))%32)
								v102 = int32(2)
							}
						}
					}
				}
			}
		}
		v104 = base.B2i32(base.Ui32(v12) <= base.Ui32(v17))
		if base.Ui32(v12) <= base.Ui32(v17) {
			v176 = v25
			v178 = int32(0)
		} else {
			v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
			v106 = base.I32_extend8_s(v105)
			if int32(0) <= v106 {
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 14061680, 1))))
				v176 = v109
				v178 = int32(1)
			} else {
				v112 = v17 + int32(2)
				if base.Ui32(v12) < base.Ui32(v112) {
					v176 = v105 | int32(16711680)
					v178 = int32(1)
				} else {
					if v106 == int32(-114) {
						v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
						if base.Ui32((v116+int32(95))&int32(255)) < base.Ui32(int32(63)) {
							v136 = v116
							v176 = v136&int32(255)<<(uint(int32(8))%32) | v105<<(uint(int32(16))%32)
							v178 = int32(2)
						} else {
							v176 = v105 | int32(16711680)
							v178 = int32(1)
						}
					} else {
						if base.Ui32((v106+int32(1))&int32(255)) < base.Ui32(int32(162)) {
							if base.Ui32(v12) < base.Ui32(v17+int32(3)) {
								v176 = v105 | int32(16711680)
								v178 = int32(1)
							} else {
								if v106 != int32(-113) {
									v176 = v105 | int32(16711680)
									v178 = int32(1)
								} else {
									v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
									if base.Ui32((v150+int32(1))&int32(255)) < base.Ui32(int32(162)) {
										v176 = v105 | int32(16711680)
										v178 = int32(1)
									} else {
										v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
										if base.Ui32((v157+int32(1))&int32(255)) < base.Ui32(int32(162)) {
											v176 = v105 | int32(16711680)
											v178 = int32(1)
										} else {
											v176 = v150<<(uint(int32(8))%32) | v157 | int32(9371648)
											v178 = int32(3)
										}
									}
								}
							}
						} else {
							v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
							if base.Ui32((v129+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								v176 = v105 | int32(16711680)
								v178 = int32(1)
							} else {
								v136 = v129
								v176 = v136&int32(255)<<(uint(int32(8))%32) | v105<<(uint(int32(16))%32)
								v178 = int32(2)
							}
						}
					}
				}
			}
		}
		if v28&v104 != 0 {
			break
		} else {
			if v100 != v176 {
				break
			} else {
				v15 = v15 + v102
				v17 = v178 + v17
				continue
			}
			break
		}
		break
	}
	return v100 - v176
}
func F_my_strnncollsp_utf16_general_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v128
L3:
	;
	goto L2
L4:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v79 = v16 + int32(2)
	if base.Ui32(v11) < base.Ui32(v79) {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v26 = v14 + int32(2)
	if base.Ui32(v12) < base.Ui32(v26) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v70 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v128 = v70
		goto L3
	} else {
		goto L19
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v73 = v66
		v75 = v64
		goto L4
	} else {
		goto L18
	}
L9:
	;
	v64 = int32(1)
	v66 = v24 | int32(16711680)
	goto L8
L10:
	;
	if v24&int32(248) != int32(216) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	v33 = int32(2)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24<<(uint(v33)%32))), 18127264, 4)))
	if v39 == int32(0) {
		v64 = v33
		v66 = v24<<(uint(int32(8))%32) | v32
		goto L8
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(4)) {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v32<<(uint(int32(1))%32))), 0, 2))))
	v64 = v33
	v66 = v45
	goto L8
L15:
	;
	if v24&int32(220) != int32(216) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v53&int32(252) != int32(220) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v64 = int32(4)
	v66 = int32(65533)
	goto L8
L18:
	;
	v128 = int32(1)
	goto L3
L19:
	;
	v73 = int32(32)
	v75 = v70
	goto L4
L20:
	;
	if v75 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v116 = int32(1)
	v119 = v77 | int32(16711680)
	goto L20
L22:
	;
	if v77&int32(248) != int32(216) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	v86 = int32(2)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(v86)%32))), 18127264, 4)))
	if v92 == int32(0) {
		v116 = v86
		v119 = v77<<(uint(int32(8))%32) | v85
		goto L20
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(4)) {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v85<<(uint(int32(1))%32))), 0, 2))))
	v116 = v86
	v119 = v98
	goto L20
L27:
	;
	if v77&int32(220) != int32(216) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	if v106&int32(252) != int32(220) {
		goto L21
	} else {
		goto L29
	}
L29:
	;
	v116 = int32(4)
	v119 = int32(65533)
	goto L20
L30:
	;
	return int32(-1)
L31:
	;
	goto L32
L32:
	;
	v124 = v73 - v119
	if v124 != 0 {
		v128 = v124
		goto L3
	} else {
		goto L33
	}
L33:
	;
	v14 = v14 + v75
	v16 = v16 + v116
	goto L1
}
func F_my_strnncollsp_utf16le_general_nopad_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	v11 = l3 + l4
	v12 = l1 + l2
	v14 = l1
	v16 = l3
	goto L1
L1:
	;
	if base.Ui32(v14) < base.Ui32(v12) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	return v133
L3:
	;
	goto L2
L4:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(2)) {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(2)) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v73 = int32(0)
	if base.Ui32(v11) <= base.Ui32(v16) {
		v133 = v73
		goto L3
	} else {
		goto L19
	}
L8:
	;
	if base.Ui32(v16) < base.Ui32(v11) {
		v77 = v69
		v78 = v67
		goto L4
	} else {
		goto L18
	}
L9:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v67 = int32(1)
	v69 = v62 | int32(16711680)
	goto L8
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1, 1))))
	if v27&int32(248) != int32(216) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v33 = int32(2)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27<<(uint(v33)%32))), 18127264, 4)))
	if v39 == int32(0) {
		v67 = v33
		v69 = v27<<(uint(int32(8))%32) | v32
		goto L8
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v12) < base.Ui32(v14+int32(4)) {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v32<<(uint(int32(1))%32))), 0, 2))))
	v67 = v33
	v69 = v45
	goto L8
L15:
	;
	if v27&int32(220) != int32(216) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 3, 1))))
	if v53&int32(252) != int32(220) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v67 = int32(4)
	v69 = int32(65533)
	goto L8
L18:
	;
	v133 = int32(1)
	goto L3
L19:
	;
	v77 = int32(32)
	v78 = v73
	goto L4
L20:
	;
	if v78 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L21:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v122 = int32(1)
	v125 = v118 | int32(16711680)
	goto L20
L22:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1, 1))))
	if v83&int32(248) != int32(216) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v89 = int32(2)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83<<(uint(v89)%32))), 18127264, 4)))
	if v95 == int32(0) {
		v122 = v89
		v125 = v83<<(uint(int32(8))%32) | v88
		goto L20
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v11) < base.Ui32(v16+int32(4)) {
		goto L21
	} else {
		goto L27
	}
L26:
	;
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95+v88<<(uint(int32(1))%32))), 0, 2))))
	v122 = v89
	v125 = v101
	goto L20
L27:
	;
	if v83&int32(220) != int32(216) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 3, 1))))
	if v109&int32(252) != int32(220) {
		goto L21
	} else {
		goto L29
	}
L29:
	;
	v122 = int32(4)
	v125 = int32(65533)
	goto L20
L30:
	;
	return int32(-1)
L31:
	;
	goto L32
L32:
	;
	v130 = v77 - v125
	if v130 != 0 {
		v133 = v130
		goto L3
	} else {
		goto L33
	}
L33:
	;
	v14 = v14 + v78
	v16 = v16 + v122
	goto L1
}
func F_my_strnncollsp_win1250ch(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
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
	var v136 int32
	_ = v136
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v193 int32
	_ = v193
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v306 int32
	_ = v306
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v336 int32
	_ = v336
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v444 int32
	_ = v444
	v6 = int32(0)
	if l2 == v6 {
		v31 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l4 == int32(0) {
		v53 = v6
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v14 = l2
	goto L3
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(1)+v14)), 0, 1))))
	if v19 != int32(32) {
		v31 = v14
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v31 = int32(0)
	goto L1
L5:
	;
	v23 = v14 - int32(1)
	if v23 != 0 {
		v14 = v23
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v54 = int32(0)
	goto L17
L8:
	;
	v40 = l4
	goto L9
L9:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3-int32(1)+v40)), 0, 1))))
	if v43 != int32(32) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v53 = v6
	goto L7
L11:
	;
	v53 = v40
	goto L7
L12:
	;
	goto L13
L13:
	;
	v47 = v40 - int32(1)
	if v47 != 0 {
		v40 = v47
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	return v255 - v444
L17:
	;
	goto L18
L18:
	;
	v74 = int32(1)
	v84 = l1
	v85 = l3
	v87 = v54
	v89 = v54
	v90 = v54
	goto L23
L22:
	;
	goto L15
L23:
	;
	if v31 <= v84-l1 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v444 = int32(0)
	goto L22
L25:
	;
	if v53 <= v85-l3 {
		goto L54
	} else {
		goto L55
	}
L26:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117+v118)), 0, 1))))
	if v120 != int32(255) {
		v223 = v120
		v229 = v114
		v232 = v87
		goto L35
	} else {
		goto L36
	}
L27:
	;
	v100 = int32(0)
	if v31 <= v100 {
		v253 = v84
		v255 = v100
		v256 = v87
		v258 = v89
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v89 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	if v89 != 0 {
		v253 = v84
		v255 = v100
		v256 = v87
		v258 = v89
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v114 = l1
	v115 = int32(5)
	v116 = int32(1)
	v117 = int32(13779216)
	goto L26
L32:
	;
	v114 = v84
	v115 = int32(4)
	v116 = int32(0)
	v117 = int32(13778960)
	goto L26
L33:
	;
	goto L34
L34:
	;
	v114 = v84
	v115 = int32(5)
	v116 = int32(1)
	v117 = int32(13779216)
	goto L26
L35:
	;
	v253 = v229 + int32(1)
	v255 = v223 & int32(255)
	v256 = v232
	v258 = v116
	goto L25
L36:
	;
	if v31 <= v114-l1 {
		v203 = v114
		v206 = v87
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206<<(uint(int32(3))%32)|v115)), 13779472, 1))))
	v223 = v222
	v229 = v203 - int32(1)
	v232 = v206
	goto L35
L38:
	;
	v136 = int32(0)
	goto L39
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136<<(uint(int32(3))%32))), 13779472, 4)))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if v150 == int32(0) {
		v203 = v114
		v206 = v136
		goto L37
	} else {
		goto L41
	}
L40:
	;
	v223 = int32(255)
	v229 = v114
	v232 = v193
	goto L35
L41:
	;
	v156 = int32(0)
	v166 = v150
	goto L43
L42:
	;
	v193 = v136 + int32(1)
	if v193 != int32(40) {
		v136 = v193
		goto L39
	} else {
		goto L51
	}
L43:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v114)), 0, 1))))
	if v166 != v177 {
		goto L42
	} else {
		goto L45
	}
L44:
	;
	if v182 != 0 {
		goto L42
	} else {
		goto L50
	}
L45:
	;
	v180 = v156 + int32(1)
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+(v149+int32(1)))), 0, 1))))
	if v182 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v156+(v114+(v74-l1)) < v31 {
		v156 = v180
		v166 = v182
		goto L43
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	goto L44
L49:
	;
	goto L48
L50:
	;
	v203 = v114 + v180
	v206 = v136
	goto L37
L51:
	;
	goto L40
L52:
	;
	if v417 != v255 {
		goto L79
	} else {
		goto L80
	}
L53:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 1))))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v288)), 0, 1))))
	if v290 != int32(255) {
		v393 = v290
		v400 = v284
		v402 = v256
		goto L62
	} else {
		goto L63
	}
L54:
	;
	v269 = int32(0)
	if v53 <= v269 {
		v417 = v269
		v424 = v85
		v426 = v256
		v429 = v90
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	if v90 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	if v90 != 0 {
		v417 = v269
		v424 = v85
		v426 = v256
		v429 = v90
		goto L52
	} else {
		goto L58
	}
L58:
	;
	v284 = l3
	v285 = int32(1)
	v286 = int32(5)
	v287 = int32(13779216)
	goto L53
L59:
	;
	v284 = v85
	v285 = int32(0)
	v286 = int32(4)
	v287 = int32(13778960)
	goto L53
L60:
	;
	goto L61
L61:
	;
	v284 = v85
	v285 = int32(1)
	v286 = int32(5)
	v287 = int32(13779216)
	goto L53
L62:
	;
	v417 = v393 & int32(255)
	v424 = v400 + int32(1)
	v426 = v402
	v429 = v285
	goto L52
L63:
	;
	if v53 <= v284-l3 {
		v374 = v284
		v376 = v256
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376<<(uint(int32(3))%32)|v286)), 13779472, 1))))
	v393 = v392
	v400 = v374 - int32(1)
	v402 = v376
	goto L62
L65:
	;
	v306 = int32(0)
	goto L66
L66:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306<<(uint(int32(3))%32))), 13779472, 4)))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	if v320 == int32(0) {
		v374 = v284
		v376 = v306
		goto L64
	} else {
		goto L68
	}
L67:
	;
	v393 = int32(255)
	v400 = v284
	v402 = v363
	goto L62
L68:
	;
	v326 = int32(0)
	v336 = v320
	goto L70
L69:
	;
	v363 = v306 + int32(1)
	if v363 != int32(40) {
		v306 = v363
		goto L66
	} else {
		goto L78
	}
L70:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v284)), 0, 1))))
	if v336 != v347 {
		goto L69
	} else {
		goto L72
	}
L71:
	;
	if v352 != 0 {
		goto L69
	} else {
		goto L77
	}
L72:
	;
	v350 = v326 + int32(1)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+(v319+int32(1)))), 0, 1))))
	if v352 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	if v326+(v284+(v74-l3)) < v53 {
		v326 = v350
		v336 = v352
		goto L70
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	goto L71
L76:
	;
	goto L75
L77:
	;
	v374 = v284 + v350
	v376 = v306
	goto L64
L78:
	;
	goto L67
L79:
	;
	v444 = v417
	goto L22
L80:
	;
	goto L81
L81:
	;
	if v255 != 0 {
		v84 = v253
		v85 = v424
		v87 = v426
		v89 = v258
		v90 = v429
		goto L23
	} else {
		goto L83
	}
L83:
	;
	goto L24
}
