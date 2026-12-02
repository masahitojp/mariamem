package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_IsGroupSupported(m *base.Module, l0 int32) int32 {
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	if int32(1)<<(uint(l0)%32)&int32(60817408) != 0 {
		v9 = base.B2i32(base.Ui32(l0) <= base.Ui32(int32(25)))
	} else {
		v9 = int32(0)
	}
	if v9 == int32(0) {
		if l0 != int32(256) {
			v16 = int32(0)
		} else {
			v16 = int32(1)
		}
	} else {
		v16 = int32(1)
	}
	return v16
}
func F_TLSX_KeyShare_FreeAll(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
	v8 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 2))))
	if v8&int32(65280) == int32(256) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	if v42 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	if v13 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	if base.Ui32((v8-int32(29))&int32(65535)) < base.Ui32(int32(2)) {
		goto L6
	} else {
		goto L14
	}
L10:
	;
	goto L6
L11:
	;
	F_sp_clear(m, v13)
	mBase = m.M
	F_sp_clear(m, v13+int32(2060))
	mBase = m.M
	F_sp_clear(m, v13+int32(4120))
	mBase = m.M
	goto L13
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	if v28 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L6
L16:
	;
	F_sp_clear(m, v28+int32(24))
	mBase = m.M
	F_sp_clear(m, v28+int32(2084))
	mBase = m.M
	F_sp_clear(m, v28+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v28+int32(6208))
	mBase = m.M
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	F_wolfSSL_Free(m, v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 28, 4)))
	if v45 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	return
L23:
	;
	goto L21
L24:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 4)))
	if v48 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L26
L28:
	;
	F_wolfSSL_Free(m, v48)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L22
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	if v51 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	F_wolfSSL_Free(m, v51)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L22
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	F_wolfSSL_Free(m, v4)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L22
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v7 != 0 {
		v4 = v7
		goto L4
	} else {
		goto L37
	}
L37:
	;
	goto L5
}
func F_TLSX_PopulateExtensions(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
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
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v357 int32
	_ = v357
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v441
L2:
	;
	v121 = l0 + int32(4496)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v122 != 0 {
		goto L40
	} else {
		goto L41
	}
L3:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v12&int32(2) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v51)
	v54 = v10 + int32(14)
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v56 = int32(3)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))))
	goto L17
L5:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 348, 1))))
	if v16 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 344, 4)))
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v20 = v17
	goto L10
L8:
	;
	goto L9
L9:
	;
	v38 = F_TLSX_PopulateSupportedGroups(m, l0, l0+int32(4496))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v25 == int32(10) {
		goto L4
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if v28 != 0 {
		v20 = v28
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	return int32(0)
L15:
	;
	if v38 != int32(1) {
		v441 = v38
		goto L1
	} else {
		goto L16
	}
L16:
	;
	goto L4
L17:
	;
	if base.B2i32(v55 == v56)&base.B2i32(base.Ui32(v56) < base.Ui32(v58)) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v62&int32(64) == int32(0) {
		goto L2
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 344, 4)))
	if v68 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L20
L22:
	;
	v71 = v68
	goto L25
L23:
	;
	goto L24
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v87 != 0 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v76 == int32(11) {
		goto L2
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
	if v79 != 0 {
		v71 = v79
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v90 = v87
	goto L32
L30:
	;
	v101 = v87
	goto L31
L31:
	;
	v109 = F_TLSX_UsePointFormat(m, l0+int32(4496), int32(0), v101)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L14
	} else {
		goto L36
	}
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v95 == int32(11) {
		goto L2
	} else {
		goto L34
	}
L33:
	;
	v101 = v98
	goto L31
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
	if v98 != 0 {
		v90 = v98
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	if v109 != int32(1) {
		v441 = v109
		goto L1
	} else {
		goto L37
	}
L37:
	;
	goto L2
L38:
	;
	F_wolfSSL_Free(m, v142)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L14
	} else {
		goto L127
	}
L39:
	;
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v191)
	v194 = v10 + int32(12)
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	v196 = int32(3)
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 1, 1))))
	goto L59
L40:
	;
	v125 = v122
	goto L43
L41:
	;
	goto L42
L42:
	;
	v142 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L14
	} else {
		goto L47
	}
