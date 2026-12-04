package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Table_map_log_event15write_data_bodyEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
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
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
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
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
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
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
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
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v313 int32
	_ = v313
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 31, 1))) = uint8(v15)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 30, 1))) = uint8(v17)
	v20 = v13 + int32(20)
	v21 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4))))
	if base.Ui64(v21) <= base.Ui64(int64(250)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v51 = v13 + int32(10)
	v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1164, 4))))
	if base.Ui64(v52) <= base.Ui64(int64(250)) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v21)
	v49 = v13 + int32(21)
	goto L1
L3:
	;
	goto L4
L4:
	;
	if base.Ui64(v21) <= base.Ui64(int64(65535)) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 2))) = uint16(v21)
	v30 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v30)
	v49 = v13 + int32(23)
	goto L1
L6:
	;
	goto L7
L7:
	;
	if base.Ui64(v21) <= base.Ui64(int64(16777215)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 2))) = uint16(v21)
	v37 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v37)
	v40 = int64(base.Ui64(v21) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v40)
	v49 = v13 + int32(24)
	goto L1
L9:
	;
	goto L10
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 8))) = v21
	v45 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v45)
	v49 = v13 + int32(29)
	goto L1
L11:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v81 != 0 {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v52)
	v80 = v13 + int32(11)
	goto L11
L13:
	;
	goto L14
L14:
	;
	if base.Ui64(v52) <= base.Ui64(int64(65535)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 2))) = uint16(v52)
	v61 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v61)
	v80 = v13 + int32(13)
	goto L11
L16:
	;
	goto L17
L17:
	;
	if base.Ui64(v52) <= base.Ui64(int64(16777215)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 2))) = uint16(v52)
	v68 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v68)
	v71 = int64(base.Ui64(v52) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 3, 1))) = uint8(v71)
	v80 = v13 + int32(14)
	goto L11
L19:
	;
	goto L20
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1, 8))) = v52
	v76 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))) = uint8(v76)
	v80 = v13 + int32(19)
	goto L11
L21:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v86 = F_crc32_z(m, v82, v13+int32(31), int32(1))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v86
	goto L23
L22:
	;
	goto L23
L23:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v90 = int32(1)
	v92 = l1 + v89>>(uint(v90)%32)
	if v89&v90 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	v254 = int32(base.Ui32(v250+int32(7)) >> (uint(int32(3)) % 32))
	if v254 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v88)), 0, 4)))
	v101 = v100
	goto L27
L26:
	;
	v101 = v88
	goto L27
L27:
	;
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32) int32)(m, v92, v13+int32(31), v90)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	if v102 != 0 {
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 4)))
	v108 = v106 + int32(1)
	if v108 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v110 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v131 != 0 {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v112 = F_crc32_z(m, v111, v109, v108)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v112
	goto L36
L35:
	;
	goto L36
L36:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v116 = int32(1)
	v118 = l1 + v115>>(uint(v116)%32)
	if v115&v116 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v114)), 0, 4)))
	v124 = v123
	goto L39
L38:
	;
	v124 = v114
	goto L39
L39:
	;
	v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v118, v109, v108)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L28
	} else {
		goto L40
	}
L40:
	;
	if v125 != 0 {
		goto L24
	} else {
		goto L41
	}
L41:
	;
	goto L33
L42:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v136 = F_crc32_z(m, v132, v13+int32(30), int32(1))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v136
	goto L44
L43:
	;
	goto L44
L44:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v140 = int32(1)
	v142 = l1 + v139>>(uint(v140)%32)
	if v139&v140 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v138)), 0, 4)))
	v151 = v150
	goto L47
L46:
	;
	v151 = v138
	goto L47
L47:
	;
	v152 = m.T0[v151].(func(*base.Module, int32, int32, int32) int32)(m, v142, v13+int32(30), v140)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L28
	} else {
		goto L48
	}
L48:
	;
	if v152 != 0 {
		goto L24
	} else {
		goto L49
	}
L49:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1124, 4)))
	v156 = v154 + int32(1)
	if v156 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v158 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if v13+int32(20) != v49 {
		goto L61
	} else {
		goto L62
	}
