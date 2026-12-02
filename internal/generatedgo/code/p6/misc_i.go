package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_InitHandShakeInfo(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8))) = int64(0)
	v5 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 354, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 329, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 279, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 254, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 229, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 179, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 154, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	return
}
func F_InitSSL_Side(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v318 int32
	_ = v318
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v11 = l1 << (uint(int32(8)) % 32) & int32(768)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v15 = v11 | v12&int32(-769)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v15
	if v11 == int32(256) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v20 = v15 | int32(-1610612736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v22 | int32(1)
	v26 = v20
	goto L6
L5:
	;
	v26 = v15
	goto L6
L6:
	;
	if v26&int32(768) != int32(256) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v44 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v33 != int32(3) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	if v36 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v39 | int32(16384)
	goto L7
L11:
	;
	v215 = m.G0
	v217 = v215 - int32(16)
	m.G0 = v217
	if l0 == int32(0) {
		v318 = int32(-173)
		goto L66
	} else {
		goto L67
	}
L12:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 348, 1))))
	if v45&int32(1) != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v72 = F_wolfSSL_Malloc(m, int32(350))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L19
	} else {
		goto L33
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v48 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	F_wolfSSL_sk_ASN1_OBJECT_free(m, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v55 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	return int32(0)
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	goto L18
L21:
	;
	F_wolfSSL_sk_ASN1_OBJECT_free(m, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L19
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v60 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	goto L23
L25:
	;
	F_wolfSSL_Free(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L19
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v65 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L27
L29:
	;
	F_wolfSSL_Free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L19
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L14
L32:
	;
	goto L31
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v72
	if v72 == int32(0) {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v77 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	base.MemoryFill(m, v72, int32(0), int32(350))
	goto L11
L36:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 116, 4)))
	if v80 == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	base.MemoryCopy(m, v72, v80, int32(350))
	v93 = m.G0
	v95 = v93 - int32(16)
	m.G0 = v95
	if l0 == int32(0) {
		v196 = int32(-173)
		goto L39
	} else {
		goto L40
	}
L38:
	;
	return v196
L39:
	;
	m.G0 = v95 + int32(16)
	goto L38
L40:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 80, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v103&int32(768) == int32(0) {
		v122 = int32(8388608)
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v122 | v123&int32(-8388609)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v128 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
	v113 = (v109 - int32(9)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v113) {
		v122 = int32(0)
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113<<(uint(int32(2))%32)+int32(15919408))), 0, 4)))
	v122 = v120
	goto L41
L44:
	;
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 2))) = uint16(v129)
	v131 = int32(1)
	v132 = v123 & v131
	v134 = int32(base.Ui32(v103) >> (uint(int32(31)) % 32))
	v138 = int32(base.Ui32(v103)>>(uint(int32(29))%32)) & v131
	v142 = int32(base.Ui32(v103)>>(uint(int32(8))%32)) & int32(3)
	if v142 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v170 = v103
	goto L46
L46:
	;
	if v101 != 0 {
		goto L51
	} else {
		goto L52
	}
L47:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v170 = v169
	goto L46
L48:
	;
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 2))) = uint16(v145)
	v149 = int32(1)
	F_InitSuites(m, v128, v95+int32(4), l0, v149, l0, int32(base.Ui32(v103)>>(uint(int32(30))%32))&v149, v134, v138, v149, v132, l0, l0, v149, v149, l0, int32(0))
	mBase = m.M
	goto L47
L49:
	;
	goto L50
L50:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 6, 2))) = uint16(v159)
	v163 = int32(1)
	F_InitSuites(m, v128, v95+int32(6), l0, v163, l0, v163, v134, v138, v163, v132, l0, l0, v163, v163, l0, v142)
	mBase = m.M
	goto L47
L51:
	;
	v196 = int32(1)
	goto L39
L52:
	;
	if v170&int32(768) != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v177 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v182 != 0 {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v178 != 0 {
		goto L54
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 80, 4)))
	if v180 != 0 {
		goto L54
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	v196 = int32(-317)
	goto L39
L60:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v183 != 0 {
		goto L51
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 80, 4)))
	if v185 != 0 {
		goto L51
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v196 = int32(-317)
	goto L39
L65:
	;
	return v318
L66:
	;
	m.G0 = v217 + int32(16)
	goto L65
L67:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 80, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v225&int32(768) == int32(0) {
		v244 = int32(8388608)
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v244 | v245&int32(-8388609)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v250 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
	v235 = (v231 - int32(9)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v235) {
		v244 = int32(0)
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235<<(uint(int32(2))%32)+int32(15919408))), 0, 4)))
	v244 = v242
	goto L68
L71:
	;
	v251 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 2))) = uint16(v251)
	v253 = int32(1)
	v254 = v245 & v253
	v256 = int32(base.Ui32(v225) >> (uint(int32(31)) % 32))
	v260 = int32(base.Ui32(v225)>>(uint(int32(29))%32)) & v253
	v264 = int32(base.Ui32(v225)>>(uint(int32(8))%32)) & int32(3)
	if v264 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v292 = v225
	goto L73
L73:
	;
	if v223 != 0 {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v292 = v291
	goto L73
L75:
	;
	v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 2))) = uint16(v267)
	v271 = int32(1)
	F_InitSuites(m, v250, v217+int32(4), l0, v271, l0, int32(base.Ui32(v225)>>(uint(int32(30))%32))&v271, v256, v260, v271, v254, l0, l0, v271, v271, l0, int32(0))
	mBase = m.M
	goto L74
L76:
	;
	goto L77
L77:
	;
	v281 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 6, 2))) = uint16(v281)
	v285 = int32(1)
	F_InitSuites(m, v250, v217+int32(6), l0, v285, l0, v285, v256, v260, v285, v254, l0, l0, v285, v285, l0, v264)
	mBase = m.M
	goto L74
L78:
	;
	v318 = int32(1)
	goto L66
L79:
	;
	if v292&int32(768) != 0 {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v299 != 0 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v304 != 0 {
		goto L87
	} else {
		goto L88
	}
L82:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	if v300 != 0 {
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 80, 4)))
	if v302 != 0 {
		goto L81
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v318 = int32(-317)
	goto L66
L87:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if v305 != 0 {
		goto L78
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 80, 4)))
	if v307 != 0 {
		goto L78
	} else {
		goto L91
	}
L90:
	;
	goto L89
L91:
	;
	v318 = int32(-317)
	goto L66
}
func F___intscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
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
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v112 int32
	_ = v112
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v149 int64
	_ = v149
	var v152 int32
	_ = v152
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int64
	_ = v269
	var v279 int64
	_ = v279
	var v280 int64
	_ = v280
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v339 int32
	_ = v339
	var v348 int64
	_ = v348
	var v353 int32
	_ = v353
	var v354 int64
	_ = v354
	var v355 int32
	_ = v355
	var v363 int64
	_ = v363
	var v366 int64
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int64
	_ = v380
	var v383 int32
	_ = v383
	var v385 int64
	_ = v385
	var v391 int64
	_ = v391
	var v392 int64
	_ = v392
	var v394 int64
	_ = v394
	var v397 int64
	_ = v397
	var v398 int64
	_ = v398
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v405 int64
	_ = v405
	var v412 int64
	_ = v412
	var v423 int64
	_ = v423
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int64
	_ = v476
	var v487 int64
	_ = v487
	var v488 int64
	_ = v488
	var v492 int32
	_ = v492
	var v495 int64
	_ = v495
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int64
	_ = v518
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int64
	_ = v529
	var v540 int32
	_ = v540
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v584 int64
	_ = v584
	var v588 int32
	_ = v588
	var v593 int64
	_ = v593
	var v596 int32
	_ = v596
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v613 int64
	_ = v613
	var v619 int64
	_ = v619
	v5 = int32(0)
	v6 = int64(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	if base.Ui32(int32(36)) < base.Ui32(l1) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v619
L2:
	;
	v593 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if int64(0) <= v593 {
		goto L152
	} else {
		goto L153
	}
L3:
	;
	v540 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528+int32(8960033))), 0, 1))))
	if base.Ui32(v525) <= base.Ui32(v540) {
		v584 = v529
		v588 = v70
		goto L2
	} else {
		goto L140
	}
L4:
	;
	if v289&(v289-int32(1)) != 0 {
		goto L92
	} else {
		goto L93
	}
L5:
	;
	v285 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4))) = int32(28)
	v619 = int64(0)
	goto L1
L6:
	;
	if l1 == int32(1) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	goto L10
L8:
	;
	if base.B2i32(l1 != int32(0))&base.B2i32(l1 != int32(16)) != 0 {
		goto L28
	} else {
		goto L29
	}
