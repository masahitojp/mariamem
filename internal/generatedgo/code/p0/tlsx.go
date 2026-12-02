package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_KeyShare_Establish(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 1))) = uint8(v3)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	v19 = v7 + int32(11)
	v26 = int32(-173)
	if l0 == v3 {
		v241 = v26
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v7 + int32(16)
	return v266
L2:
	;
	if v241 != 0 {
		v266 = v241
		goto L1
	} else {
		goto L61
	}
L3:
	;
	goto L2
L4:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v29&int32(3) != 0 {
		v241 = v26
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v32 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v32)
	if v15 == v32 {
		v230 = v3
		goto L6
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(12))), 0, 4))) = v230
	v235 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v235)
	v241 = int32(0)
	goto L3
L7:
	;
	v38 = v15
	goto L8
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v48 != int32(51) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 1))))
	if v53 == int32(1) {
		v241 = int32(-310)
		goto L3
	} else {
		goto L14
	}
L10:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
	if v51 != 0 {
		v38 = v51
		goto L8
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	v230 = v3
	goto L6
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v56 == int32(0) {
		v230 = v3
		goto L6
	} else {
		goto L15
	}
L15:
	;
	v69 = v56
	v70 = v3
	v71 = int32(10)
	goto L16
L16:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v74 == int32(0) {
		v217 = v70
		v218 = v71
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v230 = v217
	goto L6
L18:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 36, 4)))
	if v221 != 0 {
		v69 = v221
		v70 = v217
		v71 = v218
		goto L16
	} else {
		goto L60
	}
L19:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 2))))
	v80 = v15
	goto L21
L20:
	;
	v128 = v116
	goto L30
L21:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v90 == int32(10) {
		v116 = v80
		goto L20
	} else {
		goto L23
	}
L22:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 344, 4)))
	if v95 == int32(0) {
		v217 = v70
		v218 = v71
		goto L18
	} else {
		goto L25
	}
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
	if v93 != 0 {
		v80 = v93
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	v100 = v95
	goto L26
L26:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	if v110 == int32(10) {
		v116 = v100
		goto L20
	} else {
		goto L28
	}
L27:
	;
	v217 = v70
	v218 = v71
	goto L18
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	if v113 != 0 {
		v100 = v113
		goto L26
	} else {
		goto L29
	}
L29:
	;
	goto L27
L30:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	if v138 == int32(0) {
		v217 = v70
		v218 = v71
		goto L18
	} else {
		goto L32
	}
L31:
	;
	if v77&int32(65280) != int32(256) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v141 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))))
	if v141 != v77 {
		v128 = v138
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	if base.Ui32(int32(41)) < base.Ui32(v77) {
		v217 = v70
		v218 = v71
		goto L18
	} else {
		goto L37
	}
L35:
	;
	v151 = v77
	goto L36
L36:
	;
	if v151 != int32(256) {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v149 = F_wolfSSL_curve_is_disabled(m, l0, v77)
	mBase = m.M
	if v149 != 0 {
		v217 = v70
		v218 = v71
		goto L18
	} else {
		goto L38
	}
L38:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 2))))
	v151 = v150
	goto L36
L39:
	;
	if int32(1)<<(uint(v151)%32)&int32(60817408) != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v163 = int32(1)
	goto L41
L41:
	;
	if v163 == int32(0) {
		v217 = v70
		v218 = v71
		goto L18
	} else {
		goto L45
	}
L42:
	;
	v161 = base.B2i32(base.Ui32(v151) <= base.Ui32(int32(25)))
	goto L44
L43:
	;
	v161 = int32(0)
	goto L44
L44:
	;
	v163 = v161
	goto L41
L45:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v166 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v206 = base.B2i32(v194 != int32(-1)) & base.B2i32(v194 < v71)
	if v206 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v194 = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v173 = l0 + int32(928)
	v174 = int32(0)
	goto L50
L50:
	;
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 2))))
	if v151 == v183 {
		v194 = v174
		goto L46
	} else {
		goto L52
	}
L51:
	;
	v194 = int32(-1)
	goto L46
