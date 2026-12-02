package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v22 = int32(24)
	v24 = int32(65280)
	v26 = int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v39 = base.B2i32(v37 == int32(-1794895138))
	if v37 == int32(-1794895138) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	if v335 != 0 {
		goto L67
	} else {
		goto L68
	}
L5:
	;
	v335 = int32(0)
	goto L4
L6:
	;
	v40 = v21
	goto L8
L7:
	;
	v40 = v21<<(uint(v22)%32) | v21&v24<<(uint(v26)%32) | (int32(base.Ui32(v21)>>(uint(v26)%32))&v24 | int32(base.Ui32(v21)>>(uint(v22)%32)))
	goto L8
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(int32(base.Ui32(v41)>>(uint(int32(2))%32))) <= base.Ui32(v40) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v46 = int32(24)
	v48 = int32(65280)
	v50 = int32(8)
	if v37 == int32(-1794895138) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v61 = v45
	goto L12
L11:
	;
	v61 = v45<<(uint(v46)%32) | v45&v48<<(uint(v50)%32) | (int32(base.Ui32(v45)>>(uint(v50)%32))&v48 | int32(base.Ui32(v45)>>(uint(v46)%32)))
	goto L12
L12:
	;
	v64 = v41 - v40<<(uint(int32(2))%32)
	if base.Ui32(v64) <= base.Ui32(v61) {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	v67 = int32(24)
	v69 = int32(65280)
	v71 = int32(8)
	if v37 == int32(-1794895138) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v82 = v66
	goto L16
L15:
	;
	v82 = v66<<(uint(v67)%32) | v66&v69<<(uint(v71)%32) | (int32(base.Ui32(v66)>>(uint(v71)%32))&v69 | int32(base.Ui32(v66)>>(uint(v67)%32)))
	goto L16
L16:
	;
	if base.Ui32(v64) <= base.Ui32(v82) {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if (v61|v82)&int32(3) != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v89 = v20 + v61&int32(-4)
	v91 = v40 & int32(-2)
	v94 = v89 + v91<<(uint(int32(2))%32)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(4))), 0, 4)))
	v98 = int32(24)
	v100 = int32(65280)
	v102 = int32(8)
	v114 = base.B2i32(v37 == int32(-1794895138))
	if v37 == int32(-1794895138) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v115 = v97
	goto L21
L20:
	;
	v115 = v97<<(uint(v98)%32) | v97&v100<<(uint(v102)%32) | (int32(base.Ui32(v97)>>(uint(v102)%32))&v100 | int32(base.Ui32(v97)>>(uint(v98)%32)))
	goto L21
L21:
	;
	if base.Ui32(v41) <= base.Ui32(v115) {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v118 = int32(24)
	v120 = int32(65280)
	v122 = int32(8)
	if v37 == int32(-1794895138) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v133 = v117
	goto L25
L24:
	;
	v133 = v117<<(uint(v118)%32) | v117&v120<<(uint(v122)%32) | (int32(base.Ui32(v117)>>(uint(v122)%32))&v120 | int32(base.Ui32(v117)>>(uint(v118)%32)))
	goto L25
L25:
	;
	if base.Ui32(v41-v115) <= base.Ui32(v133) {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	v139 = base.B2i32(v37 == int32(-1794895138))
	v141 = int32(base.Ui32(v40) >> (uint(int32(1)) % 32))
	v144 = v133
	v145 = v40
	v147 = v115
	v148 = v141
	v150 = v141
	v151 = int32(0)
	v154 = v91
	goto L27
L27:
	;
	v160 = v20 + v147
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+v160)), 0, 1))))
	if v162 != 0 {
		v335 = int32(0)
		goto L4
	} else {
		goto L29
	}
L28:
	;
	goto L5
L29:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v166 == int32(0) {
		v189 = v165
		v190 = v166
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v191 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v191 = v190 - v189
	goto L30
L32:
	;
	if v165 != v166 {
		v189 = v165
		v190 = v166
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v170 = int32(1)
	v174 = l0 + v170
	v175 = v160 + v170
	goto L34
L34:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	if v179 == int32(0) {
		v189 = v178
		v190 = v179
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v189 = v178
	v190 = v179
	goto L31
L36:
	;
	v182 = int32(1)
	if v178 == v179 {
		v174 = v174 + v182
		v175 = v175 + v182
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v195 = int32(2)
	v200 = v20 + int32(base.Ui32(v82)>>(uint(int32(2))%32))<<(uint(v195)%32) + v154<<(uint(v195)%32)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(4))), 0, 4)))
	v204 = int32(24)
	v206 = int32(65280)
	v208 = int32(8)
	v220 = base.B2i32(v37 == int32(-1794895138))
	if v37 == int32(-1794895138) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	if v145 == int32(1) {
		v335 = int32(0)
		goto L4
	} else {
		goto L52
	}