L9:
	;
	v69 = v48
	v70 = v5
	goto L8
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v37 != v38 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if v48 == int32(45) {
		goto L20
	} else {
		goto L21
	}
L12:
	;
	if base.Ui32(v48-int32(9)) < base.Ui32(int32(5)) {
		goto L10
	} else {
		goto L18
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v37 + int32(1)
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v48 = v43
	goto L12
L14:
	;
	goto L15
L15:
	;
	v44 = F___shgetc(m, l0)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int64(0)
L17:
	;
	v48 = v44
	goto L12
L18:
	;
	switch v48 - int32(32) {
	case 0:
		goto L10
	default:
		goto L9
	case 11, 13:
		goto L19
	}
L19:
	;
	goto L11
L20:
	;
	v59 = int32(-1)
	goto L22
L21:
	;
	v59 = int32(0)
	goto L22
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v60 != v61 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v60 + int32(1)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v69 = v66
	v70 = v59
	goto L8
L24:
	;
	goto L25
L25:
	;
	v67 = F___shgetc(m, l0)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v69 = v67
	v70 = v59
	goto L8
L27:
	;
	if v178 != int32(10) {
		v289 = v178
		v290 = v179
		goto L4
	} else {
		goto L67
	}
L28:
	;
	if l1 != 0 {
		goto L56
	} else {
		goto L57
	}
L29:
	;
	if v69 != int32(48) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v78 != v79 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if v87&int32(-33) == int32(88) {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v78 + int32(1)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))))
	v87 = v84
	goto L31
L33:
	;
	goto L34
L34:
	;
	v85 = F___shgetc(m, l0)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L16
	} else {
		goto L35
	}
L35:
	;
	v87 = v85
	goto L31
L36:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v92 != v93 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	if l1 != 0 {
		v178 = l1
		v179 = v87
		goto L27
	} else {
		goto L55
	}
L39:
	;
	v102 = int32(16)
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(8960033))), 0, 1))))
	if base.Ui32(v105) < base.Ui32(v102) {
		v289 = v102
		v290 = v101
		goto L4
	} else {
		goto L44
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v92 + int32(1)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	v101 = v98
	goto L39
L41:
	;
	goto L42
L42:
	;
	v99 = F___shgetc(m, l0)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L16
	} else {
		goto L43
	}
L43:
	;
	v101 = v99
	goto L39
L44:
	;
	v108 = int64(0)
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if v108 <= v109 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v126 - v127)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L52
L46:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v112 - int32(1)
	if l2 == int32(0) {
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	if l2 != 0 {
		v619 = v108
		goto L1
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v112 - int32(2)
	v619 = v108
	goto L1
L50:
	;
	goto L45
L51:
	;
	v619 = v108
	goto L1
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v131
	goto L51
L55:
	;
	v289 = int32(8)
	v290 = v87
	goto L4
L56:
	;
	v143 = l1
	goto L58
L57:
	;
	v143 = int32(10)
	goto L58
L58:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(8960033))), 0, 1))))
	if base.Ui32(v146) < base.Ui32(v143) {
		v178 = v143
		v179 = v69
		goto L27
	} else {
		goto L59
	}
L59:
	;
	v148 = int64(0)
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if v148 <= v149 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v152 - int32(1)
	goto L62
L61:
	;
	goto L62
L62:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v160 - v161)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L64
L63:
	;
	v175 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = int32(28)
	v619 = v148
	goto L1
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v165
	goto L63
L67:
	;
	v183 = v179 - int32(48)
	if base.Ui32(v183) <= base.Ui32(int32(9)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v189 = v183
	v191 = int32(0)
	goto L71
L69:
	;
	v224 = v183
	v227 = v6
	goto L70
L70:
	;
	if base.Ui32(int32(9)) < base.Ui32(v224) {
		v584 = v227
		v588 = v70
		goto L2
	} else {
		goto L79
	}
L71:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v201 != v202 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v224 = v217
	v227 = base.I64_extend_i32_u(v213)
	goto L70
L73:
	;
	v213 = v191*int32(10) + v189
	v217 = v210 - int32(48)
	if base.B2i32(base.Ui32(v213) < base.Ui32(int32(429496729)))&base.B2i32(base.Ui32(v217) <= base.Ui32(int32(9))) != 0 {
		v189 = v217
		v191 = v213
		goto L71
	} else {
		goto L78
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v201 + int32(1)
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 1))))
	v210 = v207
	goto L73
L75:
	;
	goto L76
L76:
	;
	v208 = F___shgetc(m, l0)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L16
	} else {
		goto L77
	}
L77:
	;
	v210 = v208
	goto L73
L78:
	;
	goto L72
L79:
	;
	v248 = v227 * int64(10)
	v249 = base.I64_extend_i32_u(v224)
	goto L80
L80:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v255 != v256 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	v525 = int32(10)
	v528 = v264
	v529 = v269
	goto L3
L82:
	;
	v266 = v264 - int32(48)
	v269 = v248 + v249
	if base.B2i32(base.Ui32(v266) <= base.Ui32(int32(9)))&base.B2i32(base.Ui64(v269) < base.Ui64(int64(1844674407370955162))) == int32(0) {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v255 + int32(1)
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v264 = v261
	goto L82
L84:
	;
	goto L85
L85:
	;
	v262 = F___shgetc(m, l0)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L16
	} else {
		goto L86
	}
L86:
	;
	v264 = v262
	goto L82
L87:
	;
	if base.Ui32(int32(9)) < base.Ui32(v266) {
		v584 = v269
		v588 = v70
		goto L2
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v279 = v269 * int64(10)
	v280 = base.I64_extend_i32_u(v266)
	if base.Ui64(v279) <= base.Ui64(v280^int64(-1)) {
		v248 = v279
		v249 = v280
		goto L80
	} else {
		goto L91
	}
L90:
	;
	v525 = int32(10)
	v528 = v264
	v529 = v269
	goto L3
L91:
	;
	goto L81
L92:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(8960033))), 0, 1))))
	if base.Ui32(v296) < base.Ui32(v289) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v289*int32(23))>>(uint(int32(5))%32))&int32(7))), 8960289, 1))))
	v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(8960033))), 0, 1))))
	if base.Ui32(v435) < base.Ui32(v289) {
		goto L118
	} else {
		goto L119
	}
L95:
	;
	v301 = int32(0)
	v305 = v296
	goto L98
L96:
	;
	v337 = v290
	v338 = v6
	v339 = v296
	goto L97
L97:
	;
	if base.Ui32(v289) <= base.Ui32(v339) {
		v525 = v289
		v528 = v337
		v529 = v338
		goto L3
	} else {
		goto L106
	}
L98:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v313 != v314 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v337 = v322
	v338 = base.I64_extend_i32_u(v324)
	v339 = v327
	goto L97
L100:
	;
	v324 = v305 + v289*v301
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(8960033))), 0, 1))))
	if base.B2i32(base.Ui32(v327) < base.Ui32(v289))&base.B2i32(base.Ui32(v324) < base.Ui32(int32(119304647))) != 0 {
		v301 = v324
		v305 = v327
		goto L98
	} else {
		goto L105
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v313 + int32(1)
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	v322 = v319
	goto L100
L102:
	;
	goto L103
L103:
	;
	v320 = F___shgetc(m, l0)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L16
	} else {
		goto L104
	}
L104:
	;
	v322 = v320
	goto L100
L105:
	;
	goto L99
L106:
	;
	v348 = base.I64_extend_i32_u(v289)
	v353 = v337
	v354 = v338
	v355 = v339
	goto L107
L107:
	;
	v363 = v354 * v348
	v366 = base.I64_extend_i32_u(v355) & int64(255)
	if base.Ui64(v366^int64(-1)) < base.Ui64(v363) {
		v525 = v289
		v528 = v353
		v529 = v354
		goto L3
	} else {
		goto L109
	}
L108:
	;
	v525 = v289
	v528 = v379
	v529 = v380
	goto L3
L109:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v370 != v371 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v380 = v363 + v366
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+int32(8960033))), 0, 1))))
	if base.Ui32(v289) <= base.Ui32(v383) {
		v525 = v289
		v528 = v379
		v529 = v380
		goto L3
	} else {
		goto L115
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v370 + int32(1)
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))))
	v379 = v376
	goto L110
L112:
	;
	goto L113
L113:
	;
	v377 = F___shgetc(m, l0)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L16
	} else {
		goto L114
	}
L114:
	;
	v379 = v377
	goto L110