L53:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v160 = F_crc32_z(m, v159, v157, v156)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v160
	goto L55
L54:
	;
	goto L55
L55:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v164 = int32(1)
	v166 = l1 + v163>>(uint(v164)%32)
	if v163&v164 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v162)), 0, 4)))
	v172 = v171
	goto L58
L57:
	;
	v172 = v162
	goto L58
L58:
	;
	v173 = m.T0[v172].(func(*base.Module, int32, int32, int32) int32)(m, v166, v157, v156)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L28
	} else {
		goto L59
	}
L59:
	;
	if v173 != 0 {
		goto L24
	} else {
		goto L60
	}
L60:
	;
	goto L52
L61:
	;
	v184 = v49 - (v13 + int32(20))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v185 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1128, 4)))
	if v210 != 0 {
		goto L72
	} else {
		goto L73
	}
L64:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v189 = F_crc32_z(m, v186, v13+int32(20), v184)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v189
	goto L66
L65:
	;
	goto L66
L66:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v193 = int32(1)
	v195 = l1 + v192>>(uint(v193)%32)
	if v192&v193 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+v191)), 0, 4)))
	v203 = v202
	goto L69
L68:
	;
	v203 = v191
	goto L69
L69:
	;
	v204 = m.T0[v203].(func(*base.Module, int32, int32, int32) int32)(m, v195, v13+int32(20), v184)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L28
	} else {
		goto L70
	}
L70:
	;
	if v204 != 0 {
		goto L24
	} else {
		goto L71
	}
L71:
	;
	goto L63
L72:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1132, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v212 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v234 = v13 + int32(10)
	v238 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v234, v80-v234)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L28
	} else {
		goto L83
	}
L75:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v214 = F_crc32_z(m, v213, v211, v210)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v214
	goto L77
L76:
	;
	goto L77
L77:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v218 = int32(1)
	v220 = l1 + v217>>(uint(v218)%32)
	if v217&v218 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223+v216)), 0, 4)))
	v226 = v225
	goto L80
L79:
	;
	v226 = v216
	goto L80
L80:
	;
	v227 = m.T0[v226].(func(*base.Module, int32, int32, int32) int32)(m, v220, v211, v210)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L28
	} else {
		goto L81
	}
L81:
	;
	if v227 != 0 {
		goto L24
	} else {
		goto L82
	}
L82:
	;
	goto L74
L83:
	;
	if v238 != 0 {
		goto L24
	} else {
		goto L84
	}
L84:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1164, 4)))
	v242 = F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m, l1, v240, v241)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L28
	} else {
		goto L85
	}
L85:
	;
	goto L24
L86:
	;
	m.G0 = v13 + int32(32)
	return v313
L87:
	;
	v282 = int32(0)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v283 == v282 {
		v313 = v282
		goto L86
	} else {
		goto L97
	}
L88:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1168, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v258 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v260 = F_crc32_z(m, v259, v257, v254)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v260
	goto L91
L90:
	;
	goto L91
L91:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v264 = int32(1)
	v266 = l1 + v263>>(uint(v264)%32)
	if v263&v264 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+v262)), 0, 4)))
	v272 = v271
	goto L94
L93:
	;
	v272 = v262
	goto L94
L94:
	;
	v273 = m.T0[v272].(func(*base.Module, int32, int32, int32) int32)(m, v266, v257, v254)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L28
	} else {
		goto L95
	}
L95:
	;
	if v273 == int32(0) {
		goto L87
	} else {
		goto L96
	}
L96:
	;
	v313 = int32(1)
	goto L86
L97:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	if v287 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v289 = F_crc32_z(m, v288, v286, v283)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v289
	goto L100
L99:
	;
	goto L100
L100:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v292 = int32(1)
	v294 = l1 + v291>>(uint(v292)%32)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v291&v292 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v295)), 0, 4)))
	v301 = v300
	goto L103
L102:
	;
	v301 = v295
	goto L103
L103:
	;
	v302 = m.T0[v301].(func(*base.Module, int32, int32, int32) int32)(m, v294, v286, v283)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L28
	} else {
		goto L104
	}