L52:
	;
	v188 = v174 + int32(1)
	if v166 != v188 {
		v173 = v173 + int32(2)
		v174 = v188
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v207 = v194
	goto L56
L55:
	;
	v207 = v71
	goto L56
L56:
	;
	if v206 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v208 = v69
	goto L59
L58:
	;
	v208 = v70
	goto L59
L59:
	;
	v217 = v208
	v218 = v207
	goto L18
L60:
	;
	goto L17
L61:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 1))))
	if v250 == int32(0) {
		v266 = v241
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
	if v253 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	v260 = F_TLSX_KeyShare_SetSupported(m, l0, l0+int32(4496))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L65
L65:
	;
	v264 = F_TLSX_KeyShare_Setup(m, l0, v253)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L66
	} else {
		goto L68
	}
L66:
	;
	return int32(0)
L67:
	;
	v266 = v260
	goto L1
L68:
	;
	v266 = v264
	goto L1
}
func F_TLSX_KeyShare_Parse_ClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v346 int32
	_ = v346
	v18 = m.G0
	v20 = v18 - int32(48)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v20 + int32(48)
	return v346
L2:
	;
	v126 = int32(-328)
	if base.Ui32(l2) < base.Ui32(int32(2)) {
		v346 = v126
		goto L1
	} else {
		goto L20
	}
L3:
	;
	v29 = v24
	goto L6
L4:
	;
	goto L5
L5:
	;
	v64 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v42 == int32(51) {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if v45 != 0 {
		v29 = v45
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
	if v64 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v346 = int32(-125)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v71 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4))) = v71
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 12, 1))) = uint8(v71)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8))) = int64(51)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4))) = v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v64
	v84 = v64
	goto L15
L15:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4)))
	if v97 == int32(0) {
		goto L2
	} else {
		goto L17
	}
L16:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 16, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v97, v97)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v100 != int32(51) {
		v84 = v97
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	goto L2
L20:
	;
	if base.Ui32(int32(65531)) < base.Ui32(l2) {
		v346 = v126
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(1))), 0, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if l2-int32(2) != v135|v136<<(uint(int32(8))%32) {
		v346 = v126
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v141 = int32(2)
	if l2 != v141 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v148 = v141
	goto L26
L24:
	;
	goto L25
L25:
	;
	v346 = int32(0)
	goto L1
L26:
	;
	v161 = l1 + v148
	v163 = v20 + int32(16)
	v165 = v20 + int32(12)
	v166 = int32(-328)
	v169 = (l2 - v148) & int32(65535)
	if base.Ui32(v169) < base.Ui32(int32(4)) {
		v291 = v166
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L25
L28:
	;
	if v318 < int32(0) {
		v346 = v318
		goto L1
	} else {
		goto L56
	}
L29:
	;
	v318 = v291
	goto L28
L30:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 2, 2))))
	v173 = int32(8)
	v177 = v172<<(uint(v173)%32) | int32(base.Ui32(v172)>>(uint(v173)%32))
	v179 = v177 & int32(65535)
	if v179 == int32(0) {
		v291 = v166
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32(v169-int32(4)) < base.Ui32(v179) {
		v291 = v166
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v185 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
	v186 = int32(8)
	v190 = v185<<(uint(v186)%32) | int32(base.Ui32(v185)>>(uint(v186)%32))
	if v163 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v191 = int32(-421)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	if int32(11) < v192 {
		v291 = v191
		goto L29
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v265 = F_wolfSSL_Malloc(m, v179)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L10
	} else {
		goto L45
	}
L36:
	;
	if v192 <= int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v240 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+v232<<(uint(v240)%32))), 0, 2))) = uint16(v190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = v232 + v240
	goto L35
L38:
	;
	v232 = int32(0)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v205 = v163
	v211 = v192
	goto L41
L41:
	;
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 2))))
	if v217 == v190&int32(65535) {
		v291 = v191
		goto L29
	} else {
		goto L43
	}
L42:
	;
	v232 = v192
	goto L37
L43:
	;
	v222 = v211 - int32(1)
	if v222 != 0 {
		v205 = v205 + int32(2)
		v211 = v222
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	if v265 == int32(0) {
		v318 = int32(-125)
		goto L28
	} else {
		goto L46
	}
L46:
	;
	v270 = v161 + int32(4)
	if v179 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	base.MemoryCopy(m, v265, v270, v179)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v272 = int32(65535)
	v277 = F_TLSX_KeyShare_Use(m, l0, v190&v272, v177&v272, v265, int32(0), l3)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L10
	} else {
		goto L50
	}