L115:
	;
	v385 = int64(0)
	v391 = int64(32)
	v392 = int64(base.Ui64(v380) >> (uint(v391) % 64))
	v394 = int64(base.Ui64(v348) >> (uint(v391) % 64))
	v397 = int64(4294967295)
	v398 = v380 & v397
	v400 = v348 & v397
	v401 = v398 * v400
	v405 = int64(base.Ui64(v401)>>(uint(v391)%64)) + v398*v394
	v412 = v400*v392 + v405&v397
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v348*v385 + v385*v380 + v392*v394 + int64(base.Ui64(v405)>>(uint(v391)%64)) + int64(base.Ui64(v412)>>(uint(v391)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v401&v397 | v412<<(uint(v391)%64)
	goto L116
L116:
	;
	v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	if v423 == int64(0) {
		v353 = v379
		v354 = v380
		v355 = v383
		goto L107
	} else {
		goto L117
	}
L117:
	;
	goto L108
L118:
	;
	v439 = v435
	v443 = v5
	goto L121
L119:
	;
	v473 = v435
	v475 = v290
	v476 = v6
	goto L120
L120:
	;
	if base.Ui32(v289) <= base.Ui32(v473) {
		v525 = v289
		v528 = v475
		v529 = v476
		goto L3
	} else {
		goto L129
	}
L121:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v451 != v452 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v473 = v465
	v475 = v460
	v476 = base.I64_extend_i32_u(v462)
	goto L120
L123:
	;
	v461 = v443 << (uint(v432) % 32)
	v462 = v439 | v461
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+int32(8960033))), 0, 1))))
	if base.B2i32(base.Ui32(v465) < base.Ui32(v289))&base.B2i32(base.Ui32(v461) < base.Ui32(int32(134217728))) != 0 {
		v439 = v465
		v443 = v462
		goto L121
	} else {
		goto L128
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v451 + int32(1)
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
	v460 = v457
	goto L123
L125:
	;
	goto L126
L126:
	;
	v458 = F___shgetc(m, l0)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L16
	} else {
		goto L127
	}
L127:
	;
	v460 = v458
	goto L123
L128:
	;
	goto L122
L129:
	;
	v487 = base.I64_extend_i32_u(v432)
	v488 = int64(base.Ui64(int64(-1)) >> (uint(v487) % 64))
	if base.Ui64(v488) < base.Ui64(v476) {
		v525 = v289
		v528 = v475
		v529 = v476
		goto L3
	} else {
		goto L130
	}
L130:
	;
	v492 = v473
	v495 = v476
	goto L131
L131:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v507 != v508 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	v525 = v289
	v528 = v516
	v529 = v518
	goto L3
L133:
	;
	v518 = v495<<(uint(v487)%64) | base.I64_extend_i32_u(v492)&int64(255)
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(8960033))), 0, 1))))
	if base.Ui32(v289) <= base.Ui32(v521) {
		v525 = v289
		v528 = v516
		v529 = v518
		goto L3
	} else {
		goto L138
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v507 + int32(1)
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))))
	v516 = v513
	goto L133
L135:
	;
	goto L136
L136:
	;
	v514 = F___shgetc(m, l0)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L16
	} else {
		goto L137
	}
L137:
	;
	v516 = v514
	goto L133
L138:
	;
	if base.Ui64(v518) <= base.Ui64(v488) {
		v492 = v521
		v495 = v518
		goto L131
	} else {
		goto L139
	}
L139:
	;
	goto L132
L140:
	;
	goto L141
L141:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v556 != v557 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v570 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 4))) = int32(68)
	if l3&int64(1) == int64(0) {
		goto L149
	} else {
		goto L150
	}
L143:
	;
	v568 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565+int32(8960033))), 0, 1))))
	if base.Ui32(v568) < base.Ui32(v525) {
		goto L141
	} else {
		goto L148
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v556 + int32(1)
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 1))))
	v565 = v562
	goto L143
L145:
	;
	goto L146
L146:
	;
	v563 = F___shgetc(m, l0)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L16
	} else {
		goto L147
	}
L147:
	;
	v565 = v563
	goto L143
L148:
	;
	goto L142
L149:
	;
	v578 = v70
	goto L151
L150:
	;
	v578 = int32(0)
	goto L151
L151:
	;
	v584 = l3
	v588 = v578
	goto L2
L152:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v596 - int32(1)
	goto L154
L153:
	;
	goto L154
L154:
	;
	if base.Ui64(v584) < base.Ui64(l3) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v613 = base.I64_extend_i32_s(v588)
	v619 = v584 ^ v613 - v613
	goto L1
L156:
	;
	if base.I32_wrap_i64(l3)&int32(1) != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	if base.Ui64(v584) <= base.Ui64(l3) {
		goto L155
	} else {
		goto L160
	}
L158:
	;
	if v588 != 0 {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v604 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4))) = int32(68)
	v619 = l3 - int64(1)
	goto L1
L160:
	;
	v610 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4))) = int32(68)
	v619 = l3
	goto L1
}
func F_inet_pton(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v329 int32
	_ = v329
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v628 int32
	_ = v628
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	switch l0 - int32(1) {
	case 0:
		goto L4
	case 1:
		goto L2
	default:
		goto L3
	}
L1:
	;
	return v628
L2:
	;
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v186 == int32(58) {
		goto L56
	} else {
		goto L57
	}
L3:
	;
	v181 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = int32(5)
	return int32(-1)
L4:
	;
	v14 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v16 = v14 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v16) {
		v628 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v19-int32(48)) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v46 = v16
	v48 = int32(1)
	goto L8
L7:
	;
	if v14 == int32(48) {
		v628 = v4
		goto L1
	} else {
		goto L9
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v46)
	v50 = l1 + v48
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v51 != int32(46) {
		v628 = v4
		goto L1
	} else {
		goto L17
	}
L9:
	;
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v28 = int32(48)
	v29 = v27 - v28
	v30 = int32(10)
	v34 = v16*v30 + v19 - v28
	v39 = base.B2i32(base.Ui32(v29) < base.Ui32(v30))
	if base.Ui32(v29) < base.Ui32(v30) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v40 = v29 + v34*v30
	goto L12
L11:
	;
	v40 = v34
	goto L12
L12:
	;
	if base.Ui32(int32(255)) < base.Ui32(v40) {
		v628 = v4
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if base.Ui32(v29) < base.Ui32(v30) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v45 = int32(3)
	goto L16
L15:
	;
	v45 = int32(2)
	goto L16
L16:
	;
	v46 = v40
	v48 = v45
	goto L8
L17:
	;
	v55 = v50 + int32(1)
	v56 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v58 = v56 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v58) {
		v628 = v4
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v61-int32(48)) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v89 = v58
	v90 = int32(1)
	goto L21
L20:
	;
	if v56 == int32(48) {
		v628 = v4
		goto L1
	} else {
		goto L22
	}
L21:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v89)
	v92 = v90 + v55
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v93 != int32(46) {
		v628 = v4
		goto L1
	} else {
		goto L30
	}
L22:
	;
	v69 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))))
	v70 = int32(48)
	v71 = v69 - v70
	v72 = int32(10)
	v76 = v58*v72 + v61 - v70
	v81 = base.B2i32(base.Ui32(v71) < base.Ui32(v72))
	if base.Ui32(v71) < base.Ui32(v72) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v82 = v71 + v76*v72
	goto L25
L24:
	;
	v82 = v76
	goto L25
L25:
	;
	if base.Ui32(int32(255)) < base.Ui32(v82) {
		v628 = v4
		goto L1
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v71) < base.Ui32(v72) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v87 = int32(3)
	goto L29
L28:
	;
	v87 = int32(2)
	goto L29
L29:
	;
	v89 = v82
	v90 = v87
	goto L21
L30:
	;
	v97 = v92 + int32(1)
	v98 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	v100 = v98 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v100) {
		v628 = v4
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v103-int32(48)) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v131 = v100
	v132 = int32(1)
	goto L34
L33:
	;
	if v98 == int32(48) {
		v628 = v4
		goto L1
	} else {
		goto L35
	}
L34:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v131)
	v134 = v132 + v97
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	if v135 != int32(46) {
		v628 = v4
		goto L1
	} else {
		goto L43
	}
L35:
	;
	v111 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 3, 1))))
	v112 = int32(48)
	v113 = v111 - v112
	v114 = int32(10)
	v118 = v100*v114 + v103 - v112
	v123 = base.B2i32(base.Ui32(v113) < base.Ui32(v114))
	if base.Ui32(v113) < base.Ui32(v114) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v124 = v113 + v118*v114
	goto L38
L37:
	;
	v124 = v118
	goto L38