L104:
	;
	v313 = base.B2i32(v302 != int32(0))
	goto L86
}
func F__ZN19Table_map_log_event18init_charset_fieldEPFbP16Binlog_type_infoP5FieldENS_28Optional_metadata_field_typeES6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v222 int32
	_ = v222
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v384 int64
	_ = v384
	var v393 int32
	_ = v393
	var v400 int32
	_ = v400
	var v403 int64
	_ = v403
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int64
	_ = v453
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v472 int64
	_ = v472
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v491 int64
	_ = v491
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v526 int32
	_ = v526
	var v529 int64
	_ = v529
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v548 int64
	_ = v548
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v596 int64
	_ = v596
	var v605 int32
	_ = v605
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v665 int64
	_ = v665
	var v674 int32
	_ = v674
	var v681 int32
	_ = v681
	var v684 int64
	_ = v684
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v703 int64
	_ = v703
	var v712 int32
	_ = v712
	var v719 int32
	_ = v719
	var v722 int64
	_ = v722
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v756 int32
	_ = v756
	var v757 int64
	_ = v757
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v788 int32
	_ = v788
	var v789 int64
	_ = v789
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v808 int32
	_ = v808
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	v3 = l2
	v4 = l3
	v5 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(560)
	m.G0 = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 540, 8))) = int64(0)
	v21 = v16 + int32(540)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 536, 4))) = v21
	goto L2
L1:
	;
	v817 = v16 + int32(536)
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 540, 4)))
	if v818 != 0 {
		goto L239
	} else {
		goto L240
	}
L2:
	;
	v31 = v5
	v33 = v5
	goto L5
L4:
	;
	v788 = int32(m.ExcTag)
	v789 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v793 = v16 + int32(536)
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 540, 4)))
	if v794 != 0 {
		goto L234
	} else {
		goto L235
	}
L5:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 588, 4)))
	if base.Ui32(v38) <= base.Ui32(v31) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 536, 4)))
	if v21 == v260 {
		goto L87
	} else {
		goto L88
	}
L7:
	;
	goto L6
L8:
	;
	if v33 != 0 {
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 116, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v31<<(uint(int32(2))%32))), 0, 4)))
	v47 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v41, v46)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	v808 = int32(0)
	goto L1
L12:
	;
	if v47 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v31*int32(24))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 540, 4)))
	if v55 == int32(0) {
		v83 = v21
		v87 = v21
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v255 = v33
	goto L15
L15:
	;
	v31 = v31 + int32(1)
	v33 = v255
	goto L5
L16:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	v240 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = v239 + v240
	v255 = v33 + v240
	goto L15
L17:
	;
	v92 = F__Znwm(m, int32(24))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L4
	} else {
		goto L29
	}
L18:
	;
	v64 = v55
	goto L19
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
	if base.Ui32(v54) < base.Ui32(v71) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v83 = v64
	v87 = v64 + int32(4)
	goto L17
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v73 != 0 {
		v64 = v73
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v54) <= base.Ui32(v71) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v83 = v64
	v87 = v64
	goto L17
L25:
	;
	v232 = v64
	goto L16
L26:
	;
	goto L27
L27:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	if v75 != 0 {
		v64 = v75
		goto L19
	} else {
		goto L28
	}
L28:
	;
	goto L20
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4))) = v54
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v83
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v92
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 536, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v102 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 536, 4))) = v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v105 = v104
	goto L32
L31:
	;
	v105 = v92
	goto L32
L32:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 540, 4)))
	v110 = base.B2i32(v106 == v105)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 1))) = uint8(v110)
	if v106 == v105 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 544, 4))) = v222 + int32(1)
	v232 = v92
	goto L16
L34:
	;
	goto L33
L35:
	;
	v113 = v105
	goto L36
L36:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 4)))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 1))))
	if v118 != 0 {
		goto L34
	} else {
		goto L38
	}
L37:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v178 != v113 {
		goto L69
	} else {
		goto L70
	}
L38:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v120 == v117 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L37
L40:
	;
	if v106 != v119 {
		v113 = v119
		goto L36
	} else {
		goto L67
	}