L41:
	;
	v221 = v203
	goto L43
L42:
	;
	v221 = v203<<(uint(v204)%32) | v203&v206<<(uint(v208)%32) | (int32(base.Ui32(v203)>>(uint(v208)%32))&v206 | int32(base.Ui32(v203)>>(uint(v204)%32)))
	goto L43
L43:
	;
	if base.Ui32(v41) <= base.Ui32(v221) {
		v335 = int32(0)
		goto L4
	} else {
		goto L44
	}
L44:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v224 = int32(24)
	v226 = int32(65280)
	v228 = int32(8)
	if v37 == int32(-1794895138) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v239 = v223
	goto L47
L46:
	;
	v239 = v223<<(uint(v224)%32) | v223&v226<<(uint(v228)%32) | (int32(base.Ui32(v223)>>(uint(v228)%32))&v226 | int32(base.Ui32(v223)>>(uint(v224)%32)))
	goto L47
L47:
	;
	if base.Ui32(v41-v221) <= base.Ui32(v239) {
		goto L5
	} else {
		goto L48
	}
L48:
	;
	v243 = v221 + v20
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v243)), 0, 1))))
	if v245 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v246 = int32(0)
	goto L51
L50:
	;
	v246 = v243
	goto L51
L51:
	;
	v335 = v246
	goto L4
L52:
	;
	v251 = base.B2i32(v191 < int32(0))
	if v191 < int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v252 = v151
	goto L55
L54:
	;
	v252 = v148
	goto L55
L55:
	;
	if v191 < int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v254 = v150
	goto L58
L57:
	;
	v254 = v145 - v150
	goto L58
L58:
	;
	v256 = int32(base.Ui32(v254) >> (uint(int32(1)) % 32))
	v257 = v252 + v256
	v260 = v89 + v257<<(uint(int32(3))%32)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(4))), 0, 4)))
	v264 = int32(24)
	v266 = int32(65280)
	v268 = int32(8)
	if v37 == int32(-1794895138) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v279 = v263
	goto L61
L60:
	;
	v279 = v263<<(uint(v264)%32) | v263&v266<<(uint(v268)%32) | (int32(base.Ui32(v263)>>(uint(v268)%32))&v266 | int32(base.Ui32(v263)>>(uint(v264)%32)))
	goto L61
L61:
	;
	if base.Ui32(v41) <= base.Ui32(v279) {
		goto L5
	} else {
		goto L62
	}
L62:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v284 = int32(24)
	v286 = int32(65280)
	v288 = int32(8)
	if v37 == int32(-1794895138) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v299 = v283
	goto L65
L64:
	;
	v299 = v283<<(uint(v284)%32) | v283&v286<<(uint(v288)%32) | (int32(base.Ui32(v283)>>(uint(v288)%32))&v286 | int32(base.Ui32(v283)>>(uint(v284)%32)))
	goto L65
L65:
	;
	if base.Ui32(v299) < base.Ui32(v41-v279) {
		v144 = v299
		v145 = v254
		v147 = v279
		v148 = v257
		v150 = v256
		v151 = v252
		v154 = v257 << (uint(int32(1)) % 32)
		goto L27
	} else {
		goto L66
	}
L66:
	;
	goto L28
L67:
	;
	v336 = v335
	goto L69
L68:
	;
	v336 = l0
	goto L69