L50:
	;
	if v277 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if v265 == v270 {
		v291 = v277
		goto L29
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v291 = v179 + int32(4)
	goto L29
L54:
	;
	F_wolfSSL_Free(m, v265)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L10
	} else {
		goto L55
	}
L55:
	;
	v318 = v277
	goto L28
L56:
	;
	v321 = v148 + v318
	if v321 < l2 {
		v148 = v321
		goto L26
	} else {
		goto L57
	}
L57:
	;
	goto L27
}
func F_TLSX_KeyShare_Use(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v201 int32
	_ = v201
	v2 = l1
	v11, v11__h = 0x0, 0x0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v201
L2:
	;
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 1))) = uint8(v109)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 4, 4)))
	if v111 != 0 {
		goto L25
	} else {
		goto L26
	}
L3:
	;
	v19 = v12
	goto L6
L4:
	;
	goto L5
L5:
	;
	v39 = int32(-125)
	v41 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v24 == int32(51) {
		v104 = v19
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v27 != 0 {
		v19 = v27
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
	if v41 == int32(0) {
		v201 = v39
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 1))) = uint8(v47)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = int64(51)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v41
	v63 = v41
	goto L14
L13:
	;
	if v80 == int32(0) {
		v201 = v39
		goto L1
	} else {
		goto L19
	}
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	if v67 == int32(0) {
		v80 = v41
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v67, v41)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L10
	} else {
		goto L18
	}
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v70 != int32(51) {
		v63 = v67
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v80 = v79
	goto L13
L19:
	;
	v89 = v80
	goto L20
L20:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if v94 == int32(51) {
		v104 = v89
		goto L2
	} else {
		goto L22
	}
L21:
	;
	v201 = v39
	goto L1
L22:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v97 != 0 {
		v89 = v97
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	if l3 != 0 {
		goto L40
	} else {
		goto L41
	}
L25:
	;
	v119 = v111
	goto L28
L26:
	;
	goto L27
L27:
	;
	v138 = F_wolfSSL_Malloc(m, int32(40))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L10
	} else {
		goto L32
	}
L28:
	;
	v123 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 2))))
	if v123 == v2 {
		v176 = v119
		goto L24
	} else {
		goto L30
	}
L29:
	;
	goto L27
L30:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 36, 4)))
	if v125 != 0 {
		v119 = v125
		goto L28
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	if v138 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	return int32(-125)
L34:
	;
	goto L35
L35:
	;
	v146, v146__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v138, int32(0), v146, v146__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v138, int32(16), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))) = uint16(v2)
	v160 = v104 + int32(4)
	goto L36
L36:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	if v165 != 0 {
		v160 = v165 + int32(36)
		goto L36
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v138
	v176 = v138
	goto L24
L38:
	;
	goto L37
L39:
	;
	v189 = int32(0)
	if l4 == v189 {
		v201 = v189
		goto L1
	} else {
		goto L49
	}
L40:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	if v180 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v185 = F_TLSX_KeyShare_GenKey(m, l0, v176)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L10
	} else {
		goto L47
	}
L43:
	;
	F_wolfSSL_Free(m, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L10
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4))) = l3
	goto L39
L46:
	;
	goto L45
L47:
	;
	if v185 != 0 {
		v201 = v185
		goto L1
	} else {
		goto L48
	}
L48:
	;
	goto L39
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v176
	v201 = v189
	goto L1
}
func F_TLSX_SupportedVersions_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v246 int32
	_ = v246
	v8 = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if l3 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v246
L2:
	;
	v246 = int32(0)
	goto L1
L3:
	;
	v15 = int32(-328)
	if base.Ui32(l2) < base.Ui32(int32(3)) {
		v246 = v15
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	if l3&int32(251) != int32(2) {
		goto L64
	} else {
		goto L65
	}
L6:
	;
	if base.Ui32(int32(255)) < base.Ui32(l2) {
		v246 = v15
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if l2&int32(1) == int32(0) {
		v246 = v15
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v24+int32(1) != l2 {
		v246 = v15
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v24 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))) = uint8(v121)
	v144 = int32(0)
	if base.Ui32(v121&int32(255)) < base.Ui32(int32(4)) {
		v246 = v144
		goto L1
	} else {
		goto L50
	}
L11:
	;
	if v12&int32(16384) != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L13
L13:
	;
	v137 = F_SendAlert(m, l0, int32(2), int32(70))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L48
	} else {
		goto L49
	}
L14:
	;
	if v123 != 0 {
		goto L10
	} else {
		goto L47
	}
