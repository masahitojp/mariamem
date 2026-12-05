package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7BtrBulk7releaseEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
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
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	v13 = int32(0)
	v14 = int32(-1)
	goto L2
L1:
	;
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L40
	} else {
		goto L45
	}
L2:
	;
	v17 = v14 + int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12))
	if base.Ui32((v18-v19)>>(uint(int32(2))%32)) <= base.Ui32(v17) {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v13)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 732, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 51, 1))))
	if v27 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v293 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v294 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 51, 1))) = uint8(v294)
	v296 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+728))
	v299 = base.AtomicRmwAdd32(m, v296, int32(180), int32(1))
	F__ZN5mtr_t6commitEv(m, v25+int32(8))
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L40
	} else {
		goto L43
	}
L6:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(42))), 0, 2))))
	v31 = int32(8)
	v35 = v30<<(uint(v31)%32) | int32(base.Ui32(v30)>>(uint(v31)%32))
	v37 = v35 & int32(65535)
	if base.I32_extend16_s(v35) < int32(0) {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 736, 4)))
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L9:
	;
	if v83-int32(1) == v82 {
		goto L5
	} else {
		goto L18
	}
L10:
	;
	v82 = int32(0)
	v83 = v80
	goto L9
L11:
	;
	v42 = v37 & int32(32767)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 740, 4)))
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43-int32(4))), 0, 2))))
	v47 = int32(8)
	v55 = int32(base.Ui32((v46<<(uint(v47)%32)|int32(base.Ui32(v46)>>(uint(v47)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v55 != 0 {
		v82 = v55
		v83 = v42
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 740, 4)))
	v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61-int32(5))), 0, 2))))
	v65 = int32(8)
	v73 = int32(base.Ui32((v64<<(uint(v65)%32)|int32(base.Ui32(v64)>>(uint(v65)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	if v73 != 0 {
		v82 = v73
		v83 = v37
		goto L9
	} else {
		goto L16
	}
L14:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(40))), 0, 2))))
	if v58 != int32(30720) {
		v80 = v42
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L5
L16:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(40))), 0, 2))))
	if v76 == int32(32000) {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v80 = v37
	goto L10
L18:
	;
	goto L8
L19:
	;
	v90 = int32(0)
	v97 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v100 = v97 + v99
	v101 = int32(-10)
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 97, 2))))
	v103 = int32(8)
	v109 = v102<<(uint(v103)%32) | int32(base.Ui32(v102)>>(uint(v103)%32)) + int32(99)
	if v109&int32(65535) == int32(112) {
		v207 = v90
		v208 = v101
		goto L24
	} else {
		goto L25
	}
L20:
	;
	goto L21
L21:
	;
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 752, 1))))
	if v284 == int32(1) {
		goto L37
	} else {
		goto L38
	}
L22:
	;
	goto L5
L23:
	;
	v223 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))) = uint16(v223)
	v225 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 107, 1))))
	v231 = v218 + int32(1) | v228&int32(240)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v225))+107)) = uint8(v231)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 760, 4)))
	if v233 != 0 {
		goto L34
	} else {
		goto L35
	}
L24:
	;
	v216 = v208 + v100 - int32(2)
	v218 = v207
	goto L23
L25:
	;
	v116 = v109
	v117 = v90
	v118 = v101
	v120 = v97
	v121 = v99
	goto L26
L26:
	;
	v123 = v116 & int32(65535)
	v125 = v117 + int32(1)
	if v125 == int32(4) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v155 == int32(-10) {
		v207 = v154
		v208 = v155
		goto L24
	} else {
		goto L32
	}
L28:
	;
	v129 = v118 - int32(2)
	v131 = int32(8)
	v137 = v116<<(uint(v131)%32) | int32(base.Ui32(v116&int32(65280))>>(uint(v131)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v129)), 0, 2))) = uint16(v137)
	v139 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v142 = v139 + v123 - int32(5)
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v147 = v143&int32(240) | int32(4)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v142)))) = uint8(v147)
	v150 = *(*int32)(unsafe.Add(mBase, _consts[998]))
	v151 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v154 = int32(0)
	v155 = v129
	v156 = v151
	v157 = v150
	goto L30