L43:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v130 == int32(13) {
		goto L39
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4)))
	if v133 != 0 {
		v125 = v133
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	if v142 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v441 = int32(-303)
	goto L1
L49:
	;
	goto L50
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = l0
	v151 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L14
	} else {
		goto L51
	}
L51:
	;
	if v151 == int32(0) {
		goto L38
	} else {
		goto L52
	}
L52:
	;
	v155 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4))) = v155
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 1))) = uint8(v155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4))) = int32(13)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v151
	v167 = v151
	goto L53
L53:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4)))
	if v172 == int32(0) {
		goto L39
	} else {
		goto L55
	}
L54:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v172, v172)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L14
	} else {
		goto L57
	}
L55:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	if v175 != int32(13) {
		v167 = v172
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L39
L58:
	;
	if l1 != 0 {
		goto L78
	} else {
		goto L79
	}
L59:
	;
	if base.B2i32(v195 == v196)&base.B2i32(base.Ui32(v196) < base.Ui32(v198)) == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v204&int32(3) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v218 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L14
	} else {
		goto L69
	}
L62:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4528, 4)))
	if v209 != 0 {
		goto L61
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4532, 4)))
	if v212 != 0 {
		goto L61
	} else {
		goto L67
	}
L65:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 64, 4)))
	if v211 != 0 {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 68, 4)))
	if v214 == int32(0) {
		goto L58
	} else {
		goto L68
	}
L68:
	;
	goto L61
L69:
	;
	if v218 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v441 = int32(-125)
	goto L1
L71:
	;
	goto L72
L72:
	;
	v223 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 4))) = v223
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 1))) = uint8(v223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = int32(47)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4))) = v218
	v235 = v218
	goto L73
L73:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4)))
	if v240 == int32(0) {
		goto L58
	} else {
		goto L75
	}
L74:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4))) = v246
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v240, v240)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L14
	} else {
		goto L77
	}
L75:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	if v243 != int32(47) {
		v235 = v240
		goto L73
	} else {
		goto L76
	}
L76:
	;
	goto L74
L77:
	;
	goto L58
L78:
	;
	v441 = int32(0)
	goto L1
L79:
	;
	v261 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 10, 2))) = uint16(v261)
	v264 = v10 + int32(10)
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))))
	v266 = int32(3)
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 1, 1))))
	goto L80
L80:
	;
	if base.B2i32(v265 == v266)&base.B2i32(base.Ui32(v266) < base.Ui32(v268)) == int32(0) {
		goto L78
	} else {
		goto L81
	}
L81:
	;
	v275 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L14
	} else {
		goto L82
	}
L82:
	;
	if v275 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v441 = int32(-125)
	goto L1
L84:
	;
	goto L85
L85:
	;
	v280 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 16, 4))) = v280
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 12, 1))) = uint8(v280)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4))) = int32(43)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 16, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4))) = v275
	v292 = v275
	goto L87
L86:
	;
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 2))))
	if v309 != 0 {
		goto L92
	} else {
		goto L93
	}
L87:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 4)))
	if v297 == int32(0) {
		goto L86
	} else {
		goto L89
	}
L88:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 16, 4))) = v303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v297, v297)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L14
	} else {
		goto L91
	}
L89:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 4)))
	if v300 != int32(43) {
		v292 = v297
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	goto L86
L92:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v121 == int32(0) {
		v357 = int32(-173)
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	if v365 != 0 {
		goto L108
	} else {
		goto L109
	}
L95:
	;
	if v357 != 0 {
		v441 = v357
		goto L1
	} else {
		goto L105
	}
L96:
	;
	v316 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L14
	} else {
		goto L97
	}
L97:
	;
	if v316 == int32(0) {
		v357 = int32(-125)
		goto L95
	} else {
		goto L98
	}
L98:
	;
	v320 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 4))) = v320
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 12, 1))) = uint8(v320)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = int32(50)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 4))) = v327
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = v316
	v333 = v316
	goto L100
L99:
	;
	v357 = int32(0)
	goto L95
L100:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 16, 4)))
	if v337 == int32(0) {
		goto L99
	} else {
		goto L102
	}
L101:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 16, 4))) = v343
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v337, v337)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L14
	} else {
		goto L104
	}