L38:
	;
	if base.Ui32(int32(255)) < base.Ui32(v124) {
		v628 = v4
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(v113) < base.Ui32(v114) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v129 = int32(3)
	goto L42
L41:
	;
	v129 = int32(2)
	goto L42
L42:
	;
	v131 = v124
	v132 = v129
	goto L34
L43:
	;
	v139 = v134 + int32(1)
	v140 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v142 = v140 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v142) {
		v628 = v4
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 2, 1))))
	if base.Ui32(v146-int32(48)) <= base.Ui32(int32(9)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if v140 == int32(48) {
		v628 = v4
		goto L1
	} else {
		goto L48
	}
L46:
	;
	v173 = v142
	v174 = int32(1)
	goto L47
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v173)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v174)), 0, 1))))
	return base.B2i32(v177 == int32(0))
L48:
	;
	v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 3, 1))))
	v154 = int32(48)
	v155 = v153 - v154
	v156 = int32(10)
	v160 = v142*v156 + v146 - v154
	v165 = base.B2i32(base.Ui32(v155) < base.Ui32(v156))
	if base.Ui32(v155) < base.Ui32(v156) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v166 = v155 + v160*v156
	goto L51
L50:
	;
	v166 = v160
	goto L51
L51:
	;
	if base.Ui32(int32(255)) < base.Ui32(v166) {
		v628 = v4
		goto L1
	} else {
		goto L52
	}
L52:
	;
	if base.Ui32(v155) < base.Ui32(v156) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v171 = int32(3)
	goto L55
L54:
	;
	v171 = int32(2)
	goto L55
L55:
	;
	v173 = v166
	v174 = v171
	goto L47
L56:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v189 != int32(58) {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v196 = l1
	goto L58
L58:
	;
	v199 = int32(0)
	v200 = v196
	v202 = v186
	v206 = int32(-1)
	goto L62
L59:
	;
	return int32(0)
L60:
	;
	goto L61
L61:
	;
	v196 = l1 + int32(1)
	goto L58
L62:
	;
	v211 = int32(0)
	if base.B2i32(v202&int32(255) == int32(58))&base.B2i32(v206 < v211) == v211 {
		goto L72
	} else {
		goto L73
	}
L63:
	;
	v455 = int32(0)
	v456 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	v458 = v456 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v458) {
		v628 = v455
		goto L1
	} else {
		goto L115
	}
L64:
	;
	goto L63
L65:
	;
	v199 = v199 + int32(1)
	v200 = v450
	v202 = v449
	v206 = v452
	goto L62
L66:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 1, 1))))
	v449 = v448
	v450 = v318 + int32(1)
	v452 = v206
	goto L65
L67:
	;
	if v348 < int32(0) {
		goto L104
	} else {
		goto L105
	}
L68:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11|v199&int32(7)<<(uint(int32(1))%32))), 0, 2))) = uint16(v308)
	v318 = v200 + v311
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	if v319 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L69:
	;
	v266 = int32(4)
	v268 = v265 + v229<<(uint(v266)%32)
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 2, 1))))
	v273 = v271 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v273) {
		goto L87
	} else {
		goto L88
	}
L70:
	;
	v265 = v236 - int32(87)
	goto L69
L71:
	;
	return int32(0)
L72:
	;
	v216 = base.I32_extend8_s(v202)
	v218 = v216 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v218) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v242 = int32(1)
	v248 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11|v199&int32(7)<<(uint(v242)%32))), 0, 2))) = uint16(v248)
	v251 = v200 + v242
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1, 1))))
	if v252 == v248 {
		goto L81
	} else {
		goto L82
	}
L75:
	;
	v222 = v216 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v222-int32(97)) {
		goto L71
	} else {
		goto L78
	}
L76:
	;
	v229 = v218
	goto L77
L77:
	;
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1, 1))))
	v232 = v230 - int32(48)
	if base.Ui32(v232) < base.Ui32(int32(10)) {
		v265 = v232
		goto L69
	} else {
		goto L79
	}
L78:
	;
	v229 = v222 - int32(87)
	goto L77
L79:
	;
	v236 = v230 | int32(32)
	if base.Ui32(v236-int32(97)) <= base.Ui32(int32(5)) {
		goto L70
	} else {
		goto L80
	}
L80:
	;
	v308 = v229
	v311 = int32(1)
	goto L68
L81:
	;
	v343 = v199
	v344 = v251
	v347 = v242
	v348 = v199
	goto L67
L82:
	;
	goto L83
L83:
	;
	if v199 != int32(7) {
		v449 = v252
		v450 = v251
		v452 = v199
		goto L65
	} else {
		goto L84
	}
L84:
	;
	goto L71
L85:
	;
	v308 = v286
	v311 = int32(3)
	goto L68
L86:
	;
	v308 = v268
	v311 = int32(2)
	goto L68
L87:
	;
	v277 = v271 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v277-int32(97)) {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	v285 = v273
	goto L89
L89:
	;
	v286 = v268<<(uint(v266)%32) + v285
	v289 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 3, 1))))
	v291 = v289 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v291) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v285 = v277 - int32(87)
	goto L89
L91:
	;
	v295 = v289 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v295-int32(97)) {
		goto L85
	} else {
		goto L94
	}
L92:
	;
	v303 = v291
	goto L93
L93:
	;
	v308 = v286<<(uint(int32(4))%32) + v303
	v311 = int32(4)
	goto L68
L94:
	;
	v303 = v295 - int32(87)
	goto L93
L95:
	;
	v322 = int32(1)
	if int32(0) <= v206 {
		v343 = v199
		v344 = v200
		v347 = v322
		v348 = v206
		goto L67
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v329 = int32(0)
	if v199 == int32(7) {
		v628 = v329
		goto L1
	} else {
		goto L100
	}
L98:
	;
	if v199 == int32(7) {
		v343 = v199
		v344 = v200
		v347 = v322
		v348 = v206
		goto L67
	} else {
		goto L99
	}
L99:
	;
	return int32(0)
L100:
	;
	if v319 == int32(58) {
		goto L66
	} else {
		goto L101
	}
L101:
	;
	if v319 != int32(46) {
		v628 = v329
		goto L1
	} else {
		goto L102
	}
L102:
	;
	if base.B2i32(v206 < int32(0))&base.B2i32(base.Ui32(v199) <= base.Ui32(int32(5))) != 0 {
		v628 = v329
		goto L1
	} else {
		goto L103
	}
L103:
	;
	v343 = v199 + int32(1)
	v344 = v200
	v347 = v329
	v348 = v206
	goto L67
L104:
	;
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v387 = int32(8)
	v391 = v386<<(uint(v387)%32) | int32(base.Ui32(v386)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v391)
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
	v398 = v393<<(uint(v387)%32) | int32(base.Ui32(v393)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v398)
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))))
	v405 = v400<<(uint(v387)%32) | int32(base.Ui32(v400)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v405)
	v407 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))))
	v412 = v407<<(uint(v387)%32) | int32(base.Ui32(v407)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 2))) = uint16(v412)
	v414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 2))))
	v419 = v414<<(uint(v387)%32) | int32(base.Ui32(v414)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v419)
	v421 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10, 2))))
	v426 = v421<<(uint(v387)%32) | int32(base.Ui32(v421)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))) = uint16(v426)
	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 2))))
	v433 = v428<<(uint(v387)%32) | int32(base.Ui32(v428)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 2))) = uint16(v433)
	v435 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))))
	v440 = v435<<(uint(v387)%32) | int32(base.Ui32(v435)>>(uint(v387)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 14, 2))) = uint16(v440)
	if v347 == int32(0) {
		goto L64
	} else {
		goto L114
	}
L105:
	;
	v355 = (v343-v348)<<(uint(int32(1))%32) + int32(2)
	if v355 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v356 = int32(1)
	v358 = v11 + v348<<(uint(v356)%32)
	base.MemoryCopy(m, v358-v343<<(uint(v356)%32)+int32(14), v358, v355)
	goto L108
L107:
	;
	goto L108
L108:
	;
	if int32(6) < v343 {
		goto L104
	} else {
		goto L109
	}
L109:
	;
	v368 = int32(1)
	v370 = int32(7) - v343
	if v370 <= v368 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v373 = v368
	goto L112
L111:
	;
	v373 = v370
	goto L112
L112:
	;
	v375 = v373 << (uint(int32(1)) % 32)
	if v375 == int32(0) {
		goto L104
	} else {
		goto L113
	}
L113:
	;
	base.MemoryFill(m, v11+v348<<(uint(int32(1))%32), int32(0), v375)
	goto L104
L114:
	;
	return int32(1)
L115:
	;
	v461 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v461-int32(48)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v488 = v458
	v490 = int32(1)
	goto L118
L117:
	;
	if v456 == int32(48) {
		v628 = v455
		goto L1
	} else {
		goto L119
	}
L118:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))) = uint8(v488)
	v492 = v344 + v490
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	if v493 != int32(46) {
		v628 = v455
		goto L1
	} else {
		goto L127
	}