L29:
	;
	v154 = v125
	v155 = v118
	v156 = v120
	v157 = v121
	goto L30
L30:
	;
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v156-int32(2))), 0, 2))))
	v162 = int32(8)
	v167 = int32(65535)
	v172 = ((v161<<(uint(v162)%32)|int32(base.Ui32(v161)>>(uint(v162)%32)))&v167 + v123) & (v157 + v167)
	if v172&v167 != int32(112) {
		v116 = v172
		v117 = v154
		v118 = v155
		v120 = v156
		v121 = v157
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	if base.Ui32(int32(8)) < base.Ui32(v154+int32(5)) {
		v207 = v154
		v208 = v155
		goto L24
	} else {
		goto L33
	}
L33:
	;
	v183 = v155 + v100
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 2))))
	v188 = int32(8)
	v197 = v183&(int32(0)-v157) + (v187<<(uint(v188)%32)|int32(base.Ui32(v187)>>(uint(v188)%32)))&int32(65535) - int32(5)
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v200 = v198 & int32(240)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v197)))) = uint8(v200)
	v216 = v183
	v218 = v154 + int32(4)
	goto L23
L34:
	;
	v234 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v238 = int32(2)
	v239 = base.I32_div_s(v100-int32(10)-v216, v238)
	v241 = v239 + int32(1)
	v242 = int32(8)
	v244 = int32(65280)
	v248 = v241<<(uint(v242)%32) | int32(base.Ui32(v241&v244)>>(uint(v242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 38, 2))) = uint16(v248)
	v250 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v251 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+756))
	v252 = v251 - v250
	v259 = v252<<(uint(v242)%32) | int32(base.Ui32(v252&v244)>>(uint(v242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 40, 2))) = uint16(v259)
	v261 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v262 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v25))+760)))
	v264 = v262 + v238
	v273 = v264<<(uint(v242)%32) | int32(base.Ui32((v264|int32(32768))&v244)>>(uint(v242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 42, 2))) = uint16(v273)
	v275 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+732))
	v276 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v25))+760)))
	v281 = v276<<(uint(v242)%32) | int32(base.Ui32(v276)>>(uint(v242)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 54, 2))) = uint16(v281)
	goto L36
L35:
	;
	goto L36
L36:
	;
	goto L22
L37:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m, v25)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L39
L39:
	;
	F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m, v25)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L40
	} else {
		goto L42
	}
L40:
	;
	return
L41:
	;
	goto L5
L42:
	;
	goto L5
L43:
	;
	v306 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
	if base.Ui32(v17) < base.Ui32(v306) {
		v13 = v13 + int32(4)
		v14 = v17
		goto L2
	} else {
		goto L44
	}
L44:
	;
	goto L3
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN7Manager22retirePeerOutputLockedEP7Session(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v77 int64
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if base.Ui32(int32(15)) < base.Ui32(v13) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8))
	if v50 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v18 = l0 + v13<<(uint(int32(3))%32)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 216, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 220, 4)))
	if v20 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v41 = base.AtomicRmwAdd32(m, v20, int32(4), int32(-1))
	if v41 != 0 {
		goto L1
	} else {
		goto L14
	}
L4:
	;
	if v20 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12)) = v20
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8)) = v19
	goto L4
L6:
	;
	if v19 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v28 = base.AtomicRmwAdd32(m, v20, int32(4), int32(1))
	if v19 == int32(0) {
		goto L3
	} else {
		goto L11
	}
L9:
	;
	if l1 == v19 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L4
L11:
	;
	if l1 != v19 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v34 = base.AtomicRmwAdd32(m, v20, int32(4), int32(1))
	goto L5
