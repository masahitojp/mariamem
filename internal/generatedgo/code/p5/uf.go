package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_uf_varchar1_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v63) <= base.Ui32(v57) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v55 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v55)
	return
L3:
	;
	v11 = int32(1)
	v12 = v10 - v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(base.Ui32(v14)>>(uint(v12)%32))&v11 != 0 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v19) <= base.Ui32(v18) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v57 = v12
	v58 = v14
	goto L1
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(133143986176)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v57 = int32(31)
	v58 = int32(0)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))))
	v31 = int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v18 + int32(4)
	v38 = v27 << (uint(int32(24)) % 32)
	v45 = v38 | (v28 | v29<<(uint(int32(8))%32) | v30<<(uint(int32(16))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v45
	if int32(0) <= v38 {
		v57 = v31
		v58 = v45
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L2
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v112)
	v115 = l2 + int32(1)
	v126 = int32(-1)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v135 = v115
	v137 = v132
	goto L20
L12:
	;
	v65 = v57 - v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 16003888, 4)))
	v112 = v70 & int32(base.Ui32(v58)>>(uint(v65)%32))
	goto L11
L13:
	;
	goto L14
L14:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57<<(uint(int32(2))%32))), 16003888, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v77) <= base.Ui32(v76) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v97
	v100 = v63 - v57
	v101 = int32(32) - v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v101
	v112 = v58&v75<<(uint(v100)%32) | int32(base.Ui32(v97)>>(uint(v101)%32))
	goto L11
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	v97 = int32(0)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v76 + int32(4)
	v91 = int32(8)
	v97 = int32(base.Ui32((v82^base.I32_rotr(v82, int32(16)))&int32(-16711936))>>(uint(v91)%32)) ^ base.I32_rotr(v82, v91)
	goto L15
L19:
	;
	return
L20:
	;
	if base.Ui32(v128) <= base.Ui32(v137) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v351
	goto L19
L22:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v180 = v175 - v128
	v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+int32(base.Ui32(v177)>>(uint(v180)%32))&(v126<<(uint(v128)%32)^v126)<<(uint(int32(1))%32))), 0, 2))))
	v187 = base.I32_extend16_s(v186)
	if v187 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L23:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v175 = v137
	v177 = v147
	goto L22
L24:
	;
	goto L25
L25:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v149+int32(1)) < base.Ui32(v148) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L19
L27:
	;
	goto L28
L28:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 1))))
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2, 1))))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v148 + int32(3)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v162 = int32(24)
	v170 = v156 | v161<<(uint(v162)%32) | v157<<(uint(int32(8))%32) | v155<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
	v175 = v137 + v162
	v177 = v170
	goto L22
L29:
	;
	v361 = v135 + int32(1)
	if v361 != v115+v112 {
		v135 = v361
		v137 = v351
		goto L20
	} else {
		goto L49
	}
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v187)
	v351 = v175 - int32(base.Ui32(v186)>>(uint(int32(8))%32))&int32(31)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v199 = v179 + v186<<(uint(int32(1))%32)
	v206 = v177
	v207 = v180
	goto L34
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v342)
	v351 = v345
	goto L29
L34:
	;
	if base.Ui32(int32(7)) < base.Ui32(v207) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v342 = v336
	v345 = v242
	goto L33
L36:
	;
	v236 = v206
	v238 = v207
	goto L38
L37:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2, 1))))
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v214 + int32(3)
	v221 = int32(24)
	v229 = v216 | v206<<(uint(v221)%32) | v217<<(uint(int32(8))%32) | v215<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v229
	v236 = v229
	v238 = v207 | v221
	goto L38
L38:
	;
	v242 = v238 - int32(8)
	v243 = int32(base.Ui32(v236) >> (uint(v242) % 32))
	v248 = v199 + int32(base.Ui32(v243)>>(uint(int32(6))%32))&int32(2)
	v249 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 2))))
	if v249 < int32(0) {
		v342 = v249
		v345 = v238 - int32(1)
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v252 = int32(2)
	v261 = v248 + v249<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(5))%32))&v252
	v262 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 2))))
	if v262 < int32(0) {
		v342 = v262
		v345 = v238 - v252
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v274 = v261 + v262<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(4))%32))&int32(2)
	v275 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 2))))
	if v275 < int32(0) {
		v342 = v275
		v345 = v238 - int32(3)
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v287 = v274 + v275<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(int32(3))%32))&int32(2)
	v288 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 2))))
	if v288 < int32(0) {
		v342 = v288
		v345 = v238 - int32(4)
		goto L33
	} else {
		goto L42
	}
L42:
	;
	v296 = int32(2)
	v300 = v287 + v288<<(uint(int32(1))%32) + int32(base.Ui32(v243)>>(uint(v296)%32))&v296
	v301 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 2))))
	if v301 < int32(0) {
		v342 = v301
		v345 = v238 - int32(5)
		goto L33
	} else {
		goto L43
	}
L43:
	;
	v306 = int32(1)
	v313 = v300 + v301<<(uint(v306)%32) + int32(base.Ui32(v243)>>(uint(v306)%32))&int32(2)
	v314 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 2))))
	if v314 < int32(0) {
		v342 = v314
		v345 = v238 - int32(6)
		goto L33
	} else {
		goto L44
	}