L119:
	;
	v469 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 2, 1))))
	v470 = int32(48)
	v471 = v469 - v470
	v472 = int32(10)
	v476 = v458*v472 + v461 - v470
	v481 = base.B2i32(base.Ui32(v471) < base.Ui32(v472))
	if base.Ui32(v471) < base.Ui32(v472) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v482 = v471 + v476*v472
	goto L122
L121:
	;
	v482 = v476
	goto L122
L122:
	;
	if base.Ui32(int32(255)) < base.Ui32(v482) {
		v628 = v455
		goto L1
	} else {
		goto L123
	}
L123:
	;
	if base.Ui32(v471) < base.Ui32(v472) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v487 = int32(3)
	goto L126
L125:
	;
	v487 = int32(2)
	goto L126
L126:
	;
	v488 = v482
	v490 = v487
	goto L118
L127:
	;
	v497 = v492 + int32(1)
	v498 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))))
	v500 = v498 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v500) {
		v628 = v455
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v503 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v503-int32(48)) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v531 = v500
	v532 = int32(1)
	goto L131
L130:
	;
	if v498 == int32(48) {
		v628 = v455
		goto L1
	} else {
		goto L132
	}
L131:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 13, 1))) = uint8(v531)
	v534 = v532 + v497
	v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 1))))
	if v535 != int32(46) {
		v628 = v455
		goto L1
	} else {
		goto L140
	}
L132:
	;
	v511 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 3, 1))))
	v512 = int32(48)
	v513 = v511 - v512
	v514 = int32(10)
	v518 = v500*v514 + v503 - v512
	v523 = base.B2i32(base.Ui32(v513) < base.Ui32(v514))
	if base.Ui32(v513) < base.Ui32(v514) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v524 = v513 + v518*v514
	goto L135
L134:
	;
	v524 = v518
	goto L135
L135:
	;
	if base.Ui32(int32(255)) < base.Ui32(v524) {
		v628 = v455
		goto L1
	} else {
		goto L136
	}
L136:
	;
	if base.Ui32(v513) < base.Ui32(v514) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v529 = int32(3)
	goto L139
L138:
	;
	v529 = int32(2)
	goto L139
L139:
	;
	v531 = v524
	v532 = v529
	goto L131
L140:
	;
	v539 = v534 + int32(1)
	v540 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 1))))
	v542 = v540 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v542) {
		v628 = v455
		goto L1
	} else {
		goto L141
	}
L141:
	;
	v545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v545-int32(48)) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v573 = v542
	v574 = int32(1)
	goto L144
L143:
	;
	if v540 == int32(48) {
		v628 = v455
		goto L1
	} else {
		goto L145
	}
L144:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 14, 1))) = uint8(v573)
	v576 = v574 + v539
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))))
	if v577 != int32(46) {
		v628 = v455
		goto L1
	} else {
		goto L153
	}
L145:
	;
	v553 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 3, 1))))
	v554 = int32(48)
	v555 = v553 - v554
	v556 = int32(10)
	v560 = v542*v556 + v545 - v554
	v565 = base.B2i32(base.Ui32(v555) < base.Ui32(v556))
	if base.Ui32(v555) < base.Ui32(v556) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v566 = v555 + v560*v556
	goto L148
L147:
	;
	v566 = v560
	goto L148
L148:
	;
	if base.Ui32(int32(255)) < base.Ui32(v566) {
		v628 = v455
		goto L1
	} else {
		goto L149
	}
L149:
	;
	if base.Ui32(v555) < base.Ui32(v556) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v571 = int32(3)
	goto L152
L151:
	;
	v571 = int32(2)
	goto L152
L152:
	;
	v573 = v566
	v574 = v571
	goto L144
L153:
	;
	v581 = v576 + int32(1)
	v582 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 0, 1))))
	v584 = v582 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v584) {
		v628 = v455
		goto L1
	} else {
		goto L154
	}
L154:
	;
	v588 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 2, 1))))
	if base.Ui32(v588-int32(48)) <= base.Ui32(int32(9)) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	if v582 == int32(48) {
		v628 = v455
		goto L1
	} else {
		goto L158
	}
L156:
	;
	v615 = v584
	v616 = int32(1)
	goto L157
L157:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 15, 1))) = uint8(v615)
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581+v616)), 0, 1))))
	v628 = base.B2i32(v619 == int32(0))
	goto L1
L158:
	;
	v595 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 3, 1))))
	v596 = int32(48)
	v597 = v595 - v596
	v598 = int32(10)
	v602 = v584*v598 + v588 - v596
	v607 = base.B2i32(base.Ui32(v597) < base.Ui32(v598))
	if base.Ui32(v597) < base.Ui32(v598) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v608 = v597 + v602*v598
	goto L161
L160:
	;
	v608 = v602
	goto L161
L161:
	;
	if base.Ui32(int32(255)) < base.Ui32(v608) {
		v628 = v455
		goto L1
	} else {
		goto L162
	}
L162:
	;
	if base.Ui32(v597) < base.Ui32(v598) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v613 = int32(3)
	goto L165
L164:
	;
	v613 = int32(2)
	goto L165