L15:
	;
	v34 = int32(0)
	v39 = v8
	v41 = v8
	goto L18
L16:
	;
	goto L17
L17:
	;
	v76 = int32(0)
	v81 = v8
	v83 = v8
	goto L32
L18:
	;
	v42 = l1 + v34
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(1))), 0, 1))))
	if v45 == int32(127) {
		v67 = v39
		v68 = v41
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v121 = v67
	v123 = v68
	goto L14
L20:
	;
	v70 = v34 + int32(2)
	if base.Ui32(v70) < base.Ui32(v24) {
		v34 = v70
		v39 = v67
		v41 = v68
		goto L18
	} else {
		goto L31
	}
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v45 != v50 {
		v67 = v39
		v68 = v41
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(2))), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v55) < base.Ui32(v54) {
		v67 = v39
		v68 = v41
		goto L20
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v54) < base.Ui32(v55) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if base.Ui32(v54) < base.Ui32(v58) {
		v67 = v39
		v68 = v41
		goto L20
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v61 = v39 & int32(255)
	if base.Ui32(v61) < base.Ui32(v54) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L26
L28:
	;
	v63 = v54
	goto L30
L29:
	;
	v63 = v61
	goto L30
L30:
	;
	v67 = v63
	v68 = int32(1)
	goto L20
L31:
	;
	goto L19
L32:
	;
	v84 = l1 + v76
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(1))), 0, 1))))
	if v87 == int32(127) {
		v108 = v81
		v109 = v83
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v121 = v108
	v123 = v109
	goto L14
L34:
	;
	v111 = v76 + int32(2)
	if base.Ui32(v111) < base.Ui32(v24) {
		v76 = v111
		v81 = v108
		v83 = v109
		goto L32
	} else {
		goto L46
	}
L35:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if v87 != v92 {
		v108 = v81
		v109 = v83
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(2))), 0, 1))))
	v98 = v81 & int32(255)
	if base.Ui32(v98) < base.Ui32(v96) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v100 = v96
	goto L39
L38:
	;
	v100 = v98
	goto L39
L39:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v102 = base.B2i32(v96 == v101)
	if v96 == v101 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v103 = v100
	goto L42
L41:
	;
	v103 = v81
	goto L42
L42:
	;
	if v96 == v101 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v105 = int32(1)
	goto L45
L44:
	;
	v105 = v83
	goto L45
L45:
	;
	v108 = v103
	v109 = v105
	goto L34
L46:
	;
	goto L33
L47:
	;
	goto L13
L48:
	;
	return int32(0)
L49:
	;
	return int32(-326)
L50:
	;
	if l5 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v149 | int32(2097152)
	goto L53
L52:
	;
	goto L53
L53:
	;
	if l6 == int32(0) {
		v246 = v144
		goto L1
	} else {
		goto L54
	}
L54:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	if v155 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v157 = v155
	goto L58
L56:
	;
	goto L57
L57:
	;
	v183 = F_TLSX_Push(m, l6, int32(43), l0, l0)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L48
	} else {
		goto L62
	}
L58:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v167 == int32(43) {
		v246 = v144
		goto L1
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 4)))
	if v170 != 0 {
		v157 = v170
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	if v183 != 0 {
		v246 = v183
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 1))) = uint8(v186)
	goto L2
L64:
	;
	return int32(-394)
L65:
	;
	goto L66
L66:
	;
	if l2 != int32(2) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	return int32(-328)
L68:
	;
	goto L69
L69:
	;
	v198 = int32(-326)
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	if v199 != v202 {
		v246 = v198
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if base.Ui32(v204) < base.Ui32(int32(4)) {
		v246 = v198
		goto L1
	} else {
		goto L71
	}
L71:
	;
	if v12&int32(16384) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v218 = v204 & int32(255)
	if base.Ui32(v216) < base.Ui32(v218) {
		v246 = v198
		goto L1
	} else {
		goto L75
	}
L73:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v211 != int32(3) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))) = uint8(v214)
	goto L72
L75:
	;
	if base.Ui32(v216) <= base.Ui32(v218) {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v221&int32(64) == int32(0) {
		v246 = v198
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if base.Ui32(v204&int32(255)) < base.Ui32(v226) {
		v246 = v198
		goto L1
	} else {
		goto L78
	}
L78:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))) = uint8(v204)
	goto L2
}
