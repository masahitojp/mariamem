package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7SEL_ARG6insertEPS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	v12 = l0
	goto L3
L1:
	;
	v137 = int32(18558896)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = int32(1)
	v145 = m.G0
	v147 = v145 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = l0
	if l1 == l0 {
		goto L52
	} else {
		goto L53
	}
L2:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v126
	if v126 != 0 {
		goto L49
	} else {
		goto L50
	}
L3:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v22 = v20 & int32(3)
	if v22 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v12
	if v106 != int32(28) {
		goto L2
	} else {
		goto L45
	}
L5:
	;
	v107 = v12 + v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v108 != int32(18558896) {
		v12 = v108
		goto L3
	} else {
		goto L44
	}
L6:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4)))
	if v97 != int32(18558896) {
		v12 = v97
		goto L3
	} else {
		goto L43
	}
L7:
	;
	v23 = int32(28)
	if v20&int32(1) != 0 {
		v106 = v23
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if v19&int32(3) != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if v22 == v19&int32(3) {
		v106 = v23
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	if v19&int32(1) != 0 {
		goto L6
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v106 = int32(28)
	goto L5
L16:
	;
	v65 = int32(12)
	v66 = v19 & v65
	v70 = v20 & v65
	if v70 != 0 {
		goto L31
	} else {
		goto L32
	}
L17:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v38 != v39 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v48 = v34
	v50 = v35
	goto L19
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 284, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v36, v50, v48)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L25
	} else {
		goto L26
	}
L20:
	;
	if v38 == int32(0) {
		goto L6
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v38 != 0 {
		goto L16
	} else {
		goto L24
	}
L23:
	;
	v106 = int32(28)
	goto L5
L24:
	;
	v44 = int32(1)
	v48 = v34 + v44
	v50 = v35 + v44
	goto L19
L25:
	;
	return int32(0)
L26:
	;
	if v53 == int32(0) {
		goto L16
	} else {
		goto L27
	}
L27:
	;
	if int32(0) <= v53 {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	v106 = int32(28)
	goto L5
L29:
	;
	if v74 == int32(0) {
		v106 = v71
		goto L5
	} else {
		goto L42
	}
L30:
	;
	if int32(0) < v86 {
		goto L39
	} else {
		goto L40
	}
L31:
	;
	v71 = int32(28)
	if v70 == v66 {
		v106 = v71
		goto L5
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	if v66 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v74 = v20 & int32(4)
	if v66 != 0 {
		goto L29
	} else {
		goto L35
	}
L35:
	;
	v86 = v74 - int32(2)
	goto L30
L36:
	;
	v106 = int32(28)
	goto L5
L37:
	;
	goto L38
L38:
	;
	v86 = int32(2) - v19&int32(4)
	goto L30
L39:
	;
	v89 = int32(32)
	goto L41
L40:
	;
	v89 = int32(28)
	goto L41
L41:
	;
	v106 = v89
	goto L5
L42:
	;
	goto L6
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v12
	goto L2
L44:
	;
	goto L4
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v12
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v116
	if v116 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 36, 4))) = l1
	goto L48
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = l1
	goto L1
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 40, 4))) = l1
	goto L51
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = l1
	goto L1
L52:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 52, 4))) = int32(0)
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 12, 4))) = v301
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 8, 4))) = v303 + int32(1)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v307 != 0 {
		goto L111
	} else {
		goto L112
	}
L53:
	;
	v152 = l1
	goto L57
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 52, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 52, 4))) = int32(1)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 28, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 28, 4))) = v269
	if v269 != int32(18558896) {
		goto L102
	} else {
		goto L103
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v174
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 28, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v174
	v262 = v152
	goto L54
L56:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 28, 4)))
	if v254 == v159 {
		goto L99
	} else {
		goto L100
	}
L57:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 44, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 52, 4)))
	if v160 != int32(1) {
		goto L52
	} else {
		goto L59
	}
L58:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 28, 4)))
	if v197 != v152 {
		goto L78
	} else {
		goto L79
	}
L59:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 28, 4)))
	if v164 == v159 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L58
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 52, 4))) = int32(1)
	if v163 != l0 {
		v152 = v163
		goto L57
	} else {
		goto L76
	}
L62:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 32, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 4)))
	if v167 == int32(1) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 52, 4)))
	if v186 != int32(1) {
		goto L60
	} else {
		goto L75
	}
L65:
	;
	v170 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 52, 4))) = v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 52, 4))) = v170
	goto L61
L66:
	;
	goto L67
L67:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 4)))
	if v174 != v152 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v262 = v159
	goto L54
L69:
	;
	goto L70
L70:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 4))) = v176
	if v176 == int32(18558896) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 44, 4))) = v163
	v249 = v163
	goto L56
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 44, 4))) = v159
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 44, 4))) = v182
	if v182 != 0 {
		v249 = v182
		goto L56
	} else {
		goto L74
	}
L74:
	;
	v258 = v147 + int32(12)
	goto L55
L75:
	;
	v189 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 52, 4))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 52, 4))) = v189
	goto L61
L76:
	;
	goto L52
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 52, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 52, 4))) = int32(1)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 32, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 32, 4))) = v229
	if v229 != int32(18558896) {
		goto L90
	} else {
		goto L91
	}
L78:
	;
	v222 = v159
	goto L77
L79:
	;
	goto L80
L80:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 28, 4))) = v199
	if v199 == int32(18558896) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 32, 4))) = v159
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4))) = v197
	v222 = v152
	goto L77
L82:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 28, 4)))
	if v214 == v159 {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 44, 4))) = v163
	v209 = v163
	goto L82
L84:
	;
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 44, 4))) = v159
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 44, 4))) = v205
	if v205 != 0 {
		v209 = v205
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v218 = v147 + int32(12)
	goto L81
L87:
	;
	v216 = v209 + int32(28)
	goto L89
L88:
	;
	v216 = v209 + int32(32)
	goto L89
L89:
	;
	v218 = v216
	goto L81
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 44, 4))) = v163
	goto L92
L91:
	;
	goto L92
L92:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 44, 4))) = v234
	if v234 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 28, 4)))
	if v240 == v163 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v245 = v147 + int32(12)
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 28, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 44, 4))) = v228
	goto L52
L96:
	;
	v242 = v234 + int32(28)
	goto L98
L97:
	;
	v242 = v234 + int32(32)
	goto L98
L98:
	;
	v245 = v242
	goto L95
L99:
	;
	v256 = v249 + int32(28)
	goto L101
L100:
	;
	v256 = v249 + int32(32)
	goto L101
L101:
	;
	v258 = v256
	goto L55
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 44, 4))) = v163
	goto L104
L103:
	;
	goto L104
L104:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 44, 4))) = v274
	if v274 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 28, 4)))
	if v280 == v163 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v285 = v147 + int32(12)
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4))) = v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 32, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 44, 4))) = v268
	goto L52
L108:
	;
	v282 = v274 + int32(28)
	goto L110
L109:
	;
	v282 = v274 + int32(32)
	goto L110
L110:
	;
	v285 = v282
	goto L107
L111:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 60, 4)))
	v310 = v308
	goto L113
L112:
	;
	v310 = int32(0)
	goto L113
L113:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 60, 4))) = v310 + v311 + int32(1)
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 2, 1))) = uint8(v316)
	return v298
}