L165:
	;
	v615 = v608
	v616 = v613
	goto L157
}
func F_inflateEnd(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	v5 = int32(-2)
	if l0 == int32(0) {
		v41 = v5
		return v41
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v8 == int32(0) {
			v41 = v5
			return v41
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			if v11 == int32(0) {
				v41 = v5
				return v41
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
				if v14 == int32(0) {
					v41 = v5
					return v41
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
					if v17 != l0 {
						v41 = v5
						return v41
					} else {
						v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
						if base.Ui32(int32(31)) < base.Ui32(v19-int32(16180)) {
							v41 = v5
							return v41
						} else {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
							if v24 != 0 {
								v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								m.T0[v11].(func(*base.Module, int32, int32))(m, v25, v24)
								mBase = m.M
								v29 = m.ExcPending
								if v29 != 0 {
									return int32(0)
								} else {
									v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
									v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
									v32 = v31
									v33 = v30
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
									m.T0[v33].(func(*base.Module, int32, int32))(m, v34, v32)
									mBase = m.M
									v36 = m.ExcPending
									if v36 != 0 {
										return int32(0)
									} else {
										v37 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v37
										v41 = v37
										return v41
									}
								}
							} else {
								v32 = v14
								v33 = v11
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								m.T0[v33].(func(*base.Module, int32, int32))(m, v34, v32)
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return int32(0)
								} else {
									v37 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v37
									v41 = v37
									return v41
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_init_alloc_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = int64(137438953472)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v13 = int32(base.Ui32(l4) >> (uint(int32(16)) % 32))
	v15 = v13 & int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 2))) = uint16(v15)
	v17 = int32(256)
	if base.Ui32(l2) <= base.Ui32(v17) {
		v20 = v17
	} else {
		v20 = l2
	}
	if v13&int32(2) != 0 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519688, 0, 4)))
		v28 = int32(0)
		v29 = v28 - v24
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = (v20 + v24 - int32(1)) & v29
		if l3 == v28 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = l0
			v85 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v85)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v85
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = l0
			v35 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v35)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v35
			v44 = (l3 + v24 - int32(1)) & v29
			if v44 == v35 {
				return
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519688, 0, 4)))
				v52 = int32(0)
				v54 = (v44 + v48 - int32(1)) & (v52 - v48)
				v56 = F_my_virtual_mem_commit(m, v52, v54)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return
				} else {
					if v56 != 0 {
						v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 26, 2))))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
						m.T0[v96].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(v54), v92&int32(1))
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v56
							v137 = v54
							v138 = v56
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v137
							v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137 - int32(16)
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(0)
							return
						}
					} else {
						v58 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v58
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v58
						return
					}
				}
			}
		}
	} else {
		v63 = v20 - int32(33)
		v66 = int32(base.Ui32(v63)>>(uint(int32(1))%32)) | v63
		v69 = int32(base.Ui32(v66)>>(uint(int32(2))%32)) | v66
		v72 = int32(base.Ui32(v69)>>(uint(int32(4))%32)) | v69
		v75 = int32(base.Ui32(v72)>>(uint(int32(8))%32)) | v72
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(base.Ui32(v75)>>(uint(int32(16))%32)) | v75 - int32(31)
		if l3 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = l0
			v102 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v102)
			v104 = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v104
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v102
			v109 = l3 - int32(33)
			v112 = int32(base.Ui32(v109)>>(uint(int32(1))%32)) | v109
			v115 = int32(base.Ui32(v112)>>(uint(int32(2))%32)) | v112
			v118 = int32(base.Ui32(v115)>>(uint(v104)%32)) | v115
			v121 = int32(base.Ui32(v118)>>(uint(int32(8))%32)) | v118
			v126 = int32(base.Ui32(v121)>>(uint(int32(16))%32)) | v121 - int32(31)
			if v126 == v102 {
				return
			} else {
				v131 = F_my_malloc(m, v126, l4&int32(65536))
				mBase = m.M
				v132 = m.ExcPending
				if v132 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v131
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v131
					if v131 == int32(0) {
					} else {
						v137 = v126
						v138 = v131
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4))) = v137
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4))) = v137 - int32(16)
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(0)
					}
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = l0
			v85 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v85)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v85
			return
		}
	}
}
func F_internal_memalign(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var __phi219 int32
	_ = __phi219
	var v220 int32
	_ = v220
	var __phi220 int32
	_ = __phi220
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var __phi379 int32
	_ = __phi379
	var v380 int32
	_ = v380
	var __phi380 int32
	_ = __phi380
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v534 int32
	_ = v534
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v595 int32
	_ = v595
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var __phi704 int32
	_ = __phi704
	var v705 int32
	_ = v705
	var __phi705 int32
	_ = __phi705
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v737 int32
	_ = v737
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v785 int32
	_ = v785
	var v791 int32
	_ = v791
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var __phi864 int32
	_ = __phi864
	var v865 int32
	_ = v865
	var __phi865 int32
	_ = __phi865
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v889 int32
	_ = v889
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v946 int32
	_ = v946
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v965 int32
	_ = v965
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1002 int32
	_ = v1002
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1019 int32
	_ = v1019
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1057 int32
	_ = v1057
	var v1062 int32
	_ = v1062
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1080 int32
	_ = v1080
	var v1111 int32
	_ = v1111
	var v1115 int32
	_ = v1115
	v8 = int32(16)
	if base.Ui32(l0) <= base.Ui32(v8) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(int32(-64)-v28) <= base.Ui32(l1) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v11 = v8
	goto L4
L3:
	;
	v11 = l0
	goto L4
L4:
	;
	if v11&(v11-int32(1)) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v28 = v11
	goto L1
L6:
	;
	goto L7
L7:
	;
	v21 = int32(32)
	goto L8
L8:
	;
	if base.Ui32(v21) < base.Ui32(v11) {
		v21 = v21 << (uint(int32(1)) % 32)
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v28 = v21
	goto L1
L10:
	;
	goto L9
L11:
	;
	v38 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(48)
	return int32(0)
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(l1) < base.Ui32(int32(11)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v50 = int32(16)
	goto L16
L15:
	;
	v50 = (l1 + int32(19)) & int32(-16)
	goto L16
L16:
	;
	v54 = F_dlmalloc(m, v28+v50+int32(12))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	if v54 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	goto L21
L21:
	;
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v63&int32(2) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v107 = v54 - int32(8)
	if (v28-int32(1))&v54 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L23:
	;
	v68 = int32(0)
	v71 = base.AtomicRmwXchg32(m, v68, int32(18771852), int32(1))
	if v71 == v68 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v78 = int32(1)
	goto L25
L25:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771852, 0, 4)))
	if v83 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v86 = int32(0)
	v89 = base.AtomicRmwXchg32(m, v86, int32(18771852), int32(1))
	if v89 == v86 {
		goto L22
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	if v78&int32(63) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L29
L31:
	;
	F_sched_yield(m)
	mBase = m.M
	goto L33
L32:
	;
	goto L33
L33:
	;
	v78 = v78 + int32(1)
	goto L25
L34:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4, 4)))
	if v625&int32(3) == int32(0) {
		goto L154
	} else {
		goto L155
	}
L35:
	;
	v620 = v107
	goto L34
L36:
	;
	goto L37
L37:
	;
	v114 = v54 - int32(4)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v121 = int32(0)
	v125 = (v28+v54-int32(1))&(v121-v28) - int32(8)
	if base.Ui32(v125-v107) <= base.Ui32(int32(15)) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v130 = v28
	goto L40
L39:
	;
	v130 = v121
	goto L40
L40:
	;
	v131 = v125 + v130
	v132 = v131 - v107
	v133 = v115&int32(-8) - v132
	if v115&int32(3) == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v133
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v139 + v132
	v620 = v131
	goto L34
L42:
	;
	goto L43
L43:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
	v143 = int32(1)
	v146 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4))) = v133 | v142&v143 | v146
	v149 = v131 + v133
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = v150 | v143
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v132 | v154&v143 | v146
	v161 = v132 + v107
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v162 | v143
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v174&v143 != 0 {
		v291 = v107
		v292 = v132
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v620 = v131
	goto L34
L45:
	;
	goto L44
L46:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	if v300&int32(2) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L47:
	;
	if v174&int32(2) == int32(0) {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	v182 = v181 + v132
	v183 = v107 - v181
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v183 != v185 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	if v201 == int32(0) {
		v291 = v183
		v292 = v182
		goto L46
	} else {
		goto L71
	}
L50:
	;
	v252 = int32(0)
	goto L49
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4))) = v190
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4))) = v187
	v291 = v183
	v292 = v182
	goto L46
L52:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4)))
	if base.Ui32(v181) <= base.Ui32(int32(255)) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	v234 = int32(3)
	if v233&v234 != v234 {
		v291 = v183
		v292 = v182
		goto L46
	} else {
		goto L70
	}
L55:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	if v187 != v190 {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 24, 4)))
	if v183 != v187 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v192 = int32(18771404)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v194 & base.I32_rotl(int32(-2), int32(base.Ui32(v181)>>(uint(int32(3))%32)))
	v291 = v183
	v292 = v182
	goto L46
L59:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 4))) = v203
	v252 = v187
	goto L49
L60:
	;
	goto L61
L61:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 20, 4)))
	if v206 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v214 = v206
	v215 = v183 + int32(20)
	goto L64
L63:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16, 4)))
	if v209 == int32(0) {
		goto L50
	} else {
		goto L65
	}
L64:
	;
	__phi219 = v214
	__phi220 = v215
	v219 = __phi219
	v220 = __phi220
	goto L66
L65:
	;
	v214 = v209
	v215 = v183 + int32(16)
	goto L64
L66:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 20, 4)))
	if v227 != 0 {
		__phi219 = v227
		__phi220 = v219 + int32(20)
		v219 = __phi219
		v220 = __phi220
		goto L66
	} else {
		goto L68
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = int32(0)
	v252 = v219
	goto L49
L68:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 16, 4)))
	if v230 != 0 {
		__phi219 = v230
		__phi220 = v219 + int32(16)
		v219 = __phi219
		v220 = __phi220
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v233 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4))) = v182 | int32(1)
	goto L44
L71:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 28, 4)))
	v263 = v261 << (uint(int32(2)) % 32)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 18771708, 4)))
	if v264 == v183 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 24, 4))) = v201
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16, 4)))
	if v283 != 0 {
		goto L82
	} else {
		goto L83
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(18771708))), 0, 4))) = v252
	if v252 != 0 {
		goto L72
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4)))
	if v183 == v276 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v269 = int32(18771408)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v271 & base.I32_rotl(int32(-2), v261)
	v291 = v183
	v292 = v182
	goto L46
L77:
	;
	if v252 == int32(0) {
		v291 = v183
		v292 = v182
		goto L46
	} else {
		goto L81
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4))) = v252
	goto L77
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 20, 4))) = v252
	goto L77
L81:
	;
	goto L72
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 24, 4))) = v252
	goto L84
L83:
	;
	goto L84
L84:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 20, 4)))
	if v286 == int32(0) {
		v291 = v183
		v292 = v182
		goto L46
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 20, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 24, 4))) = v252
	v291 = v183
	v292 = v182
	goto L46
L86:
	;
	if base.Ui32(v461) <= base.Ui32(int32(255)) {
		goto L133
	} else {
		goto L134
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v344)), 0, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4))) = v344 | int32(1)
	if v291 != v328 {
		v461 = v344
		goto L86
	} else {
		goto L132
	}
L88:
	;
	if v361 == int32(0) {
		goto L87
	} else {
		goto L117
	}
L89:
	;
	v404 = int32(0)
	goto L88
L90:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	if v306 == v161 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v300 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v292)), 0, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4))) = v292 | int32(1)
	v461 = v292
	goto L86
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v291
	v310 = int32(18771416)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	v313 = v312 + v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4))) = v313 | int32(1)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v291 != v319 {
		goto L45
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v328 == v161 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v322 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v322
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v322
	goto L44
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v291
	v332 = int32(18771412)
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	v335 = v334 + v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 4, 4))) = v335 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v335)), 0, 4))) = v335
	goto L44
L98:
	;
	goto L99