L102:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	if v340 != int32(50) {
		v333 = v337
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	goto L99
L105:
	;
	goto L94
L106:
	;
	v423 = int32(0)
	v426 = F_TLSX_KeyShare_Use(m, l0, v419, v423, v423, v423, v121)
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L14
	} else {
		goto L125
	}
L107:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4)))
	if v410 == int32(0) {
		goto L78
	} else {
		goto L123
	}
L108:
	;
	v368 = v365
	goto L111
L109:
	;
	goto L110
L110:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v384 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L111:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v373 == int32(51) {
		goto L107
	} else {
		goto L113
	}
L112:
	;
	goto L110
L113:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 16, 4)))
	if v376 != 0 {
		v368 = v376
		goto L111
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	v419 = int32(25)
	goto L106
L116:
	;
	goto L117
L117:
	;
	v392 = int32(0)
	v393 = l0 + int32(928)
	goto L118
L118:
	;
	v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 2))))
	if base.Ui32(v398-int32(23)) < base.Ui32(int32(3)) {
		v419 = v398
		goto L106
	} else {
		goto L120
	}
L119:
	;
	goto L78
L120:
	;
	if v398 == int32(256) {
		v419 = v398
		goto L106
	} else {
		goto L121
	}
L121:
	;
	v408 = v392 + int32(1)
	if base.Ui32(v408) < base.Ui32(v384) {
		v392 = v408
		v393 = v393 + int32(2)
		goto L118
	} else {
		goto L122
	}
L122:
	;
	goto L119
L123:
	;
	v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 2))))
	if v413 == int32(0) {
		goto L78
	} else {
		goto L124
	}
L124:
	;
	v419 = v413
	goto L106
L125:
	;
	if v426 != 0 {
		v441 = v426
		goto L1
	} else {
		goto L126
	}
L126:
	;
	goto L78
L127:
	;
	v441 = int32(-125)
	goto L1
}
func F_TLSX_SetResponse(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v3 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v6 = v3
	goto L3
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if l1 != v8 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))) = uint8(v11)
	goto L1
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	if v10 != 0 {
		v6 = v10
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	goto L1
}
func F_TLSX_SupportedCurve_Copy(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v6 = l0
	goto L3
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v9 == int32(10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	v12 = v6
	goto L8
L6:
	;
	goto L7
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	if v27 != 0 {
		v6 = v27
		goto L3
	} else {
		goto L14
	}
L8:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	return int32(-125)
L10:
	;
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	v19 = F_TLSX_UseSupportedCurve(m, l1, v18, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v19 == int32(1) {
		v12 = v15
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	goto L4
}
func F_TLSX_UseSecureRenegotiation(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	v5 = int32(-125)
	v7 = F_wolfSSL_Malloc(m, int32(340))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v53
L2:
	;
	return int32(0)
L3:
	;
	if v7 == int32(0) {
		v53 = v5
		goto L1
	} else {
		goto L4
	}
L4:
	;
	base.MemoryFill(m, v7, int32(0), int32(340))
	v17 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v19
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(65281)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
	v30 = v17
	goto L9
L7:
	;
	goto L8
L8:
	;
	F_wolfSSL_Free(m, v7)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L2
	} else {
		goto L14
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
	if v34 == int32(0) {
		v53 = int32(1)
		goto L1
	} else {
		goto L11
	}
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v34, v34)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L2
	} else {
		goto L13
	}
L11:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v37 != int32(65281) {
		v30 = v34
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(1)
L14:
	;
	v53 = v5
	goto L1
}
func F_TLSX_ValidateSupportedCurves(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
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
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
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
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	v5 = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	if l1 == int32(204) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return int32(0)
L2:
	;
	return v254
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v39 == int32(0) {
		v254 = v36
		goto L2
	} else {
		goto L11
	}
L4:
	;
	if l2 == int32(21) {
		v254 = v22
		goto L2
	} else {
		goto L10
	}
L5:
	;
	v22 = int32(1)
	v24 = l2 - int32(170)
	if base.Ui32(int32(3)) < base.Ui32(v24) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v29 = int32(192)
	v31 = int32(1)
	switch l1 - v29 {
	case 0, 16:
		v36 = v31
		v38 = base.B2i32(l1 == v29)
		goto L3
	default:
		v254 = v31
		goto L2
	}
L8:
	;
	if v24 == int32(2) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v254 = v22
	goto L2
L10:
	;
	v36 = v22
	v38 = v5
	goto L3
L11:
	;
	v47 = v39
	goto L12
L12:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v60 == int32(10) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v75 = int32(80)
	v82 = v63
	v84 = v5
	v85 = v75
	v86 = v5
	v87 = v19
	v88 = v75
	v89 = v5
	v90 = v5
	goto L21
L14:
	;
	goto L13
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v63 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v66 != 0 {
		v47 = v66
		goto L12
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	v254 = v36
	goto L2
L20:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v226
	if v226 != 0 {
		v236 = v214
		v237 = v226
		goto L91
	} else {
		goto L92
	}
L21:
	;
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))))
	if base.Ui32(int32(255)) < base.Ui32(v95) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if v203 == int32(0) {
		goto L1
	} else {
		goto L90
	}