L69:
	;
	return v336
}
func F_log10(m *base.Module, l0 float64) float64 {
	var v12 int64
	_ = v12
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v42 int64
	_ = v42
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 float64
	_ = v55
	var v57 float64
	_ = v57
	var v70 float64
	_ = v70
	var v73 float64
	_ = v73
	var v78 float64
	_ = v78
	var v79 float64
	_ = v79
	var v80 float64
	_ = v80
	var v81 float64
	_ = v81
	var v86 float64
	_ = v86
	var v87 float64
	_ = v87
	var v88 float64
	_ = v88
	var v113 float64
	_ = v113
	var v125 float64
	_ = v125
	v12 = base.I64_reinterpret_f64(l0)
	if v12 <= int64(4503599627370495) {
		if base.F64_eq(l0, float64(0)) != 0 {
			return base.F64_div(float64(-1), base.F64_mul(l0, l0))
		} else {
			if int64(0) <= v12 {
				v42 = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
				v46 = v42
				v47 = int32(-1077)
				v49 = base.I32_wrap_i64(int64(base.Ui64(v42) >> (uint(int64(32)) % 64)))
				v51 = v49 + int32(614242)
				v55 = base.F64_convert_i32_s(int32(base.Ui32(v51)>>(uint(int32(20))%32)) + v47)
				v57 = base.F64_mul(v55, float64(0.30102999566361177))
				v70 = base.F64_add(base.F64_reinterpret_i64(v46&int64(4294967295)|base.I64_extend_i32_u(v51&int32(1048575)+int32(1072079006))<<(uint(int64(32))%64)), float64(-1))
				v73 = base.F64_mul(v70, base.F64_mul(v70, float64(0.5)))
				v78 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(v70, v73)) & int64(-4294967296))
				v79 = float64(0.4342944818781689)
				v80 = base.F64_mul(v78, v79)
				v81 = base.F64_add(v57, v80)
				v86 = base.F64_div(v70, base.F64_add(v70, float64(2)))
				v87 = base.F64_mul(v86, v86)
				v88 = base.F64_mul(v87, v87)
				v113 = base.F64_add(base.F64_mul(v86, base.F64_add(v73, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(v87, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(v70, v78), v73))
				v125 = base.F64_add(v81, base.F64_add(base.F64_add(v80, base.F64_sub(v57, v81)), base.F64_add(base.F64_mul(v113, v79), base.F64_add(base.F64_mul(v55, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(v113, v78), float64(2.5082946711645275e-11))))))
				return v125
			} else {
				return base.F64_div(base.F64_sub(l0, l0), float64(0))
			}
		}
	} else {
		if base.Ui64(int64(9218868437227405311)) < base.Ui64(v12) {
			v125 = l0
			return v125
		} else {
			v29 = int32(-1023)
			v31 = int64(base.Ui64(v12) >> (uint(int64(32)) % 64))
			if v31 != int64(1072693248) {
				v46 = v12
				v47 = v29
				v49 = base.I32_wrap_i64(v31)
				v51 = v49 + int32(614242)
				v55 = base.F64_convert_i32_s(int32(base.Ui32(v51)>>(uint(int32(20))%32)) + v47)
				v57 = base.F64_mul(v55, float64(0.30102999566361177))
				v70 = base.F64_add(base.F64_reinterpret_i64(v46&int64(4294967295)|base.I64_extend_i32_u(v51&int32(1048575)+int32(1072079006))<<(uint(int64(32))%64)), float64(-1))
				v73 = base.F64_mul(v70, base.F64_mul(v70, float64(0.5)))
				v78 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(v70, v73)) & int64(-4294967296))
				v79 = float64(0.4342944818781689)
				v80 = base.F64_mul(v78, v79)
				v81 = base.F64_add(v57, v80)
				v86 = base.F64_div(v70, base.F64_add(v70, float64(2)))
				v87 = base.F64_mul(v86, v86)
				v88 = base.F64_mul(v87, v87)
				v113 = base.F64_add(base.F64_mul(v86, base.F64_add(v73, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(v87, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(v70, v78), v73))
				v125 = base.F64_add(v81, base.F64_add(base.F64_add(v80, base.F64_sub(v57, v81)), base.F64_add(base.F64_mul(v113, v79), base.F64_add(base.F64_mul(v55, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(v113, v78), float64(2.5082946711645275e-11))))))
				return v125
			} else {
				if base.I32_wrap_i64(v12) != 0 {
					v46 = v12
					v47 = v29
					v49 = int32(1072693248)
					v51 = v49 + int32(614242)
					v55 = base.F64_convert_i32_s(int32(base.Ui32(v51)>>(uint(int32(20))%32)) + v47)
					v57 = base.F64_mul(v55, float64(0.30102999566361177))
					v70 = base.F64_add(base.F64_reinterpret_i64(v46&int64(4294967295)|base.I64_extend_i32_u(v51&int32(1048575)+int32(1072079006))<<(uint(int64(32))%64)), float64(-1))
					v73 = base.F64_mul(v70, base.F64_mul(v70, float64(0.5)))
					v78 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(v70, v73)) & int64(-4294967296))
					v79 = float64(0.4342944818781689)
					v80 = base.F64_mul(v78, v79)
					v81 = base.F64_add(v57, v80)
					v86 = base.F64_div(v70, base.F64_add(v70, float64(2)))
					v87 = base.F64_mul(v86, v86)
					v88 = base.F64_mul(v87, v87)
					v113 = base.F64_add(base.F64_mul(v86, base.F64_add(v73, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(v87, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, base.F64_add(base.F64_mul(v88, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(v70, v78), v73))
					v125 = base.F64_add(v81, base.F64_add(base.F64_add(v80, base.F64_sub(v57, v81)), base.F64_add(base.F64_mul(v113, v79), base.F64_add(base.F64_mul(v55, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(v113, v78), float64(2.5082946711645275e-11))))))
					return v125
				} else {
					return float64(0)
				}
			}
		}
	}
}