L41:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v122 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L43
L43:
	;
	if v120 == int32(0) {
		goto L39
	} else {
		goto L65
	}
L44:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v132 == v113 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 1))))
	if v125 != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v126 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 1))) = uint8(v126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 1))) = uint8(base.B2i32(v106 == v119))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 1))) = uint8(v126)
	goto L40
L47:
	;
	v151 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 1))) = uint8(v151)
	v153 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 1))) = uint8(v153)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4))) = v156
	if v156 != 0 {
		goto L58
	} else {
		goto L59
	}
L48:
	;
	v149 = v117
	v150 = v119
	goto L47
L49:
	;
	goto L50
L50:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v135
	if v135 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 4))) = v117
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v139 = v138
	goto L53
L52:
	;
	v139 = v119
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	if v141 == v117 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v134
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v149 = v134
	v150 = v147
	goto L47
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = v134
	goto L54
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v134
	goto L54
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = v150
	goto L60
L59:
	;
	goto L60
L60:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	if v161 == v150 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 8, 4))) = v155
	goto L33
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4))) = v155
	goto L61
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v155
	goto L61
L65:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 1))))
	if v169 != 0 {
		goto L39
	} else {
		goto L66
	}
L66:
	;
	v170 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 1))) = uint8(v170)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 1))) = uint8(base.B2i32(v106 == v119))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 1))) = uint8(v170)
	goto L40
L67:
	;
	goto L34
L68:
	;
	v196 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 12, 1))) = uint8(v196)
	v198 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 12, 1))) = uint8(v198)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v201
	if v201 != 0 {
		goto L79
	} else {
		goto L80
	}
L69:
	;
	v194 = v117
	v195 = v119
	goto L68
L70:
	;
	goto L71
L71:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v180
	if v180 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 8, 4))) = v117
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v184 = v183
	goto L74
L73:
	;
	v184 = v119
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4))) = v184
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	if v186 == v117 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v178
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	v194 = v178
	v195 = v192
	goto L68
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v178
	goto L75
L77:
	;
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4))) = v178
	goto L75
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4))) = v195
	goto L81
L80:
	;
	goto L81
L81:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 8, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if v206 == v195 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))) = v200
	goto L34
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v200
	goto L82
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = v200
	goto L82
L86:
	;
	if base.Ui32(v33) <= base.Ui32((v33-v335)<<(uint(int32(1))%32)) {
		goto L106
	} else {
		goto L107
	}
L87:
	;
	v335 = int32(0)
	v339 = v5
	goto L86
L88:
	;
	goto L89
L89:
	;
	v269 = v260
	v272 = int32(0)
	v276 = v5
	goto L90
L90:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 20, 4)))
	if base.Ui32(v272) < base.Ui32(v277) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v335 = v280
	v339 = v281
	goto L86
L92:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 16, 4)))
	v280 = v277
	v281 = v279
	goto L94
L93:
	;
	v280 = v272
	v281 = v276
	goto L94
L94:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 4)))
	if v282 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v318 != v21 {
		v269 = v318
		v272 = v280
		v276 = v281
		goto L90
	} else {
		goto L105
	}
L96:
	;
	v289 = v282
	goto L99
L97:
	;
	goto L98
L98:
	;
	v302 = v269
	goto L102
L99:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	if v296 != 0 {
		v289 = v296
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v318 = v289
	goto L95
L102:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 8, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	if v302 != v311 {
		v302 = v310
		goto L102
	} else {
		goto L104
	}
L103:
	;
	v318 = v310
	goto L95
L104:
	;
	goto L103
L105:
	;
	goto L91
L106:
	;
	v344 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 2))) = uint16(v344)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(2199023255552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v16 + int32(22)
	v361 = v344
	v363 = v36
	v365 = v38
	goto L109
L107:
	;
	goto L108
L108:
	;
	v514 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v514
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 2))) = uint16(v514)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = int64(2199023255552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v16 + int32(22)
	goto L158
L109:
	;
	goto L112
L111:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 588, 4)))
	v361 = v361 + int32(1)
	v363 = v511
	v365 = v513
	goto L109