L99:
	;
	v344 = v300&int32(-8) + v292
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 4)))
	if base.Ui32(v300) <= base.Ui32(int32(255)) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	if v348 == v345 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 24, 4)))
	if v345 != v161 {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v350 = int32(18771404)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v352 & base.I32_rotl(int32(-2), int32(base.Ui32(v300)>>(uint(int32(3))%32)))
	goto L87
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 8, 4))) = v348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 12, 4))) = v345
	goto L87
L106:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 12, 4))) = v345
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 8, 4))) = v363
	v404 = v345
	goto L88
L107:
	;
	goto L108
L108:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 20, 4)))
	if v366 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v374 = v366
	v375 = v161 + int32(20)
	goto L111
L110:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4)))
	if v369 == int32(0) {
		goto L89
	} else {
		goto L112
	}
L111:
	;
	__phi379 = v374
	__phi380 = v375
	v379 = __phi379
	v380 = __phi380
	goto L113
L112:
	;
	v374 = v369
	v375 = v161 + int32(16)
	goto L111
L113:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 20, 4)))
	if v387 != 0 {
		__phi379 = v387
		__phi380 = v379 + int32(20)
		v379 = __phi379
		v380 = __phi380
		goto L113
	} else {
		goto L115
	}
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4))) = int32(0)
	v404 = v379
	goto L88
L115:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 16, 4)))
	if v390 != 0 {
		__phi379 = v390
		__phi380 = v379 + int32(16)
		v379 = __phi379
		v380 = __phi380
		goto L113
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 28, 4)))
	v415 = v413 << (uint(int32(2)) % 32)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 18771708, 4)))
	if v416 == v161 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 24, 4))) = v361
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4)))
	if v435 != 0 {
		goto L128
	} else {
		goto L129
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(18771708))), 0, 4))) = v404
	if v404 != 0 {
		goto L118
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 16, 4)))
	if v161 == v428 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v421 = int32(18771408)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v423 & base.I32_rotl(int32(-2), v413)
	goto L87
L123:
	;
	if v404 == int32(0) {
		goto L87
	} else {
		goto L127
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 16, 4))) = v404
	goto L123
L125:
	;
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 20, 4))) = v404
	goto L123
L127:
	;
	goto L118
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 16, 4))) = v435
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 24, 4))) = v404
	goto L130
L129:
	;
	goto L130
L130:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 20, 4)))
	if v438 == int32(0) {
		goto L87
	} else {
		goto L131
	}
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 20, 4))) = v438
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 24, 4))) = v404
	goto L87
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v344
	goto L44
L133:
	;
	v474 = v461&int32(-8) + int32(18771444)
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	v480 = int32(1) << (uint(int32(base.Ui32(v461)>>(uint(int32(3))%32))) % 32)
	if v476&v480 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L134:
	;
	goto L135
L135:
	;
	if base.Ui32(v461) <= base.Ui32(int32(16777215)) {
		goto L140
	} else {
		goto L141
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 12, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 8, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4))) = v474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4))) = v488
	goto L44
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v480 | v476
	v488 = v474
	goto L136
L138:
	;
	goto L139
L139:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 8, 4)))
	v488 = v487
	goto L136
L140:
	;
	v496 = int32(8)
	v497 = int32(base.Ui32(v461) >> (uint(v496) % 32))
	v500 = int32(16)
	v503 = int32(base.Ui32(v497+int32(1048320))>>(uint(v500)%32)) & v496
	v504 = v497 << (uint(v503) % 32)
	v510 = int32(base.Ui32(v504+int32(520192))>>(uint(v500)%32)) & int32(4)
	v511 = v504 << (uint(v510) % 32)
	v517 = int32(base.Ui32(v511+int32(245760))>>(uint(v500)%32)) & int32(2)
	v523 = int32(base.Ui32(v511<<(uint(v517)%32))>>(uint(int32(15))%32)) - (v503 | v510 | v517)
	v524 = int32(1)
	v534 = v523<<(uint(v524)%32) | int32(base.Ui32(v461)>>(uint(v523+int32(21))%32))&v524 + int32(28)
	goto L142
L141:
	;
	v534 = int32(31)
	goto L142
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 28, 4))) = v534
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 16, 8))) = int64(0)
	v543 = v534<<(uint(int32(2))%32) + int32(18771708)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	v547 = int32(1) << (uint(v534) % 32)
	if v545&v547 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v545 | v547
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4))) = v543
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4))) = v291
	goto L44
L144:
	;
	goto L145
L145:
	;
	if v534 != int32(31) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v565 = int32(25) - int32(base.Ui32(v534)>>(uint(int32(1))%32))
	goto L148
L147:
	;
	v565 = int32(0)
	goto L148
L148:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v570 = v461 << (uint(v565) % 32)
	v572 = v567
	goto L150
L149:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 12, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 8, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4))) = v572
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4))) = v595
	goto L45
L150:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 4, 4)))
	if v577&int32(-8) == v461 {
		goto L149
	} else {
		goto L152
	}
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587+int32(16))), 0, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4))) = v572
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 12, 4))) = v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 8, 4))) = v291
	goto L44
L152:
	;
	v587 = v572 + int32(base.Ui32(v570)>>(uint(int32(29))%32))&int32(4)
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	if v588 != 0 {
		v570 = v570 << (uint(int32(1)) % 32)
		v572 = v588
		goto L150
	} else {
		goto L153
	}
L153:
	;
	goto L151
L154:
	;
	v1111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18771848, 0, 1))))
	if v1111&int32(2) != 0 {
		goto L267
	} else {
		goto L268
	}
L155:
	;
	v631 = v625 & int32(-8)
	if base.Ui32(v631) <= base.Ui32(v50+int32(16)) {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v635 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 4, 4))) = v50 | v625&v635 | int32(2)
	v641 = v620 + v50
	v642 = v631 - v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 4, 4))) = v642 | int32(3)
	v646 = v620 + v631
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4))) = v647 | v635
	v658 = v641 + v642
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 4, 4)))
	if v659&v635 != 0 {
		v776 = v641
		v777 = v642
		goto L159
	} else {
		goto L160
	}
L157:
	;
	goto L154
L158:
	;
	goto L157
L159:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4, 4)))
	if v785&int32(2) == int32(0) {
		goto L203
	} else {
		goto L204
	}
L160:
	;
	if v659&int32(2) == int32(0) {
		goto L158
	} else {
		goto L161
	}
L161:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 4)))
	v667 = v666 + v642
	v668 = v641 - v666
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v668 != v670 {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	if v686 == int32(0) {
		v776 = v668
		v777 = v667
		goto L159
	} else {
		goto L184
	}
L163:
	;
	v737 = int32(0)
	goto L162
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 8, 4))) = v675
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 12, 4))) = v672
	v776 = v668
	v777 = v667
	goto L159
L165:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 12, 4)))
	if base.Ui32(v666) <= base.Ui32(int32(255)) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L167
L167:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4, 4)))
	v719 = int32(3)
	if v718&v719 != v719 {
		v776 = v668
		v777 = v667
		goto L159
	} else {
		goto L183
	}
L168:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4)))
	if v672 != v675 {
		goto L164
	} else {
		goto L171
	}
L169:
	;
	goto L170
L170:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 24, 4)))
	if v668 != v672 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v677 = int32(18771404)
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v679 & base.I32_rotl(int32(-2), int32(base.Ui32(v666)>>(uint(int32(3))%32)))
	v776 = v668
	v777 = v667
	goto L159
L172:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 12, 4))) = v672
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 8, 4))) = v688
	v737 = v672
	goto L162
L173:
	;
	goto L174
L174:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 20, 4)))
	if v691 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v699 = v691
	v700 = v668 + int32(20)
	goto L177
L176:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 16, 4)))
	if v694 == int32(0) {
		goto L163
	} else {
		goto L178
	}
L177:
	;
	__phi704 = v699
	__phi705 = v700
	v704 = __phi704
	v705 = __phi705
	goto L179
L178:
	;
	v699 = v694
	v700 = v668 + int32(16)
	goto L177
L179:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 20, 4)))
	if v712 != 0 {
		__phi704 = v712
		__phi705 = v704 + int32(20)
		v704 = __phi704
		v705 = __phi705
		goto L179
	} else {
		goto L181
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4))) = int32(0)
	v737 = v704
	goto L162
L181:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 16, 4)))
	if v715 != 0 {
		__phi704 = v715
		__phi705 = v704 + int32(16)
		v704 = __phi704
		v705 = __phi705
		goto L179
	} else {
		goto L182
	}
L182:
	;
	goto L180
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4, 4))) = v718 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4))) = v667
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 4, 4))) = v667 | int32(1)
	goto L157