L44:
	;
	v324 = v313 + v314<<(uint(int32(1))%32) + v243&int32(2)
	v325 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 2))))
	if v325 < int32(0) {
		v342 = v325
		v345 = v238 - int32(7)
		goto L33
	} else {
		goto L45
	}
L45:
	;
	v328 = int32(1)
	v335 = v324 + v325<<(uint(v328)%32) + v243<<(uint(v328)%32)&int32(2)
	v336 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 2))))
	if int32(0) <= v336 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v199 = v335 + v336<<(uint(int32(1))%32)
	v206 = v236
	v207 = v242
	goto L34
L47:
	;
	goto L48
L48:
	;
	goto L35
L49:
	;
	goto L21
}
func F_uf_zerofill_normal_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v251 int32
	_ = v251
	var v267 int32
	_ = v267
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v6 = l3 - v5
	v16 = int32(-1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v25 = l2
	v27 = v22
	goto L2
L1:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v267 != 0 {
		goto L32
	} else {
		goto L33
	}
L2:
	;
	if base.Ui32(v18) <= base.Ui32(v27) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v241
	goto L1
L4:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v70 = v65 - v18
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(base.Ui32(v67)>>(uint(v70)%32))&(v16<<(uint(v18)%32)^v16)<<(uint(int32(1))%32))), 0, 2))))
	v77 = base.I32_extend16_s(v76)
	if v77 < int32(0) {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v65 = v27
	v67 = v37
	goto L4
L6:
	;
	goto L7
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v39+int32(1)) < base.Ui32(v38) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v38 + int32(3)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v52 = int32(24)
	v60 = v46 | v51<<(uint(v52)%32) | v47<<(uint(int32(8))%32) | v45<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v60
	v65 = v27 + v52
	v67 = v60
	goto L4
L11:
	;
	v251 = v25 + int32(1)
	if v251 != v6 {
		v25 = v251
		v27 = v241
		goto L2
	} else {
		goto L31
	}
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v77)
	v241 = v65 - int32(base.Ui32(v76)>>(uint(int32(8))%32))&int32(31)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v89 = v69 + v76<<(uint(int32(1))%32)
	v96 = v67
	v97 = v70
	goto L16
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v232)
	v241 = v235
	goto L11
L16:
	;
	if base.Ui32(int32(7)) < base.Ui32(v97) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v232 = v226
	v235 = v132
	goto L15
L18:
	;
	v126 = v96
	v128 = v97
	goto L20
L19:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 2, 1))))
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 1, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v104 + int32(3)
	v111 = int32(24)
	v119 = v106 | v96<<(uint(v111)%32) | v107<<(uint(int32(8))%32) | v105<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v119
	v126 = v119
	v128 = v97 | v111
	goto L20
L20:
	;
	v132 = v128 - int32(8)
	v133 = int32(base.Ui32(v126) >> (uint(v132) % 32))
	v138 = v89 + int32(base.Ui32(v133)>>(uint(int32(6))%32))&int32(2)
	v139 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 2))))
	if v139 < int32(0) {
		v232 = v139
		v235 = v128 - int32(1)
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v142 = int32(2)
	v151 = v138 + v139<<(uint(int32(1))%32) + int32(base.Ui32(v133)>>(uint(int32(5))%32))&v142
	v152 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 2))))
	if v152 < int32(0) {
		v232 = v152
		v235 = v128 - v142
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v164 = v151 + v152<<(uint(int32(1))%32) + int32(base.Ui32(v133)>>(uint(int32(4))%32))&int32(2)
	v165 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 2))))
	if v165 < int32(0) {
		v232 = v165
		v235 = v128 - int32(3)
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v177 = v164 + v165<<(uint(int32(1))%32) + int32(base.Ui32(v133)>>(uint(int32(3))%32))&int32(2)
	v178 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 2))))
	if v178 < int32(0) {
		v232 = v178
		v235 = v128 - int32(4)
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v186 = int32(2)
	v190 = v177 + v178<<(uint(int32(1))%32) + int32(base.Ui32(v133)>>(uint(v186)%32))&v186
	v191 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 2))))
	if v191 < int32(0) {
		v232 = v191
		v235 = v128 - int32(5)
		goto L15
	} else {
		goto L25
	}
L25:
	;
	v196 = int32(1)
	v203 = v190 + v191<<(uint(v196)%32) + int32(base.Ui32(v133)>>(uint(v196)%32))&int32(2)
	v204 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 2))))
	if v204 < int32(0) {
		v232 = v204
		v235 = v128 - int32(6)
		goto L15
	} else {
		goto L26
	}
L26:
	;
	v214 = v203 + v204<<(uint(int32(1))%32) + v133&int32(2)
	v215 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 2))))
	if v215 < int32(0) {
		v232 = v215
		v235 = v128 - int32(7)
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v218 = int32(1)
	v225 = v214 + v215<<(uint(v218)%32) + v133<<(uint(v218)%32)&int32(2)
	v226 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 2))))
	if int32(0) <= v226 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v89 = v225 + v226<<(uint(int32(1))%32)
	v96 = v126
	v97 = v132
	goto L16
L29:
	;
	goto L30
L30:
	;
	goto L17
L31:
	;
	goto L3
L32:
	;
	base.MemoryFill(m, v6, int32(0), v267)
	goto L34
L33:
	;
	goto L34
L34:
	;
	return
}