L112:
	;
	if base.Ui32(v365) <= base.Ui32(v361) {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L111
L114:
	;
	v490 = int32(m.ExcTag)
	v491 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v494 == int32(1) {
		goto L150
	} else {
		goto L151
	}
L115:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 551, 1))) = uint8(v4)
	v374 = l0 - int32(-64)
	v378 = F__ZN6String6appendEPKcm(m, v374, v16+int32(551), int32(1))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 116, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+v361<<(uint(int32(2))%32))), 0, 4)))
	v440 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v434, v439)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L114
	} else {
		goto L137
	}
L118:
	;
	v381 = v16 + int32(551)
	v384 = base.I64_extend_i32_u(v370)
	if base.Ui64(v384) <= base.Ui64(int64(250)) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v416 = F__ZN6String6appendEPKcm(m, v374, v381, v412-(v16+int32(551)))
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L114
	} else {
		goto L129
	}
L120:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v384)
	v412 = v16 + int32(552)
	goto L119
L121:
	;
	goto L122
L122:
	;
	if base.Ui64(v384) <= base.Ui64(int64(65535)) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 2))) = uint16(v384)
	v393 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v393)
	v412 = v16 + int32(554)
	goto L119
L124:
	;
	goto L125
L125:
	;
	if base.Ui64(v384) <= base.Ui64(int64(16777215)) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 2))) = uint16(v384)
	v400 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v400)
	v403 = int64(base.Ui64(v384) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 3, 1))) = uint8(v403)
	v412 = v16 + int32(555)
	goto L119
L127:
	;
	goto L128
L128:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 1, 8))) = v384
	v408 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v408)
	v412 = v16 + int32(560)
	goto L119
L129:
	;
	v418 = F__ZN6String6appendEPKcm(m, v374, v371, v370)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L114
	} else {
		goto L130
	}
L130:
	;
	v420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v420 != int32(1) {
		v808 = v418
		goto L1
	} else {
		goto L131
	}
L131:
	;
	v423 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v423)
	goto L132
L132:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v425)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L114
	} else {
		goto L136
	}
L135:
	;
	v808 = v418
	goto L1
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	if v440 == int32(0) {
		goto L111
	} else {
		goto L138
	}
L138:
	;
	v445 = v16 + int32(551)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v361*int32(24))), 0, 4)))
	v453 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4))))
	if base.Ui64(v453) <= base.Ui64(int64(250)) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v485 = F__ZN6String6appendEPKcm(m, v16, v445, v481-(v16+int32(551)))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L114
	} else {
		goto L149
	}
L140:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v453)
	v481 = v16 + int32(552)
	goto L139
L141:
	;
	goto L142
L142:
	;
	if base.Ui64(v453) <= base.Ui64(int64(65535)) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 1, 2))) = uint16(v453)
	v462 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v462)
	v481 = v16 + int32(554)
	goto L139
L144:
	;
	goto L145
L145:
	;
	if base.Ui64(v453) <= base.Ui64(int64(16777215)) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 1, 2))) = uint16(v453)
	v469 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v469)
	v472 = int64(base.Ui64(v453) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 3, 1))) = uint8(v472)
	v481 = v16 + int32(555)
	goto L139
L147:
	;
	goto L148
L148:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 1, 8))) = v453
	v477 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v477)
	v481 = v16 + int32(560)
	goto L139
L149:
	;
	goto L113
L150:
	;
	v497 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v497)
	goto L153
L151:
	;
	goto L152
L152:
	;
	{
		m.ExcTag = uint32(v490)
		m.ExcVals[0] = uint64(v491)
		m.ExcPending = 1
	}
	goto L4
L153:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v499)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	goto L152
L155:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L4
	} else {
		goto L157
	}
L156:
	;
	goto L154
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	v526 = v16 + int32(551)
	v529 = base.I64_extend_i32_u(v339)
	if base.Ui64(v529) <= base.Ui64(int64(250)) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v756 = int32(m.ExcTag)
	v757 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v760 == int32(1) {
		goto L225
	} else {
		goto L226
	}