L23:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4)))
	if v198 != 0 {
		goto L86
	} else {
		goto L87
	}
L24:
	;
	if v114 != 0 {
		goto L34
	} else {
		goto L35
	}
L25:
	;
	v114 = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(int32(46)) < base.Ui32(v95) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v114 = int32(1)
	goto L24
L29:
	;
	goto L30
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 908, 4)))
	if base.Ui32(int32(32)) <= base.Ui32(v95) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v114 = int32(base.Ui32(v102)>>(uint(v95-int32(32))%32)) & int32(1)
	goto L24
L32:
	;
	goto L33
L33:
	;
	v114 = int32(base.Ui32(v102)>>(uint(v95)%32)) & int32(1)
	goto L24
L34:
	;
	v198 = int32(0)
	v201 = v84
	v202 = v85
	v203 = v86
	v204 = v87
	v205 = v88
	v206 = v89
	v207 = v90
	goto L23
L35:
	;
	goto L36
L36:
	;
	v118 = int32(0)
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))))
	switch v119 - int32(21) {
	case 0:
		v131 = v118
		v132 = int32(28)
		v133 = int32(2131000842)
		goto L37
	default:
		v198 = v118
		v201 = v84
		v202 = v85
		v203 = v86
		v204 = v87
		v205 = v88
		v206 = v89
		v207 = v90
		goto L23
	case 2:
		goto L41
	case 3:
		goto L39
	case 4:
		goto L38
	case 8:
		goto L40
	}
L37:
	;
	if v84 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v131 = v118
	v132 = int32(66)
	v133 = int32(2131000840)
	goto L37
L39:
	;
	v131 = v118
	v132 = int32(48)
	v133 = int32(2131000841)
	goto L37
L40:
	;
	v131 = int32(1)
	v132 = int32(32)
	v133 = int32(2140235220)
	goto L37
L41:
	;
	v131 = v118
	v132 = int32(32)
	v133 = int32(1229554967)
	goto L37
L42:
	;
	v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
	v139 = base.B2i32(base.Ui32(v132) < base.Ui32(v85)) & base.B2i32(base.Ui32(v137) <= base.Ui32(v132))
	if v139 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	v143 = v84
	v144 = v85
	goto L44
L44:
	;
	if v87 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	v140 = v132
	goto L47
L46:
	;
	v140 = v85
	goto L47
L47:
	;
	if v139 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v142 = v133
	goto L50
L49:
	;
	v142 = int32(0)
	goto L50
L50:
	;
	v143 = v142
	v144 = v140
	goto L44
L51:
	;
	v149 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
	if v132 == v149 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v152 = v87
	goto L53
L53:
	;
	if base.Ui32(v88) <= base.Ui32(v132) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v151 = v133
	goto L56
L55:
	;
	v151 = int32(0)
	goto L56
L56:
	;
	v152 = v151
	goto L53
L57:
	;
	v155 = v89
	goto L59
L58:
	;
	v155 = int32(0)
	goto L59
L59:
	;
	if v155 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
	v159 = base.B2i32(base.Ui32(v132) < base.Ui32(v158))
	if base.Ui32(v132) < base.Ui32(v158) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v163 = v88
	v164 = v89
	goto L62