L13:
	;
	goto L3
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	m.T0[v43].(func(*base.Module, int32))(m, v20)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v20)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	goto L1
L18:
	;
	v104 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+12))
	if v104 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L19:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v53 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+530)))
	if v54 != 0 {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 222, 1))))
	if v55 != 0 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 232, 4)))
	if v56 == int32(5) {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v50))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9)))) = v59
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56<<(uint(int32(2))%32))), 8965632, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+4)) = v63
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954336, 0, 4)))
	v68 = F_fprintf(m, v66, int32(8935179), v9)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v50))+232)) = int32(5)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 248, 8)))
	if v72 == int64(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v50))+248)) = int64(1)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v77 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	v79 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 280, 1))) = uint8(v79)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v50))+272)) = v77
	goto L29
L29:
	;
	F__ZN7Session7closeIOEi(m, v50, int32(64))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L18
L31:
	;
	v93 = int32(m.ExcTag)
	v94 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(8))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L15
	} else {
		goto L35
	}
L32:
	;
	F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m, l0, v9+int32(8))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m, l0, v9+int32(8))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	{
		m.ExcTag = uint32(v93)
		m.ExcVals[0] = uint64(v94)
		m.ExcPending = 1
	}
	goto L15
L36:
	;
	m.G0 = v9 + int32(16)
	return
L37:
	;
	v109 = base.AtomicRmwAdd32(m, v104, int32(4), int32(-1))
	if v109 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	m.T0[v111].(func(*base.Module, int32))(m, v104)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L15
	} else {
		goto L39
	}
L39:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v104)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L15
	} else {
		goto L40
	}
L40:
	;
	goto L36
}
func F__ZN7Session7closeIOEi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	v6 = l0 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = l1
		v10 = int32(1)
		*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+217)) = uint8(v10)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+132)) = int32(0)
		v14 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+120))
		v15 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+116))
		v18 = (v14 - v15) >> (uint(int32(2)) % 32)
		if base.Ui32(int32(3)) <= base.Ui32(v18) {
			v22 = v15
			for {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				if v25 == int32(0) {
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v29 == int32(0) {
					} else {
						v33 = F_malloc_usable_size(m, v25)
						mBase = m.M
						v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
					}
				}
				F_dlfree(m, v25)
				mBase = m.M
				v38 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+116))
				v40 = v38 + int32(4)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+116)) = v40
				v42 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+120))
				v44 = int32(2)
				v45 = (v42 - v40) >> (uint(v44) % 32)
				if base.Ui32(v44) < base.Ui32(v45) {
					v22 = v40
					continue
				} else {
					break
				}
				break
			}
			v50 = v45
		} else {
			v50 = v18
		}
		switch v50 - int32(1) {
		case 0:
			v56 = int32(2048)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+128)) = v56
		case 1:
			v56 = int32(4096)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+128)) = v56
		default:
		}
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+156)) = int32(0)
		v61 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+144))
		v62 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+140))
		v65 = (v61 - v62) >> (uint(int32(2)) % 32)
		if base.Ui32(int32(3)) <= base.Ui32(v65) {
			v69 = v62
			for {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
				if v72 == int32(0) {
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v76 == int32(0) {
					} else {
						v80 = F_malloc_usable_size(m, v72)
						mBase = m.M
						v83 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v80))
					}
				}
				F_dlfree(m, v72)
				mBase = m.M
				v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+140))
				v87 = v85 + int32(4)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+140)) = v87
				v89 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+144))
				v91 = int32(2)
				v92 = (v89 - v87) >> (uint(v91) % 32)
				if base.Ui32(v91) < base.Ui32(v92) {
					v69 = v87
					continue
				} else {
					break
				}
				break
			}
			v97 = v92
		} else {
			v97 = v65
		}
		switch v97 - int32(1) {
		case 0:
			v103 = int32(2048)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+152)) = v103
		case 1:
			v103 = int32(4096)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+152)) = v103
		default:
		}
		F__ZNSt3__218condition_variable10notify_allEv(m, l0-int32(-64))
		mBase = m.M
		v109 = m.ExcPending
		if v109 != 0 {
			return
		} else {
			F__ZNSt3__25mutex6unlockEv(m, v6)
			mBase = m.M
			v111 = m.ExcPending
			if v111 != 0 {
				return
			} else {
				return
			}
		}
	}
}