L161:
	;
	v561 = F__ZN6String6appendEPKcm(m, v16, v526, v557-(v16+int32(551)))
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L160
	} else {
		goto L171
	}
L162:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v529)
	v557 = v16 + int32(552)
	goto L161
L163:
	;
	goto L164
L164:
	;
	if base.Ui64(v529) <= base.Ui64(int64(65535)) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 1, 2))) = uint16(v529)
	v538 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v538)
	v557 = v16 + int32(554)
	goto L161
L166:
	;
	goto L167
L167:
	;
	if base.Ui64(v529) <= base.Ui64(int64(16777215)) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 1, 2))) = uint16(v529)
	v545 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v545)
	v548 = int64(base.Ui64(v529) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 3, 1))) = uint8(v548)
	v557 = v16 + int32(555)
	goto L161
L169:
	;
	goto L170
L170:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 1, 8))) = v529
	v553 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))) = uint8(v553)
	v557 = v16 + int32(560)
	goto L161
L171:
	;
	v563 = int32(0)
	v570 = v563
	v572 = v563
	goto L172
L172:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 588, 4)))
	if base.Ui32(v580) <= base.Ui32(v570) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 551, 1))) = uint8(v3)
	v586 = l0 - int32(-64)
	v590 = F__ZN6String6appendEPKcm(m, v586, v16+int32(551), int32(1))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L160
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 116, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+v570<<(uint(int32(2))%32))), 0, 4)))
	v652 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v646, v651)
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L160
	} else {
		goto L196
	}
L177:
	;
	v593 = v16 + int32(551)
	v596 = base.I64_extend_i32_u(v582)
	if base.Ui64(v596) <= base.Ui64(int64(250)) {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v628 = F__ZN6String6appendEPKcm(m, v586, v593, v624-(v16+int32(551)))
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L160
	} else {
		goto L188
	}
L179:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))) = uint8(v596)
	v624 = v16 + int32(552)
	goto L178
L180:
	;
	goto L181
L181:
	;
	if base.Ui64(v596) <= base.Ui64(int64(65535)) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 1, 2))) = uint16(v596)
	v605 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))) = uint8(v605)
	v624 = v16 + int32(554)
	goto L178
L183:
	;
	goto L184
L184:
	;
	if base.Ui64(v596) <= base.Ui64(int64(16777215)) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 1, 2))) = uint16(v596)
	v612 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))) = uint8(v612)
	v615 = int64(base.Ui64(v596) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 3, 1))) = uint8(v615)
	v624 = v16 + int32(555)
	goto L178
L186:
	;
	goto L187
L187:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 1, 8))) = v596
	v620 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))) = uint8(v620)
	v624 = v16 + int32(560)
	goto L178
L188:
	;
	v630 = F__ZN6String6appendEPKcm(m, v586, v583, v582)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L160
	} else {
		goto L189
	}
L189:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))))
	if v632 != int32(1) {
		v808 = v630
		goto L1
	} else {
		goto L190
	}
L190:
	;
	v635 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v635)
	goto L191
L191:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v637)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L160
	} else {
		goto L195
	}
L194:
	;
	v808 = v630
	goto L1
L195:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L196:
	;
	if v652 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654+v570*int32(24))), 0, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4)))
	if v339 != v659 {
		goto L200
	} else {
		goto L201
	}
L198:
	;
	v740 = v572
	goto L199
L199:
	;
	v570 = v570 + int32(1)
	v572 = v740
	goto L172
L200:
	;
	v662 = v16 + int32(551)
	v665 = base.I64_extend_i32_u(v572)
	if base.Ui64(v665) <= base.Ui64(int64(250)) {
		goto L204
	} else {
		goto L205
	}
L201:
	;
	goto L202
L202:
	;
	v740 = v572 + int32(1)
	goto L199
L203:
	;
	v697 = F__ZN6String6appendEPKcm(m, v16, v662, v693-(v16+int32(551)))
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L160
	} else {
		goto L213
	}
L204:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))) = uint8(v665)
	v693 = v16 + int32(552)
	goto L203
L205:
	;
	goto L206