L62:
	;
	v165 = int32(0)
	if v38 == v165 {
		v183 = v143
		v184 = v144
		v185 = v90
		v186 = v165
		goto L69
	} else {
		goto L70
	}
L63:
	;
	v160 = v88
	goto L65
L64:
	;
	v160 = v132
	goto L65
L65:
	;
	if base.Ui32(v132) < base.Ui32(v158) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v161 = v89
	goto L68
L67:
	;
	v161 = v133
	goto L68
L68:
	;
	v163 = v160
	v164 = v161
	goto L62
L69:
	;
	v187 = int32(1)
	if l1 != int32(204) {
		goto L80
	} else {
		goto L81
	}
L70:
	;
	switch l2 - int32(7) {
	case 0, 1, 2, 3, 28, 29, 36, 37, 167, 168:
		goto L73
	default:
		goto L71
	case 10, 11, 12, 13, 32, 33, 40, 41:
		goto L72
	}
L71:
	;
	v177 = v131 & base.B2i32(v143 == int32(2140235220))
	if v177 != 0 {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	v183 = v143
	v184 = v144
	v185 = int32(1)
	v186 = base.B2i32(v172 == v133)
	goto L69
L73:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	v183 = v143
	v184 = v144
	v185 = int32(1)
	v186 = base.B2i32(v169 == v133)
	goto L69
L74:
	;
	v178 = int32(80)
	goto L76
L75:
	;
	v178 = v144
	goto L76
L76:
	;
	if v177 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v180 = int32(0)
	goto L79
L78:
	;
	v180 = v143
	goto L79
L79:
	;
	v183 = v180
	v184 = v178
	v185 = v90
	v186 = int32(1)
	goto L69
L80:
	;
	v198 = v186
	v201 = v183
	v202 = v184
	v203 = v187
	v204 = v152
	v205 = v163
	v206 = v164
	v207 = v185
	goto L23
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(l2-int32(19)) < base.Ui32(int32(2)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	v198 = v186 | base.B2i32(v194 == v133)
	v201 = v183
	v202 = v184
	v203 = v187
	v204 = v152
	v205 = v163
	v206 = v164
	v207 = int32(1)
	goto L23
L84:
	;
	if base.Ui32(l2-int32(168)) < base.Ui32(int32(2)) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v214 = int32(1)
	v218 = v183
	v219 = v184
	v221 = v152
	v223 = v164
	v224 = v185
	v225 = base.B2i32(v184 == v163)
	goto L20
L86:
	;
	v210 = int32(0)
	goto L88
L87:
	;
	v210 = v209
	goto L88
L88:
	;
	if v210 != 0 {
		v82 = v209
		v84 = v201
		v85 = v202
		v86 = v203
		v87 = v204
		v88 = v205
		v89 = v206
		v90 = v207
		goto L21
	} else {
		goto L89
	}
L89:
	;
	goto L22
L90:
	;
	v214 = v198
	v218 = v201
	v219 = v202
	v221 = v204
	v223 = v206
	v224 = v207
	v225 = base.B2i32(v202 == v205)
	goto L20
L91:
	;
	v240 = base.B2i32(v237 == int32(0)) & v225
	if v240 != 0 {
		goto L97
	} else {
		goto L98
	}
L92:
	;
	v228 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
	if v228 == v219 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v218
	if v218 != 0 {
		v236 = int32(1)
		v237 = v218
		goto L91
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v221
	v236 = int32(1)
	v237 = v221
	goto L91
L96:
	;
	goto L95
L97:
	;
	v241 = v218
	goto L99
L98:
	;
	v241 = v237
	goto L99
L99:
	;
	if v241 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v243 = v240
	goto L102
L101:
	;
	v243 = int32(1)
	goto L102
L102:
	;
	if v243 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	if v241 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v246 = v237
	goto L105
L105:
	;
	if v224 != 0 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	v244 = v241
	goto L108
L107:
	;
	v244 = v223
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v244
	v246 = v244
	goto L105
L109:
	;
	v248 = int32(0)
	goto L111
L110:
	;
	v248 = v236
	goto L111
L111:
	;
	if v246 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v249 = v236
	goto L114
L113:
	;
	v249 = v248
	goto L114
L114:
	;
	v254 = v249
	goto L2
}