L184:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 28, 4)))
	v748 = v746 << (uint(int32(2)) % 32)
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 18771708, 4)))
	if v749 == v668 {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 24, 4))) = v686
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 16, 4)))
	if v768 != 0 {
		goto L195
	} else {
		goto L196
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748+int32(18771708))), 0, 4))) = v737
	if v737 != 0 {
		goto L185
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 16, 4)))
	if v668 == v761 {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	v754 = int32(18771408)
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v756 & base.I32_rotl(int32(-2), v746)
	v776 = v668
	v777 = v667
	goto L159
L190:
	;
	if v737 == int32(0) {
		v776 = v668
		v777 = v667
		goto L159
	} else {
		goto L194
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 16, 4))) = v737
	goto L190
L192:
	;
	goto L193
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 20, 4))) = v737
	goto L190
L194:
	;
	goto L185
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 16, 4))) = v768
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 24, 4))) = v737
	goto L197
L196:
	;
	goto L197
L197:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v668)), 20, 4)))
	if v771 == int32(0) {
		v776 = v668
		v777 = v667
		goto L159
	} else {
		goto L198
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 20, 4))) = v771
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 24, 4))) = v737
	v776 = v668
	v777 = v667
	goto L159
L199:
	;
	if base.Ui32(v946) <= base.Ui32(int32(255)) {
		goto L246
	} else {
		goto L247
	}
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776+v829)), 0, 4))) = v829
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4))) = v829 | int32(1)
	if v776 != v813 {
		v946 = v829
		goto L199
	} else {
		goto L245
	}
L201:
	;
	if v846 == int32(0) {
		goto L200
	} else {
		goto L230
	}
L202:
	;
	v889 = int32(0)
	goto L201
L203:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4)))
	if v791 == v658 {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4, 4))) = v785 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776+v777)), 0, 4))) = v777
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4))) = v777 | int32(1)
	v946 = v777
	goto L199
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771428, 0, 4))) = v776
	v795 = int32(18771416)
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4)))
	v798 = v797 + v777
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771416, 0, 4))) = v798
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4))) = v798 | int32(1)
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v776 != v804 {
		goto L158
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4)))
	if v813 == v658 {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	v807 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v807
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v807
	goto L157
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771424, 0, 4))) = v776
	v817 = int32(18771412)
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4)))
	v820 = v819 + v777
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v820
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 4, 4))) = v820 | int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776+v820)), 0, 4))) = v820
	goto L157
L211:
	;
	goto L212
L212:
	;
	v829 = v785&int32(-8) + v777
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 12, 4)))
	if base.Ui32(v785) <= base.Ui32(int32(255)) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 8, 4)))
	if v833 == v830 {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	goto L215
L215:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 24, 4)))
	if v830 != v658 {
		goto L219
	} else {
		goto L220
	}
L216:
	;
	v835 = int32(18771404)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v837 & base.I32_rotl(int32(-2), int32(base.Ui32(v785)>>(uint(int32(3))%32)))
	goto L200
L217:
	;
	goto L218
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4))) = v833
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 12, 4))) = v830
	goto L200
L219:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v848)), 12, 4))) = v830
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4))) = v848
	v889 = v830
	goto L201
L220:
	;
	goto L221
L221:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 20, 4)))
	if v851 != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v859 = v851
	v860 = v658 + int32(20)
	goto L224
L223:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 16, 4)))
	if v854 == int32(0) {
		goto L202
	} else {
		goto L225
	}
L224:
	;
	__phi864 = v859
	__phi865 = v860
	v864 = __phi864
	v865 = __phi865
	goto L226
L225:
	;
	v859 = v854
	v860 = v658 + int32(16)
	goto L224
L226:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 20, 4)))
	if v872 != 0 {
		__phi864 = v872
		__phi865 = v864 + int32(20)
		v864 = __phi864
		v865 = __phi865
		goto L226
	} else {
		goto L228
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4))) = int32(0)
	v889 = v864
	goto L201
L228:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864)), 16, 4)))
	if v875 != 0 {
		__phi864 = v875
		__phi865 = v864 + int32(16)
		v864 = __phi864
		v865 = __phi865
		goto L226
	} else {
		goto L229
	}
L229:
	;
	goto L227
L230:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 28, 4)))
	v900 = v898 << (uint(int32(2)) % 32)
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 18771708, 4)))
	if v901 == v658 {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 24, 4))) = v846
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 16, 4)))
	if v920 != 0 {
		goto L241
	} else {
		goto L242
	}
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900+int32(18771708))), 0, 4))) = v889
	if v889 != 0 {
		goto L231
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 16, 4)))
	if v658 == v913 {
		goto L237
	} else {
		goto L238
	}
L235:
	;
	v906 = int32(18771408)
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v908 & base.I32_rotl(int32(-2), v898)
	goto L200
L236:
	;
	if v889 == int32(0) {
		goto L200
	} else {
		goto L240
	}
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 16, 4))) = v889
	goto L236
L238:
	;
	goto L239
L239:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 20, 4))) = v889
	goto L236
L240:
	;
	goto L231
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 16, 4))) = v920
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 24, 4))) = v889
	goto L243
L242:
	;
	goto L243
L243:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 20, 4)))
	if v923 == int32(0) {
		goto L200
	} else {
		goto L244
	}
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 20, 4))) = v923
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 24, 4))) = v889
	goto L200
L245:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771412, 0, 4))) = v829
	goto L157
L246:
	;
	v959 = v946&int32(-8) + int32(18771444)
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4)))
	v965 = int32(1) << (uint(int32(base.Ui32(v946)>>(uint(int32(3))%32))) % 32)
	if v961&v965 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L247:
	;
	goto L248
L248:
	;
	if base.Ui32(v946) <= base.Ui32(int32(16777215)) {
		goto L253
	} else {
		goto L254
	}
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 12, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 8, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 12, 4))) = v959
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 4))) = v973
	goto L157
L250:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771404, 0, 4))) = v965 | v961
	v973 = v959
	goto L249
L251:
	;
	goto L252
L252:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 8, 4)))
	v973 = v972
	goto L249
L253:
	;
	v981 = int32(8)
	v982 = int32(base.Ui32(v946) >> (uint(v981) % 32))
	v985 = int32(16)
	v988 = int32(base.Ui32(v982+int32(1048320))>>(uint(v985)%32)) & v981
	v989 = v982 << (uint(v988) % 32)
	v995 = int32(base.Ui32(v989+int32(520192))>>(uint(v985)%32)) & int32(4)
	v996 = v989 << (uint(v995) % 32)
	v1002 = int32(base.Ui32(v996+int32(245760))>>(uint(v985)%32)) & int32(2)
	v1008 = int32(base.Ui32(v996<<(uint(v1002)%32))>>(uint(int32(15))%32)) - (v988 | v995 | v1002)
	v1009 = int32(1)
	v1019 = v1008<<(uint(v1009)%32) | int32(base.Ui32(v946)>>(uint(v1008+int32(21))%32))&v1009 + int32(28)
	goto L255
L254:
	;
	v1019 = int32(31)
	goto L255
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 28, 4))) = v1019
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 16, 8))) = int64(0)
	v1028 = v1019<<(uint(int32(2))%32) + int32(18771708)
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4)))
	v1032 = int32(1) << (uint(v1019) % 32)
	if v1030&v1032 == int32(0) {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771408, 0, 4))) = v1030 | v1032
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 24, 4))) = v1028
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 12, 4))) = v776
	goto L157
L257:
	;
	goto L258
L258:
	;
	if v1019 != int32(31) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v1050 = int32(25) - int32(base.Ui32(v1019)>>(uint(int32(1))%32))
	goto L261
L260:
	;
	v1050 = int32(0)
	goto L261
L261:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 4)))
	v1055 = v946 << (uint(v1050) % 32)
	v1057 = v1052
	goto L263
L262:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 12, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 8, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 12, 4))) = v1057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 4))) = v1080
	goto L158
L263:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 4, 4)))
	if v1062&int32(-8) == v946 {
		goto L262
	} else {
		goto L265
	}
L264:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072+int32(16))), 0, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 24, 4))) = v1057
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 12, 4))) = v776
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 8, 4))) = v776
	goto L157
L265:
	;
	v1072 = v1057 + int32(base.Ui32(v1055)>>(uint(int32(29))%32))&int32(4)
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 16, 4)))
	if v1073 != 0 {
		v1055 = v1055 << (uint(int32(1)) % 32)
		v1057 = v1073
		goto L263
	} else {
		goto L266
	}
L266:
	;
	goto L264
L267:
	;
	v1115 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18771852), int32(0), 4))), uint32(v1115))
	goto L269
L268:
	;
	goto L269
L269:
	;
	return v620 + int32(8)
}