L206:
	;
	if base.Ui64(v665) <= base.Ui64(int64(65535)) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 2))) = uint16(v665)
	v674 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))) = uint8(v674)
	v693 = v16 + int32(554)
	goto L203
L208:
	;
	goto L209
L209:
	;
	if base.Ui64(v665) <= base.Ui64(int64(16777215)) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 2))) = uint16(v665)
	v681 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))) = uint8(v681)
	v684 = int64(base.Ui64(v665) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 3, 1))) = uint8(v684)
	v693 = v16 + int32(555)
	goto L203
L211:
	;
	goto L212
L212:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 8))) = v665
	v689 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))) = uint8(v689)
	v693 = v16 + int32(560)
	goto L203
L213:
	;
	v700 = v16 + int32(551)
	v703 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4))))
	if base.Ui64(v703) <= base.Ui64(int64(250)) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	v735 = F__ZN6String6appendEPKcm(m, v16, v700, v731-(v16+int32(551)))
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L160
	} else {
		goto L224
	}
L215:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))) = uint8(v703)
	v731 = v16 + int32(552)
	goto L214
L216:
	;
	goto L217
L217:
	;
	if base.Ui64(v703) <= base.Ui64(int64(65535)) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 1, 2))) = uint16(v703)
	v712 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))) = uint8(v712)
	v731 = v16 + int32(554)
	goto L214
L219:
	;
	goto L220
L220:
	;
	if base.Ui64(v703) <= base.Ui64(int64(16777215)) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 1, 2))) = uint16(v703)
	v719 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))) = uint8(v719)
	v722 = int64(base.Ui64(v703) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 3, 1))) = uint8(v722)
	v731 = v16 + int32(555)
	goto L214
L222:
	;
	goto L223
L223:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 1, 8))) = v703
	v727 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))) = uint8(v727)
	v731 = v16 + int32(560)
	goto L214
L224:
	;
	goto L202
L225:
	;
	v763 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 1))) = uint8(v763)
	goto L228
L226:
	;
	goto L227
L227:
	;
	{
		m.ExcTag = uint32(v756)
		m.ExcVals[0] = uint64(v757)
		m.ExcPending = 1
	}
	goto L4
L228:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	F_my_free(m, v765)
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	goto L227
L230:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L4
	} else {
		goto L232
	}
L231:
	;
	goto L229
L232:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L233:
	;
	{
		m.ExcTag = uint32(v788)
		m.ExcVals[0] = uint64(v789)
		m.ExcPending = 1
	}
	goto L237
L234:
	;
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v793, v795)
	mBase = m.M
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v793, v797)
	mBase = m.M
	F___wrap_free(m, v794)
	mBase = m.M
	goto L236
L235:
	;
	goto L236
L236:
	;
	goto L233
L237:
	;
	return int32(0)
L238:
	;
	m.G0 = v16 + int32(560)
	return v808
L239:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v817, v819)
	mBase = m.M
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v817, v821)
	mBase = m.M
	F___wrap_free(m, v818)
	mBase = m.M
	goto L241
L240:
	;
	goto L241
L241:
	;
	goto L238
}
func F__ZN19Table_map_log_event19save_field_metadataEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 588, 4)))
	if v8 == v2 {
		v36 = v2
	} else {
		v13 = v2
		v14 = int32(18)
		v15 = v2
		for {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1160, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v20 = v19 + v14
			v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20-int32(2))), 0, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v13)), 0, 2))) = uint16(v23)
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
			v28 = v13 + v27
			v30 = v15 + int32(1)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 588, 4)))
			if base.Ui32(v30) < base.Ui32(v33) {
				v13 = v28
				v14 = v14 + int32(24)
				v15 = v30
				continue
			} else {
				break
			}
			break
		}
		v36 = v28
	}
	return v36
}
func F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v101 int64
	_ = v101
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v141 int32
	_ = v141
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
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
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v235 int64
	_ = v235
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v17 = l0 + l1<<(uint(int32(3))%32)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = v18
	goto L4
L2:
	;
	goto L3
L3:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v152 != 0 {
		goto L27
	} else {
		goto L28
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v31 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+l1<<(uint(int32(2))%32))), 8, 4)))
	if v141 != 0 {
		v26 = v141
		goto L4
	} else {
		goto L26
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2492, 4)))
	if v34 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v43 = v34
	goto L9
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v50 = v47
	goto L11
L10:
	;
	goto L6
L11:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 198, 2))))
	if v58 == int32(65535) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 188, 4)))
	if v129 != 0 {
		v43 = v129
		goto L9
	} else {
		goto L25
	}
L13:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 184, 4)))
	if v127 != 0 {
		v50 = v127
		goto L11
	} else {
		goto L24
	}
L14:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 792, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v50)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	if v63 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 340, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 198, 2))))
	v73 = v67 + int32(base.Ui32(v68)>>(uint(int32(3))%32))&int32(8184)
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8))) = v74 | int64(1)<<(uint(base.I64_extend_i32_u(v68))%64)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 336, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 116, 4)))
	v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 198, 2))))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v85<<(uint(int32(2))%32))), 0, 4)))
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 100, 2))))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v98 = v93 + int32(base.Ui32(v90)>>(uint(int32(3))%32))&int32(536870904)
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	v101 = base.I64_extend_i32_u(v90)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8))) = v99 | int64(1)<<(uint(v101)%64)
	goto L20
L20:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v99)>>(uint(v101)%64)))&int32(1) != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 124, 4)))
	if v109 == int32(0) {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v113 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 8))) = v113
	v123 = m.T0[v116].(func(*base.Module, int32, int32, int32, int32) int32)(m, v112, v13+int32(16), int32(0), int32(1))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	goto L13
L24:
	;
	goto L12
L25:
	;
	goto L10
L26:
	;
	goto L5
L27:
	;
	v160 = v152
	goto L30
L28:
	;
	goto L29
L29:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 120, 4)))
	m.T0[v290].(func(*base.Module, int32, int32))(m, v287, int32(0))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L15
	} else {
		goto L52
	}
L30:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v165 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+l1<<(uint(int32(2))%32))), 8, 4)))
	if v275 != 0 {
		v160 = v275
		goto L30
	} else {
		goto L51
	}
L33:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 2492, 4)))
	if v168 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v177 = v168
	goto L35
L35:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v184 = v181
	goto L37
L36:
	;
	goto L32
L37:
	;
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 198, 2))))
	if v192 == int32(65535) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 188, 4)))
	if v263 != 0 {
		v177 = v263
		goto L35
	} else {
		goto L50
	}
L39:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 184, 4)))
	if v261 != 0 {
		v184 = v261
		goto L37
	} else {
		goto L49
	}
L40:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 792, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v184)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L15
	} else {
		goto L41
	}
L41:
	;
	if v197 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 340, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	v202 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 198, 2))))
	v207 = v201 + int32(base.Ui32(v202)>>(uint(int32(3))%32))&int32(8184)
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 8))) = v208 | int64(1)<<(uint(base.I64_extend_i32_u(v202))%64)
	goto L44
L43:
	;
	goto L44
L44:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 336, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 116, 4)))
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 198, 2))))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v219<<(uint(int32(2))%32))), 0, 4)))
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 100, 2))))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v232 = v227 + int32(base.Ui32(v224)>>(uint(int32(3))%32))&int32(536870904)
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 8)))
	v235 = base.I64_extend_i32_u(v224)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 8))) = v233 | int64(1)<<(uint(v235)%64)
	goto L45
L45:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v233)>>(uint(v235)%64)))&int32(1) != 0 {
		goto L39
	} else {
		goto L46
	}
L46:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 124, 4)))
	if v243 == int32(0) {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 12, 4)))
	v247 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = v247
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v247
	v257 = m.T0[v250].(func(*base.Module, int32, int32, int32, int32) int32)(m, v246, v13+int32(8), int32(0), int32(1))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L15
	} else {
		goto L48
	}
L48:
	;
	goto L39
L49:
	;
	goto L38
L50:
	;
	goto L36
L51:
	;
	goto L31
L52:
	;
	m.G0 = v13 + int32(32)
	return
}
