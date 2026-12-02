package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_SendBuffered(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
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
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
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
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v10 == int32(0) {
		v117 = int32(-308)
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v117
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v13 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v16 = v13
	v18 = int32(10)
	goto L9
L7:
	;
	goto L8
L8:
	;
	v98 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v98
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))))
	if v101 == v98 {
		v117 = v98
		goto L4
	} else {
		goto L34
	}
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v19+v20, v16, v22)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	goto L8
L11:
	;
	if v91 != 0 {
		v16 = v91
		v18 = v93
		goto L9
	} else {
		goto L33
	}
L12:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v91 = v89
	v93 = v33
	goto L11
L13:
	;
	v84 = v68 - v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v84
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v86 + v66
	v91 = v84
	v93 = v67
	goto L11
L14:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v78 | int32(8388608)
	return int32(-308)
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v72 | int32(8388608)
	return int32(-308)
L16:
	;
	return int32(0)
L17:
	;
	if v24 < int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v32 = v24
	v33 = v18
	goto L21
L19:
	;
	v66 = v24
	v67 = v18
	goto L20
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v66 <= v68 {
		goto L13
	} else {
		goto L32
	}
L21:
	;
	if v32 != int32(-2) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v66 = v60
	v67 = v53
	goto L20
L23:
	;
	switch v32 + int32(5) {
	case 0:
		goto L14
	case 1:
		goto L12
	case 2:
		goto L15
	default:
		v117 = int32(-308)
		goto L4
	}
L24:
	;
	goto L25
L25:
	;
	v39 = int32(-327)
	if v33 <= int32(0) {
		v117 = v39
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 127, 1))))
	if v43&int32(4) == int32(0) {
		v117 = v39
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v48 != 0 {
		v117 = v39
		goto L4
	} else {
		goto L28
	}
L28:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v49&int32(64) != 0 {
		v117 = v39
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v53 = v33 - int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v54+v55, v57, v58)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L16
	} else {
		goto L30
	}
L30:
	;
	if v60 < int32(0) {
		v32 = v60
		v33 = v53
		goto L21
	} else {
		goto L31
	}
L31:
	;
	goto L22
L32:
	;
	return int32(-387)
L33:
	;
	goto L10
L34:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v104 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 293, 1))))
	F_wolfSSL_Free(m, v104-v105)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L16
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v109 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 2))) = uint16(v109)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = l0 + int32(268)
	v117 = v98
	goto L4
L38:
	;
	goto L37
}
func F_SendData(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(-1)
	if l2 < int32(0) {
		v321 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v321
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	switch v17 + int32(327) {
	case 0:
		goto L4
	default:
		goto L3
	case 15, 22:
		goto L5
	}
L3:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v33 = base.B2i32(v27 != int32(3)) | base.B2i32(base.Ui32(v30) < base.Ui32(int32(4)))
	if v33 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	goto L3
L5:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v20&int32(64) == int32(0) {
		v321 = v14
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v95 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v40 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v34&int32(3) != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	if base.Ui32(int32(11)) < base.Ui32(v37) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v52 != int32(16) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v43 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v46 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v49 != int32(16) {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v88 = F_wolfSSL_negotiate(m, l0)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L34
	} else {
		goto L35
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	switch int32(base.Ui32(v55)>>(uint(int32(8))%32)) & int32(3) {
	case 0:
		goto L21
	case 1:
		goto L20
	default:
		goto L7
	}
L19:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	if base.Ui32(int32(14)) < base.Ui32(v85) {
		goto L7
	} else {
		goto L33
	}
L20:
	;
	if v33 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	if v33 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	if v27 != int32(3) {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v30&int32(255)) < base.Ui32(int32(3)) {
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 831, 1))))
	if base.Ui32(v68) < base.Ui32(int32(16)) {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L7
L26:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	if base.Ui32(v73) < base.Ui32(int32(9)) {
		goto L17
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v27 != int32(3) {
		goto L7
	} else {
		goto L30
	}
L29:
	;
	goto L7
L30:
	;
	if base.Ui32(v30&int32(255)) < base.Ui32(int32(3)) {
		goto L7
	} else {
		goto L31
	}
L31:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	if base.Ui32(v82) < base.Ui32(int32(10)) {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	goto L7
L33:
	;
	goto L17
L34:
	;
	return int32(0)
L35:
	;
	if v88 != int32(1) {
		v321 = v88
		goto L1
	} else {
		goto L36
	}
L36:
	;
	goto L7
L37:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	if v138 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L38:
	;
	v136 = int32(0)
	goto L37
L39:
	;
	goto L40
L40:
	;
	v99 = F_SendBuffered(m, l0)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	if v99 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	F_WOLFSSL_ERROR_LINE(m, v99, int32(8710579), int32(26354), int32(8706728), int32(0))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L34
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 8))) = int64(0)
	v131 = v127 + v128
	if base.Ui32(v131) <= base.Ui32(l2) {
		v136 = v131
		goto L37
	} else {
		goto L50
	}
L45:
	;
	if v99 != int32(-308) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v99
	v321 = v99
	goto L1
L47:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 2))))
	if v111&int32(384) == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v116 = int32(-397)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v116
	v118 = int32(0)
	F_WOLFSSL_ERROR_LINE(m, v116, int32(8710579), int32(26359), int32(8706728), v118)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L34
	} else {
		goto L49
	}
L49:
	;
	v321 = v118
	goto L1
L50:
	;
	v133 = int32(-173)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v133
	v321 = v133
	goto L1
L51:
	;
	v155 = v136
	goto L55
L52:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
	v144 = F_SendAlert_ex(m, l0, v138, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L34
	} else {
		goto L53
	}
L53:
	;
	if v144 == int32(0) {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v144
	v321 = int32(-1)
	goto L1
L55:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v161 != int32(3) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v321 = v312
	goto L1
L57:
	;
	if l2 == v155 {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v164) < base.Ui32(int32(4)) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	switch v168 {
	case 0, 9:
		goto L57
	default:
		v180 = int32(-192)
		goto L60
	case 7:
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v180
	v321 = int32(-1)
	goto L1
L61:
	;
	v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))))
	v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))))
	if base.Ui64(v169|v170<<(uint(int64(32))%64)) < base.Ui64(int64(1554778163686)) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v176 = F_Tls13UpdateKeys(m, l0)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L34
	} else {
		goto L63
	}
L63:
	;
	if v176 == int32(0) {
		goto L57
	} else {
		goto L64
	}
L64:
	;
	v180 = v176
	goto L60
L65:
	;
	v321 = l2
	goto L1
L66:
	;
	goto L67
L67:
	;
	v185 = l2 - v155
	if v185 <= int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(-173)
	v321 = int32(-1)
	goto L1
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(int32(16383)) < base.Ui32(v185) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v195 = int32(-1)
	goto L73
L72:
	;
	v195 = int32(0)
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v195
	v197 = int32(0)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v207 = v200&int32(16384) | v185&(v203^int32(-1))
	v213 = F_BuildMessage(m, l0, v197, v197, v197, v207, int32(23), v197, int32(1), v197, v197)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L34
	} else {
		goto L74
	}
L74:
	;
	if v213 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v219 == int32(2) {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v243 = v213
	goto L77
L77:
	;
	v245 = F_CheckAvailableSize(m, l0, v243)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L34
	} else {
		goto L85
	}
L78:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v243 = v235 + (v207 + int32(5)) + int32(base.Ui32(v237)>>(uint(int32(19))%32))&int32(8)
	goto L77
L79:
	;
	v222 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	if v225 == int32(9) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L81
L81:
	;
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
	v231 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v235 = v229 + (v230 + v231)
	goto L78
L82:
	;
	v228 = v222
	goto L84
L83:
	;
	v228 = v222 + int32(8)
	goto L84
L84:
	;
	v235 = v228
	goto L78
L85:
	;
	if v245 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v245
	v321 = v245
	goto L1
L87:
	;
	goto L88
L88:
	;
	v248 = l1 + v155
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v253 = v249 + (v250 + v251)
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v254&int32(32) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v272 < int32(0) {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	v260 = int32(0)
	v264 = F_BuildMessage(m, l0, v253, v243, v248, v207, int32(23), v260, v260, int32(1), v260)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L34
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v267 = int32(0)
	v270 = F_BuildTls13Message(m, l0, v253, v243, v248, v207, int32(23), v267, v267, int32(1))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L34
	} else {
		goto L94
	}
L93:
	;
	v272 = v264
	goto L89
L94:
	;
	v272 = v270
	goto L89
L95:
	;
	v321 = int32(-320)
	goto L1
L96:
	;
	goto L97
L97:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v276 + v272
	v279 = F_SendBuffered(m, l0)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L34
	} else {
		goto L98
	}
L98:
	;
	if v279 < int32(0) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v279
	F_WOLFSSL_ERROR_LINE(m, v279, int32(8710579), int32(26619), int32(8706728), int32(0))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L34
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v310 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v310
	v312 = v155 + v207
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v313&int32(128) == v310 {
		v155 = v312
		goto L55
	} else {
		goto L106
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = v207
	if v279 != int32(-308) {
		v321 = v279
		goto L1
	} else {
		goto L103
	}
L103:
	;
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 2))))
	if v295&int32(384) == int32(0) {
		v321 = int32(-308)
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v300 = int32(-397)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = v300
	v302 = int32(0)
	F_WOLFSSL_ERROR_LINE(m, v300, int32(8710579), int32(26628), int32(8706728), v302)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L34
	} else {
		goto L105
	}
L105:
	;
	v321 = v302
	goto L1
L106:
	;
	goto L56
}
func F_SetAsymKeyDerPublic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(96)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v7
	if l0 == v7 {
		v92 = int32(-173)
	} else {
		v19 = int32(-132)
		if l3 != 0 {
			v21 = int32(0)
		} else {
			v21 = l2
		}
		if v21 != 0 {
			v92 = v19
		} else {
			if l5 != 0 {
				v22 = int32(0)
				base.MemoryFill(m, v12, v22, int32(80))
				v26 = int32(9)
				if l4 <= int32(2058777634) {
					switch l4 - int32(2025223203) {
					case 0:
						v45 = v26
						v46 = int32(15937980)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v45
						v49 = v46
					case 1, 2, 3, 4:
						v49 = v22
					case 5:
						v45 = v26
						v46 = int32(15937989)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v45
						v49 = v46
					default:
						if l4 != int32(826901527) {
							v49 = v22
						} else {
							v45 = int32(7)
							v46 = int32(15937998)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v45
							v49 = v46
						}
					}
				} else {
					if l4 == int32(2058777635) {
						v45 = v26
						v46 = int32(15938008)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v45
						v49 = v46
					} else {
						if l4 != int32(2140104148) {
							v49 = v22
						} else {
							v45 = int32(3)
							v46 = int32(15938005)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v45
							v49 = v46
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v49
				v53 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4))) = v53
				v59 = F_SizeASN_Items(m, int32(15938592), v12, int32(4), v12+int32(92))
				mBase = m.M
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4)))
				if base.Ui32(l3) < base.Ui32(v62) {
					v64 = int32(-132)
				} else {
					v64 = v53
				}
				if v59 != 0 {
					v65 = v59
				} else {
					v65 = v64
				}
				if l2 != 0 {
					v66 = v65
				} else {
					v66 = v59
				}
				if l2 == int32(0) {
					v78 = l2
					v79 = v66
					v80 = v62
				} else {
					if v66 != 0 {
						v78 = l2
						v79 = v66
						v80 = v62
					} else {
						v71 = F_SetASN_Items(m, int32(15938592), v12, int32(4), l2)
						mBase = m.M
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
						v78 = v73
						v79 = int32(0)
						v80 = v62
					}
				}
				if v79 != 0 {
					if v79 != 0 {
						v88 = v79
					} else {
						v88 = v80
					}
					v92 = v88
				} else {
					if v78 == int32(0) {
						if v79 != 0 {
							v88 = v79
						} else {
							v88 = v80
						}
						v92 = v88
					} else {
						if l1 == int32(0) {
							v92 = v80
						} else {
							base.MemoryCopy(m, v78, l0, l1)
							v92 = v80
						}
					}
				}
			} else {
				v74 = int32(0)
				if l2 == v74 {
					v78 = l2
					v79 = v74
					v80 = l1
					if v79 != 0 {
						if v79 != 0 {
							v88 = v79
						} else {
							v88 = v80
						}
						v92 = v88
					} else {
						if v78 == int32(0) {
							if v79 != 0 {
								v88 = v79
							} else {
								v88 = v80
							}
							v92 = v88
						} else {
							if l1 == int32(0) {
								v92 = v80
							} else {
								base.MemoryCopy(m, v78, l0, l1)
								v92 = v80
							}
						}
					}
				} else {
					if base.Ui32(l3) < base.Ui32(l1) {
						v92 = v19
					} else {
						v78 = l2
						v79 = v74
						v80 = l1
						if v79 != 0 {
							if v79 != 0 {
								v88 = v79
							} else {
								v88 = v80
							}
							v92 = v88
						} else {
							if v78 == int32(0) {
								if v79 != 0 {
									v88 = v79
								} else {
									v88 = v80
								}
								v92 = v88
							} else {
								if l1 == int32(0) {
									v92 = v80
								} else {
									base.MemoryCopy(m, v78, l0, l1)
									v92 = v80
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v12 + int32(96)
	return v92
}
func F_SetExplicit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	v2 = l1
	v5 = int32(0)
	if l2 == v5 {
		v8 = int32(1)
		if base.Ui32(v2) < base.Ui32(int32(128)) {
			v61 = v8
		} else {
			if l3 != 0 {
				v61 = v8
			} else {
				v22 = v8
				v23 = v5
				if base.Ui32(int32(16777215)) < base.Ui32(v2) {
					v35 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v2) {
						v35 = int32(3)
					} else {
						if base.Ui32(v2) < base.Ui32(int32(256)) {
							v34 = int32(1)
						} else {
							v34 = int32(2)
						}
						v35 = v34
					}
				}
				if l2 != 0 {
					v37 = v35 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v37)
					v39 = v22
					v42 = v35
					for {
						v45 = int32(255)
						v51 = int32(base.Ui32(v2) >> (uint(v42&v45<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v23)), 0, 1))) = uint8(v51)
						v53 = int32(1)
						v54 = v39 + v53
						v56 = v42 - v53
						if v56&v45 != 0 {
							v39 = v54
							v42 = v56
							continue
						} else {
							break
						}
						break
					}
					v61 = v54
				} else {
					v61 = v35 + int32(1)
				}
			}
		}
	} else {
		v12 = l0 | int32(160)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v12)
		v14 = int32(1)
		v16 = l2 + v14
		if l3 != 0 {
			v17 = int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v17)
			v61 = v14
		} else {
			if base.Ui32(int32(127)) < base.Ui32(v2) {
				v22 = v14
				v23 = v16
				if base.Ui32(int32(16777215)) < base.Ui32(v2) {
					v35 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v2) {
						v35 = int32(3)
					} else {
						if base.Ui32(v2) < base.Ui32(int32(256)) {
							v34 = int32(1)
						} else {
							v34 = int32(2)
						}
						v35 = v34
					}
				}
				if l2 != 0 {
					v37 = v35 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v37)
					v39 = v22
					v42 = v35
					for {
						v45 = int32(255)
						v51 = int32(base.Ui32(v2) >> (uint(v42&v45<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v23)), 0, 1))) = uint8(v51)
						v53 = int32(1)
						v54 = v39 + v53
						v56 = v42 - v53
						if v56&v45 != 0 {
							v39 = v54
							v42 = v56
							continue
						} else {
							break
						}
						break
					}
					v61 = v54
				} else {
					v61 = v35 + int32(1)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v2)
				v61 = v14
			}
		}
	}
	return v61 + int32(1)
}
func F_SetOctetString(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	v1 = l0
	v3 = int32(0)
	if l1 == v3 {
		v8 = int32(1)
		if base.Ui32(v1) < base.Ui32(int32(128)) {
			v60 = v8
		} else {
			v19 = v8
			v20 = v3
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		}
	} else {
		v11 = int32(4)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v13 = int32(1)
		v15 = l1 + v13
		if base.Ui32(int32(127)) < base.Ui32(v1) {
			v19 = v13
			v20 = v15
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v32 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v32 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v31 = int32(1)
					} else {
						v31 = int32(2)
					}
					v32 = v31
				}
			}
			if l1 != 0 {
				v34 = v32 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v34)
				v38 = v19
				v39 = v32
				for {
					v42 = int32(255)
					v48 = int32(base.Ui32(v1) >> (uint(v39&v42<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v20)), 0, 1))) = uint8(v48)
					v50 = int32(1)
					v51 = v38 + v50
					v53 = v39 - v50
					if v53&v42 != 0 {
						v38 = v51
						v39 = v53
						continue
					} else {
						break
					}
					break
				}
				v60 = v51
			} else {
				v60 = v32 + int32(1)
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v1)
			v60 = v13
		}
	}
	return v60 + int32(1)
}
func F_SetOctetStringEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	v1 = l0
	if l2 != 0 {
		if l1 == int32(0) {
			v77 = int32(2)
			return v77
		} else {
			v9 = int32(32804)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v9)
			return int32(2)
		}
	} else {
		if l1 == int32(0) {
			v15 = int32(1)
			if base.Ui32(v1) < base.Ui32(int32(128)) {
				v67 = v15
			} else {
				v26 = v15
				v27 = int32(0)
				if base.Ui32(int32(16777215)) < base.Ui32(v1) {
					v39 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v1) {
						v39 = int32(3)
					} else {
						if base.Ui32(v1) < base.Ui32(int32(256)) {
							v38 = int32(1)
						} else {
							v38 = int32(2)
						}
						v39 = v38
					}
				}
				if l1 != 0 {
					v41 = v39 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v41)
					v45 = v26
					v46 = v39
					for {
						v49 = int32(255)
						v55 = int32(base.Ui32(v1) >> (uint(v46&v49<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v27)), 0, 1))) = uint8(v55)
						v57 = int32(1)
						v58 = v45 + v57
						v60 = v46 - v57
						if v60&v49 != 0 {
							v45 = v58
							v46 = v60
							continue
						} else {
							break
						}
						break
					}
					v67 = v58
				} else {
					v67 = v39 + int32(1)
				}
			}
		} else {
			v18 = int32(4)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v18)
			v20 = int32(1)
			v22 = l1 + v20
			if base.Ui32(int32(127)) < base.Ui32(v1) {
				v26 = v20
				v27 = v22
				if base.Ui32(int32(16777215)) < base.Ui32(v1) {
					v39 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v1) {
						v39 = int32(3)
					} else {
						if base.Ui32(v1) < base.Ui32(int32(256)) {
							v38 = int32(1)
						} else {
							v38 = int32(2)
						}
						v39 = v38
					}
				}
				if l1 != 0 {
					v41 = v39 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v41)
					v45 = v26
					v46 = v39
					for {
						v49 = int32(255)
						v55 = int32(base.Ui32(v1) >> (uint(v46&v49<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v27)), 0, 1))) = uint8(v55)
						v57 = int32(1)
						v58 = v45 + v57
						v60 = v46 - v57
						if v60&v49 != 0 {
							v45 = v58
							v46 = v60
							continue
						} else {
							break
						}
						break
					}
					v67 = v58
				} else {
					v67 = v39 + int32(1)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v1)
				v67 = v20
			}
		}
		v77 = v67 + int32(1)
		return v77
	}
}
func F_SizeASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v408 int32
	_ = v408
	var v423 int32
	_ = v423
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v452 int32
	_ = v452
	v5 = int32(0)
	v20 = int32(-173)
	if l0 == v5 {
		v452 = v20
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v452
L2:
	;
	if l1 == int32(0) {
		v452 = v20
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 <= int32(0) {
		v452 = v20
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v452 = v20
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v34 = l1 + l2*int32(20)
	v46 = v5
	v47 = l2
	v49 = l0 + l2<<(uint(int32(2))%32)
	v50 = v5
	v52 = v34
	v53 = v34 + int32(17)
	goto L6
L6:
	;
	v57 = v47 - int32(1)
	v60 = l1 + v57*int32(20)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 17, 1))))
	if v61 != 0 {
		v423 = v46
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v423
	v452 = int32(0)
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v423
	v434 = int32(20)
	v440 = int32(1)
	if v440 < v47 {
		v46 = v423
		v47 = v57
		v49 = v49 - int32(4)
		v50 = v50 + v440
		v52 = v52 - v434
		v53 = v53 - v434
		goto L6
	} else {
		goto L113
	}
L9:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 16, 1))))
	switch v62 {
	case 0:
		goto L12
	case 1:
		goto L16
	case 2:
		goto L15
	default:
		goto L10
	case 7:
		goto L13
	case 8:
		goto L14
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = int32(0)
	v423 = v46
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4))) = v392
	v408 = v392 + v397
	if base.Ui32(v392) <= base.Ui32(v408) {
		v423 = v408
		goto L8
	} else {
		goto L112
	}
L12:
	;
	v209 = int32(2)
	v211 = l0 + v57<<(uint(v209)%32)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 2, 1))))
	if v212&v209 == int32(0) {
		v323 = v46
		goto L66
	} else {
		goto L67
	}
L13:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v392 = v208
	v397 = v46
	goto L11
L14:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	v100 = int32(0)
	if v99 == v100 {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 2))))
	v80 = base.B2i32(base.Ui32(v78) < base.Ui32(int32(256)))
	if base.Ui32(v78) < base.Ui32(int32(256)) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v64 = int32(2)
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v57<<(uint(v64)%32))), 1, 1))))
	switch v67 - v64 {
	case 0:
		goto L17
	case 1:
		goto L18
	default:
		v392 = int32(3)
		v397 = v46
		goto L11
	}
L17:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 1))))
	v392 = int32(base.Ui32(v71)>>(uint(int32(7))%32)) + int32(3)
	v397 = v46
	goto L11
L18:
	;
	v392 = int32(4)
	v397 = v46
	goto L11
L19:
	;
	v81 = int32(3)
	goto L21
L20:
	;
	v81 = int32(4)
	goto L21
L21:
	;
	v82 = int32(2)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v57<<(uint(v82)%32))), 1, 1))))
	switch v85 - v82 {
	case 0:
		goto L22
	case 1:
		goto L23
	default:
		v392 = v81
		v397 = v46
		goto L11
	}
L22:
	;
	if base.Ui32(v78) < base.Ui32(int32(256)) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v392 = v81 + int32(1)
	v397 = v46
	goto L11
L24:
	;
	v92 = int32(0)
	goto L26
L25:
	;
	v92 = int32(8)
	goto L26
L26:
	;
	v392 = v81 + int32(base.Ui32(int32(base.Ui32(v78)>>(uint(v92)%32))&int32(128))>>(uint(int32(7))%32))
	v397 = v46
	goto L11
L27:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	v162 = int32(0)
	if v161 == v162 {
		v185 = v162
		goto L48
	} else {
		goto L49
	}
L28:
	;
	v160 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 2))))
	if v106 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v160 = (v150 + int32(7)) >> (uint(int32(3)) % 32)
	goto L27
L32:
	;
	v150 = v100
	goto L31
L33:
	;
	goto L34
L34:
	;
	v118 = v106<<(uint(int32(2))%32) + v99 + int32(4)
	v120 = v106 << (uint(int32(5)) % 32)
	v121 = v106 + int32(1)
	goto L36
L35:
	;
	if base.Ui32(v122) <= base.Ui32(int32(65535)) {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	if v122 != 0 {
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v150 = int32(0)
	goto L31
L38:
	;
	v128 = v121 - int32(1)
	if int32(2) <= v128 {
		v118 = v118 - int32(4)
		v120 = v120 - int32(32)
		v121 = v128
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v150 = v120 - base.I32_clz(v122)
	goto L31
L41:
	;
	goto L42
L42:
	;
	if v122 < int32(0) {
		v150 = v120
		goto L31
	} else {
		goto L43
	}
L43:
	;
	v139 = v122
	v140 = v120
	goto L44
L44:
	;
	v142 = int32(1)
	v143 = v140 - v142
	v145 = v139 << (uint(v142) % 32)
	if int32(0) <= v145 {
		v139 = v145
		v140 = v143
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v150 = v143
	goto L31
L46:
	;
	goto L45
L47:
	;
	v189 = v160 + base.B2i32(v185 != int32(0))
	if base.Ui32(v189) < base.Ui32(int32(128)) {
		goto L54
	} else {
		goto L55
	}
L48:
	;
	goto L47
L49:
	;
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 2))))
	if v166 == int32(0) {
		v185 = v162
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v166<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v175 = v174
	goto L51
L51:
	;
	if base.Ui32(int32(255)) < base.Ui32(v175) {
		v175 = int32(base.Ui32(v175) >> (uint(int32(8)) % 32))
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v185 = int32(base.Ui32(v175) >> (uint(int32(7)) % 32))
	goto L48
L53:
	;
	goto L52
L54:
	;
	v392 = v189 + int32(2)
	v397 = v46
	goto L11
L55:
	;
	goto L56
L56:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v189) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v392 = v189 + int32(6)
	v397 = v46
	goto L11
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v189) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v392 = v189 + int32(5)
	v397 = v46
	goto L11
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v189) < base.Ui32(int32(256)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v206 = int32(3)
	goto L65
L64:
	;
	v206 = int32(4)
	goto L65
L65:
	;
	v392 = v206 + v189
	v397 = v46
	goto L11
L66:
	;
	v333 = int32(1)
	v334 = int32(2)
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 1, 1))))
	if v335 == v333 {
		goto L87
	} else {
		goto L88
	}
L67:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v217 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	if l2 <= v47 {
		v323 = v46
		goto L66
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = int32(0)
	if base.Ui32(l2) <= base.Ui32(v47) {
		v323 = v46
		goto L66
	} else {
		goto L76
	}
L71:
	;
	v223 = v53
	v224 = v49
	v226 = v50
	v228 = v46
	goto L72
L72:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	if base.Ui32(v238) <= base.Ui32(v239) {
		v323 = v228
		goto L66
	} else {
		goto L74
	}
L73:
	;
	v323 = v248
	goto L66
L74:
	;
	v241 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 1))) = uint8(v241)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223-int32(13))), 0, 4)))
	v248 = v228 - v247
	v252 = v226 - v241
	if v252 != 0 {
		v223 = v223 + int32(20)
		v224 = v224 + int32(4)
		v226 = v252
		v228 = v248
		goto L72
	} else {
		goto L75
	}
L75:
	;
	goto L73
L76:
	;
	v261 = v49
	v262 = v52
	v264 = v50
	v271 = int32(0)
	goto L77
L77:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 1))))
	if base.Ui32(v276) <= base.Ui32(v277) {
		v323 = v46
		goto L66
	} else {
		goto L79
	}
L78:
	;
	v323 = v46
	goto L66
L79:
	;
	if v276-int32(1) != v277 {
		v307 = v271
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v313 = v264 - int32(1)
	if v313 != 0 {
		v261 = v261 + int32(4)
		v262 = v262 + int32(20)
		v264 = v313
		v271 = v307
		goto L77
	} else {
		goto L85
	}
L81:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(4))), 0, 4)))
	v285 = v284 + v271
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v285
	v287 = int32(2)
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v287)), 0, 1))))
	if v289&v287 == int32(0) {
		v307 = v285
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(8))), 0, 4)))
	if v296 != 0 {
		v307 = v285
		goto L80
	} else {
		goto L83
	}
L83:
	;
	v299 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(16))), 0, 1))))
	if v299 == int32(7) {
		v307 = v285
		goto L80
	} else {
		goto L84
	}
L84:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(12))), 0, 4)))
	v305 = v304 + v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4))) = v305
	v307 = v305
	goto L80
L85:
	;
	goto L78
L86:
	;
	v380 = v376 + v378
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 2, 1))))
	if v381&int32(2) != 0 {
		goto L108
	} else {
		goto L109
	}
L87:
	;
	v376 = int32(0)
	v377 = v333
	v378 = v334
	goto L86
L88:
	;
	goto L89
L89:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
	v340 = int32(0)
	switch v335 - int32(2) {
	case 0:
		goto L92
	case 1:
		goto L91
	default:
		v360 = v340
		v361 = v339
		goto L90
	}
L90:
	;
	if base.Ui32(v361) < base.Ui32(int32(128)) {
		v376 = v360
		v377 = v361
		v378 = v334
		goto L86
	} else {
		goto L98
	}
L91:
	;
	v353 = int32(1)
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 2, 1))))
	v360 = int32(base.Ui32(v355)>>(uint(v353)%32)) & v353
	v361 = v339 + v353
	goto L90
L92:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v343 == int32(0) {
		v360 = v340
		v361 = v339
		goto L90
	} else {
		goto L93
	}
L93:
	;
	if v339 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v376 = v340
	v377 = int32(0)
	v378 = v334
	goto L86
L95:
	;
	goto L96
L96:
	;
	v349 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	if int32(0) <= v349 {
		v360 = v340
		v361 = v339
		goto L90
	} else {
		goto L97
	}
L97:
	;
	goto L91
L98:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v361) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v376 = v360
	v377 = v361
	v378 = int32(6)
	goto L86
L100:
	;
	goto L101
L101:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v361) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v376 = v360
	v377 = v361
	v378 = int32(5)
	goto L86
L103:
	;
	goto L104
L104:
	;
	if base.Ui32(v361) < base.Ui32(int32(256)) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v375 = int32(3)
	goto L107
L106:
	;
	v375 = int32(4)
	goto L107
L107:
	;
	v376 = v360
	v377 = v361
	v378 = v375
	goto L86
L108:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v384 == int32(0) {
		v392 = v380
		v397 = v323
		goto L11
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v392 = v380 + v377
	v397 = v323
	goto L11
L111:
	;
	goto L110
L112:
	;
	return int32(-140)
L113:
	;
	goto L7
}
func F_StoreECC_DSA_Sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(80)
	m.G0 = v9
	base.Simd_p_v128_store(m, v9, int32(40), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4))) = int32(0)
	base.Simd_p_v128_store(m, v9, int32(56), v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(0)
	base.Simd_p_v128_store(m, v9, int32(24), v6, v6__h)
	v22 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 1))) = uint8(v22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4))) = l3
	v34 = F_SizeASN_Items(m, int32(15940024), v9+int32(16), int32(3), v9+int32(12))
	mBase = m.M
	if v34 != 0 {
		v50 = v34
	} else {
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if base.Ui32(v36) < base.Ui32(v35) {
			v50 = int32(-132)
		} else {
			v43 = F_SetASN_Items(m, int32(15940024), v9+int32(16), int32(3), l0)
			mBase = m.M
			if v43 < int32(0) {
				v50 = v43
			} else {
				if v43 != v35 {
					v50 = int32(-192)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v35
					v50 = int32(0)
				}
			}
		}
	}
	m.G0 = v9 + int32(80)
	return v50
}
func F___stdio_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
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
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	v11 = m.G0
	v12 = int32(16)
	v13 = v11 - v12
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v20 = v19 - v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v20
	v22 = int32(2)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v27 = m.G0
	v29 = v27 - v12
	m.G0 = v29
	goto L5
L1:
	;
	m.G0 = v13 + int32(16)
	return v147
L2:
	;
	v48 = l2 + v20
	if v44 != v48 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	m.G0 = v29 + int32(16)
	goto L2
L5:
	;
	goto L6
L6:
	;
	v39 = F___wasi_fd_write(m, v23, v13, v22, v29+int32(12))
	mBase = m.M
	if v39 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v40 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v39
	v44 = int32(-1)
	goto L3
L8:
	;
	goto L9
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v44 = v42
	goto L3
L10:
	;
	v51 = v44
	v53 = v13
	v55 = v22
	v58 = v48
	goto L13
L11:
	;
	goto L12
L12:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v131
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v131 + v134
	v147 = l2
	goto L1
L13:
	;
	if v51 < int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	v62 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v62
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66 | int32(32)
	if v55 == int32(2) {
		v147 = v62
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v78 = base.B2i32(base.Ui32(v77) < base.Ui32(v51))
	if base.Ui32(v77) < base.Ui32(v51) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v147 = l2 - v73
	goto L1
L19:
	;
	v79 = int32(8)
	goto L21
L20:
	;
	v79 = int32(0)
	goto L21
L21:
	;
	v80 = v53 + v79
	if base.Ui32(v77) < base.Ui32(v51) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v82 = v77
	goto L24
L23:
	;
	v82 = int32(0)
	goto L24
L24:
	;
	v83 = v51 - v82
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v83 + v84
	if base.Ui32(v77) < base.Ui32(v51) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v89 = int32(12)
	goto L27
L26:
	;
	v89 = int32(4)
	goto L27
L27:
	;
	v90 = v53 + v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v91 - v83
	v94 = v58 - v51
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v96 = v55 - v78
	v99 = m.G0
	v101 = v99 - int32(16)
	m.G0 = v101
	v103 = int32(-1)
	if v96 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	if v94 != v116 {
		v51 = v116
		v53 = v80
		v55 = v96
		v58 = v94
		goto L13
	} else {
		goto L36
	}
L29:
	;
	m.G0 = v101 + int32(16)
	goto L28
L30:
	;
	v106 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = int32(28)
	v116 = v103
	goto L29
L31:
	;
	goto L32
L32:
	;
	v111 = F___wasi_fd_write(m, v95, v80, v96, v101+int32(12))
	mBase = m.M
	if v111 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v112 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4))) = v111
	v116 = v103
	goto L29
L34:
	;
	goto L35
L35:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4)))
	v116 = v114
	goto L29
L36:
	;
	goto L14
}
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	if (l0^l1)&int32(3) != 0 {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v87 = l0
		v88 = l1
		v89 = v8
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v89)
		if v89&int32(255) == int32(0) {
			return v87
		} else {
			v101 = v88 + int32(1)
			v102 = v87
			for {
				v103 = int32(1)
				v104 = v102 + v103
				v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
				if v105 != 0 {
					v101 = v101 + v103
					v102 = v104
					continue
				} else {
					break
				}
				break
			}
			v112 = v104
			return v112
		}
	} else {
		if l1&int32(3) == int32(0) {
			v58 = l0
			v59 = l1
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
			v66 = int32(-2139062144)
			if (int32(16843008)-v63|v63)&v66 != v66 {
				v87 = v58
				v88 = v59
				v89 = v63
			} else {
				v70 = v58
				v71 = v59
				v72 = v63
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v72
					v75 = int32(4)
					v76 = v70 + v75
					v79 = v71 + v75
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
					v83 = int32(-2139062144)
					if (int32(16843008)-v80|v80)&v83 == v83 {
						v70 = v76
						v71 = v79
						v72 = v80
						continue
					} else {
						break
					}
					break
				}
				v87 = v76
				v88 = v79
				v89 = v80
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v89)
			if v89&int32(255) == int32(0) {
				return v87
			} else {
				v101 = v88 + int32(1)
				v102 = v87
				for {
					v103 = int32(1)
					v104 = v102 + v103
					v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
					if v105 != 0 {
						v101 = v101 + v103
						v102 = v104
						continue
					} else {
						break
					}
					break
				}
				v112 = v104
				return v112
			}
		} else {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v13)
			if v13 == int32(0) {
				return l0
			} else {
				v18 = int32(1)
				v19 = l0 + v18
				v21 = l1 + v18
				if v21&int32(3) == int32(0) {
					v58 = v19
					v59 = v21
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
					v66 = int32(-2139062144)
					if (int32(16843008)-v63|v63)&v66 != v66 {
						v87 = v58
						v88 = v59
						v89 = v63
					} else {
						v70 = v58
						v71 = v59
						v72 = v63
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v72
							v75 = int32(4)
							v76 = v70 + v75
							v79 = v71 + v75
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
							v83 = int32(-2139062144)
							if (int32(16843008)-v80|v80)&v83 == v83 {
								v70 = v76
								v71 = v79
								v72 = v80
								continue
							} else {
								break
							}
							break
						}
						v87 = v76
						v88 = v79
						v89 = v80
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v89)
					if v89&int32(255) == int32(0) {
						return v87
					} else {
						v101 = v88 + int32(1)
						v102 = v87
						for {
							v103 = int32(1)
							v104 = v102 + v103
							v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
							if v105 != 0 {
								v101 = v101 + v103
								v102 = v104
								continue
							} else {
								break
							}
							break
						}
						v112 = v104
						return v112
					}
				} else {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v26)
					if v26 == int32(0) {
						v112 = v19
						return v112
					} else {
						v30 = int32(2)
						v31 = l0 + v30
						v33 = l1 + v30
						if v33&int32(3) == int32(0) {
							v58 = v31
							v59 = v33
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
							v66 = int32(-2139062144)
							if (int32(16843008)-v63|v63)&v66 != v66 {
								v87 = v58
								v88 = v59
								v89 = v63
							} else {
								v70 = v58
								v71 = v59
								v72 = v63
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v72
									v75 = int32(4)
									v76 = v70 + v75
									v79 = v71 + v75
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
									v83 = int32(-2139062144)
									if (int32(16843008)-v80|v80)&v83 == v83 {
										v70 = v76
										v71 = v79
										v72 = v80
										continue
									} else {
										break
									}
									break
								}
								v87 = v76
								v88 = v79
								v89 = v80
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v89)
							if v89&int32(255) == int32(0) {
								return v87
							} else {
								v101 = v88 + int32(1)
								v102 = v87
								for {
									v103 = int32(1)
									v104 = v102 + v103
									v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
									if v105 != 0 {
										v101 = v101 + v103
										v102 = v104
										continue
									} else {
										break
									}
									break
								}
								v112 = v104
								return v112
							}
						} else {
							v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v38)
							if v38 == int32(0) {
								v112 = v31
								return v112
							} else {
								v42 = int32(3)
								v43 = l0 + v42
								v45 = l1 + v42
								if v45&v42 == int32(0) {
									v58 = v43
									v59 = v45
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
									v66 = int32(-2139062144)
									if (int32(16843008)-v63|v63)&v66 != v66 {
										v87 = v58
										v88 = v59
										v89 = v63
									} else {
										v70 = v58
										v71 = v59
										v72 = v63
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v72
											v75 = int32(4)
											v76 = v70 + v75
											v79 = v71 + v75
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
											v83 = int32(-2139062144)
											if (int32(16843008)-v80|v80)&v83 == v83 {
												v70 = v76
												v71 = v79
												v72 = v80
												continue
											} else {
												break
											}
											break
										}
										v87 = v76
										v88 = v79
										v89 = v80
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v89)
									if v89&int32(255) == int32(0) {
										return v87
									} else {
										v101 = v88 + int32(1)
										v102 = v87
										for {
											v103 = int32(1)
											v104 = v102 + v103
											v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
											if v105 != 0 {
												v101 = v101 + v103
												v102 = v104
												continue
											} else {
												break
											}
											break
										}
										v112 = v104
										return v112
									}
								} else {
									v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
									if v50 == int32(0) {
										v112 = v43
										return v112
									} else {
										v54 = int32(4)
										v58 = l0 + v54
										v59 = l1 + v54
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
										v66 = int32(-2139062144)
										if (int32(16843008)-v63|v63)&v66 != v66 {
											v87 = v58
											v88 = v59
											v89 = v63
										} else {
											v70 = v58
											v71 = v59
											v72 = v63
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = v72
												v75 = int32(4)
												v76 = v70 + v75
												v79 = v71 + v75
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4)))
												v83 = int32(-2139062144)
												if (int32(16843008)-v80|v80)&v83 == v83 {
													v70 = v76
													v71 = v79
													v72 = v80
													continue
												} else {
													break
												}
												break
											}
											v87 = v76
											v88 = v79
											v89 = v80
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))) = uint8(v89)
										if v89&int32(255) == int32(0) {
											return v87
										} else {
											v101 = v88 + int32(1)
											v102 = v87
											for {
												v103 = int32(1)
												v104 = v102 + v103
												v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))) = uint8(v105)
												if v105 != 0 {
													v101 = v101 + v103
													v102 = v104
													continue
												} else {
													break
												}
												break
											}
											v112 = v104
											return v112
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F___strftime_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v146 int64
	_ = v146
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int64
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v336 int64
	_ = v336
	var v337 int64
	_ = v337
	var v341 int64
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int64
	_ = v347
	var v352 int64
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v362 int64
	_ = v362
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int64
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v413 int64
	_ = v413
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v450 int64
	_ = v450
	var v451 int64
	_ = v451
	var v452 int64
	_ = v452
	var v455 int64
	_ = v455
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v527 int64
	_ = v527
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int64
	_ = v541
	var v542 int64
	_ = v542
	var v543 int64
	_ = v543
	var v562 int64
	_ = v562
	var v564 int64
	_ = v564
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v676 int64
	_ = v676
	var v678 int64
	_ = v678
	var v682 int64
	_ = v682
	var v686 int64
	_ = v686
	var v688 int64
	_ = v688
	var v691 int64
	_ = v691
	var v693 int64
	_ = v693
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v738 int32
	_ = v738
	var v743 int64
	_ = v743
	var v747 int32
	_ = v747
	var v748 int64
	_ = v748
	var v750 int32
	_ = v750
	var v752 int64
	_ = v752
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v787 int32
	_ = v787
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v843 int32
	_ = v843
	var v847 int32
	_ = v847
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1025 int32
	_ = v1025
	var v1028 int32
	_ = v1028
	var v1052 int32
	_ = v1052
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1112 int32
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1124 int32
	_ = v1124
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1151 int32
	_ = v1151
	var v1172 int32
	_ = v1172
	var v1188 int32
	_ = v1188
	var v1198 int32
	_ = v1198
	var v1202 int32
	_ = v1202
	var v1214 int32
	_ = v1214
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1238 int32
	_ = v1238
	v6 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(128)
	m.G0 = v26
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = l1 - int32(1)
	v32 = l2
	v40 = v6
	goto L7
L2:
	;
	v1238 = v6
	goto L3
L3:
	;
	m.G0 = v26 + int32(128)
	return v1238
L4:
	;
	v1229 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v1214)), 0, 1))) = uint8(v1229)
	v1238 = v1227
	goto L3
L5:
	;
	v1214 = v40
	v1227 = v40
	goto L4
L6:
	;
	if l1 == v1188 {
		goto L336
	} else {
		goto L337
	}
L7:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v53 != int32(37) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v1188 = v1172
	v1198 = l1 - int32(1)
	goto L6
L9:
	;
	if base.Ui32(v1172) < base.Ui32(l1) {
		v32 = v1151 + int32(1)
		v40 = v1172
		goto L7
	} else {
		goto L335
	}
L10:
	;
	if v53 == int32(0) {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v62 = int32(0)
	v63 = int32(1)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	switch v65 - int32(45) {
	case 0, 3:
		goto L15
	case 1, 2:
		v72 = v63
		v73 = v65
		v74 = v62
		goto L14
	default:
		goto L16
	}
L13:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v40)), 0, 1))) = uint8(v53)
	v1151 = v32
	v1172 = v40 + int32(1)
	goto L9
L14:
	;
	v77 = v73 & int32(255)
	v80 = v32 + v72 + base.B2i32(v77 == int32(43))
	v84 = F_strtoul(m, v80, v26+int32(12), int32(10))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))))
	v72 = int32(2)
	v73 = v70
	v74 = v65
	goto L14
L16:
	;
	if v65 == int32(95) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v72 = v63
	v73 = v65
	v74 = v62
	goto L14
L18:
	;
	return int32(0)
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	v91 = v89 - int32(67)
	if base.Ui32(int32(22)) < base.Ui32(v91) {
		v101 = v62
		goto L20
	} else {
		goto L21
	}
L20:
	;
	switch v89 - int32(69) {
	case 0, 10:
		goto L25
	default:
		v107 = v88
		v108 = v89
		goto L24
	}
L21:
	;
	if int32(1)<<(uint(v91)%32)&int32(4194329) == int32(0) {
		v101 = v62
		goto L20
	} else {
		goto L22
	}
L22:
	;
	if v84 != 0 {
		v101 = v84
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v101 = base.B2i32(v80 != v88)
	goto L20
L24:
	;
	v110 = v26 + int32(16)
	v112 = m.G0
	v114 = v112 - int32(80)
	m.G0 = v114
	v117 = int32(48)
	v120 = v26 + int32(124)
	v121 = base.I32_extend8_s(v108)
	switch v121 - int32(37) {
	case 0:
		goto L36
	default:
		v954 = int32(0)
		goto L26
	case 28:
		goto L68
	case 29:
		goto L66
	case 30:
		goto L65
	case 31:
		v946 = int32(8418693)
		goto L27
	case 33:
		goto L62
	case 34, 66:
		goto L61
	case 35:
		goto L60
	case 36:
		goto L59
	case 40:
		goto L56
	case 45:
		goto L53
	case 46:
		goto L51
	case 47:
		goto L49
	case 48:
		goto L47
	case 49:
		goto L45
	case 50:
		goto L46
	case 51:
		goto L41
	case 52:
		goto L39
	case 53:
		goto L37
	case 60:
		goto L69
	case 61, 67:
		goto L67
	case 62:
		v869 = int32(131112)
		goto L28
	case 63:
		v152 = v117
		goto L63
	case 64:
		goto L64
	case 69:
		goto L58
	case 72:
		goto L57
	case 73:
		goto L55
	case 75:
		goto L54
	case 77:
		goto L29
	case 78:
		goto L52
	case 79:
		goto L50
	case 80:
		goto L48
	case 82:
		goto L44
	case 83:
		goto L42
	case 84:
		goto L40
	case 85:
		goto L38
	}
L25:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 1))))
	v107 = v88 + int32(1)
	v108 = v106
	goto L24
L26:
	;
	m.G0 = v114 + int32(80)
	if v954 == int32(0) {
		v1188 = v40
		v1198 = v29
		goto L6
	} else {
		goto L290
	}
L27:
	;
	v949 = F___strftime_l(m, v110, int32(100), v946, l3, l4)
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		goto L18
	} else {
		goto L286
	}
L28:
	;
	if v869 == int32(14) {
		goto L255
	} else {
		goto L256
	}
L29:
	;
	v869 = int32(131115)
	goto L28
L30:
	;
	v866 = F_strlen(m, v865)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v866
	v954 = v865
	goto L26
L31:
	;
	if v787 == int32(14) {
		goto L223
	} else {
		goto L224
	}
L32:
	;
	v787 = v124 | int32(131072)
	goto L31
L33:
	;
	if v74 != 0 {
		goto L212
	} else {
		goto L213
	}
L34:
	;
	v750 = int32(2)
	v752 = v748
	v754 = v747
	goto L33
L35:
	;
	v743 = base.I64_rem_s(v337, int64(100))
	v747 = v117
	v748 = v743
	goto L34
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(1)
	v954 = int32(8911810)
	goto L26
L37:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	if v732 < int32(0) {
		goto L208
	} else {
		goto L209
	}
L38:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	if v705 < int32(0) {
		goto L204
	} else {
		goto L205
	}
L39:
	;
	v691 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))))
	v693 = v691 + int64(1900)
	if v691 < int64(8100) {
		goto L200
	} else {
		goto L201
	}
L40:
	;
	v682 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))))
	v686 = base.I64_rem_s(v682+int64(1900), int64(100))
	v688 = v686 >> (uint(int64(63)) % 64)
	v747 = v117
	v748 = v686 ^ v688 - v688
	goto L34
L41:
	;
	v869 = int32(131114)
	goto L28
L42:
	;
	v869 = int32(131113)
	goto L28
L43:
	;
	v750 = int32(1)
	v752 = v678
	v754 = v117
	goto L33
L44:
	;
	v676 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))))
	v678 = v676
	goto L43
L45:
	;
	v596 = int32(53)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v601 = int32(7)
	v602 = base.I32_rem_u_s(v598+int32(6), v601)
	v607 = base.I32_div_u_s(v597-v602+v601, v601)
	v608 = v598 - v597
	v612 = base.I32_rem_u_s(v608+int32(369), v601)
	v615 = v607 + base.B2i32(base.Ui32(v612) < base.Ui32(int32(3)))
	if v615 != v596 {
		goto L183
	} else {
		goto L184
	}
L46:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v585 = int32(7)
	v586 = base.I32_rem_u_s(v582+int32(6), v585)
	v591 = base.I32_div_u_s(v581-v586+v585, v585)
	v747 = v117
	v748 = base.I64_extend_i32_u(v591)
	goto L34
L47:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v576 = int32(7)
	v579 = base.I32_div_u_s(v573-v574+v576, v576)
	v747 = v117
	v748 = base.I64_extend_i32_u(v579)
	goto L34
L48:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v569 != 0 {
		goto L178
	} else {
		goto L179
	}
L49:
	;
	v946 = int32(8738923)
	goto L27
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(1)
	v954 = int32(8951503)
	goto L26
L51:
	;
	v564 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
	v747 = v117
	v748 = v564
	goto L34
L52:
	;
	v373 = int32(0)
	v384 = m.G0
	v385 = int32(16)
	v386 = v384 - v385
	m.G0 = v386
	v388 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))))
	v389 = int32(12)
	v390 = v386 + v389
	v391 = m.G0
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if base.Ui32(v389) <= base.Ui32(v394) {
		goto L135
	} else {
		goto L136
	}
L53:
	;
	v946 = int32(8758226)
	goto L27
L54:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if int32(11) < v368 {
		goto L130
	} else {
		goto L131
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(1)
	v954 = int32(8951472)
	goto L26
L56:
	;
	v362 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))))
	v747 = v117
	v748 = v362
	goto L34
L57:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v747 = v117
	v748 = base.I64_extend_i32_s(v358 + int32(1))
	goto L34
L58:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v750 = int32(3)
	v752 = base.I64_extend_i32_s(v353 + int32(1))
	v754 = v117
	goto L33
L59:
	;
	v342 = int32(2)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if v343 == int32(0) {
		goto L124
	} else {
		goto L125
	}
L60:
	;
	v341 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))))
	v747 = v117
	v748 = v341
	goto L34
L61:
	;
	v155 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))))
	v157 = v155 + int64(1900)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if v158 <= int32(2) {
		goto L75
	} else {
		goto L76
	}
L62:
	;
	v946 = int32(8695950)
	goto L27
L63:
	;
	v153 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))))
	v747 = v152
	v748 = v153
	goto L34
L64:
	;
	v152 = int32(95)
	goto L63
L65:
	;
	v146 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4))))
	v150 = base.I64_div_s(v146+int64(1900), int64(100))
	v747 = v117
	v748 = v150
	goto L34
L66:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v141) {
		v865 = int32(8862721)
		goto L30
	} else {
		goto L73
	}
L67:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if base.Ui32(int32(11)) < base.Ui32(v135) {
		v865 = int32(8862721)
		goto L30
	} else {
		goto L72
	}
L68:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v129) {
		v865 = int32(8862721)
		goto L30
	} else {
		goto L71
	}
L69:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if base.Ui32(v124) <= base.Ui32(int32(6)) {
		goto L32
	} else {
		goto L70
	}
L70:
	;
	v865 = int32(8862721)
	goto L30
L71:
	;
	v787 = v129 + int32(131079)
	goto L31
L72:
	;
	v787 = v135 + int32(131086)
	goto L31
L73:
	;
	v787 = v141 + int32(131098)
	goto L31
L74:
	;
	if v121 == int32(103) {
		goto L35
	} else {
		goto L123
	}
L75:
	;
	v166 = int32(53)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v171 = int32(7)
	v172 = base.I32_rem_u_s(v168+int32(6), v171)
	v177 = base.I32_div_u_s(v167-v172+v171, v171)
	v178 = v168 - v167
	v182 = base.I32_rem_u_s(v178+int32(369), v171)
	v185 = v177 + base.B2i32(base.Ui32(v182) < base.Ui32(int32(3)))
	if v185 != v166 {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	goto L77
L77:
	;
	if base.Ui32(v158) < base.Ui32(int32(361)) {
		v337 = v157
		goto L74
	} else {
		goto L100
	}
L78:
	;
	if v244 == int32(1) {
		goto L97
	} else {
		goto L98
	}
L79:
	;
	v244 = v240
	goto L78
L80:
	;
	if v185 != 0 {
		v240 = v185
		goto L79
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v216 = base.I32_rem_u_s(v178+int32(371), int32(7))
	switch v216 - int32(3) {
	case 0:
		goto L90
	case 1:
		v240 = v166
		goto L79
	default:
		goto L89
	}
L83:
	;
	v188 = int32(52)
	v192 = base.I32_rem_u_s(v178+int32(6), int32(7))
	switch v192 - int32(4) {
	case 0:
		goto L84
	case 1:
		goto L85
	default:
		v240 = v188
		goto L79
	}
L84:
	;
	v244 = int32(53)
	goto L78
L85:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v197 = base.I32_rem_s(v195, int32(400))
	if v197&int32(3) != int32(1) {
		v240 = v188
		goto L79
	} else {
		goto L86
	}
L86:
	;
	v205 = (v197 + int32(1899)) & int32(65535)
	v207 = base.I32_rem_u_s(v205, int32(400))
	v209 = base.I32_rem_u_s(v205, int32(100))
	if v209 != 0 {
		goto L84
	} else {
		goto L87
	}
L87:
	;
	if v207 != 0 {
		v240 = v188
		goto L79
	} else {
		goto L88
	}
L88:
	;
	goto L84
L89:
	;
	v240 = int32(1)
	goto L79
L90:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if int32(2147481747) < v219 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v224 = v219 - int32(2000)
	goto L93
L92:
	;
	v224 = v219
	goto L93
L93:
	;
	if v224&int32(3) != 0 {
		goto L89
	} else {
		goto L94
	}
L94:
	;
	v228 = v224 + int32(1900)
	v230 = base.I32_rem_s(v228, int32(400))
	v232 = base.I32_rem_s(v228, int32(100))
	if v232 != 0 {
		v240 = v166
		goto L79
	} else {
		goto L95
	}
L95:
	;
	if v230 == int32(0) {
		v240 = v166
		goto L79
	} else {
		goto L96
	}
L96:
	;
	goto L89
L97:
	;
	v247 = v157
	goto L99
L98:
	;
	v247 = v155 + int64(1899)
	goto L99
L99:
	;
	v337 = v247
	goto L74
L100:
	;
	v255 = int32(53)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v260 = int32(7)
	v261 = base.I32_rem_u_s(v257+int32(6), v260)
	v266 = base.I32_div_u_s(v256-v261+v260, v260)
	v267 = v257 - v256
	v271 = base.I32_rem_u_s(v267+int32(369), v260)
	v274 = v266 + base.B2i32(base.Ui32(v271) < base.Ui32(int32(3)))
	if v274 != v255 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	if v333 == int32(1) {
		goto L120
	} else {
		goto L121
	}
L102:
	;
	v333 = v329
	goto L101
L103:
	;
	if v274 != 0 {
		v329 = v274
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v305 = base.I32_rem_u_s(v267+int32(371), int32(7))
	switch v305 - int32(3) {
	case 0:
		goto L113
	case 1:
		v329 = v255
		goto L102
	default:
		goto L112
	}
L106:
	;
	v277 = int32(52)
	v281 = base.I32_rem_u_s(v267+int32(6), int32(7))
	switch v281 - int32(4) {
	case 0:
		goto L107
	case 1:
		goto L108
	default:
		v329 = v277
		goto L102
	}
L107:
	;
	v333 = int32(53)
	goto L101
L108:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v286 = base.I32_rem_s(v284, int32(400))
	if v286&int32(3) != int32(1) {
		v329 = v277
		goto L102
	} else {
		goto L109
	}
L109:
	;
	v294 = (v286 + int32(1899)) & int32(65535)
	v296 = base.I32_rem_u_s(v294, int32(400))
	v298 = base.I32_rem_u_s(v294, int32(100))
	if v298 != 0 {
		goto L107
	} else {
		goto L110
	}
L110:
	;
	if v296 != 0 {
		v329 = v277
		goto L102
	} else {
		goto L111
	}
L111:
	;
	goto L107
L112:
	;
	v329 = int32(1)
	goto L102
L113:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if int32(2147481747) < v308 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v313 = v308 - int32(2000)
	goto L116
L115:
	;
	v313 = v308
	goto L116
L116:
	;
	if v313&int32(3) != 0 {
		goto L112
	} else {
		goto L117
	}
L117:
	;
	v317 = v313 + int32(1900)
	v319 = base.I32_rem_s(v317, int32(400))
	v321 = base.I32_rem_s(v317, int32(100))
	if v321 != 0 {
		v329 = v255
		goto L102
	} else {
		goto L118
	}
L118:
	;
	if v319 == int32(0) {
		v329 = v255
		goto L102
	} else {
		goto L119
	}
L119:
	;
	goto L112
L120:
	;
	v336 = v155 + int64(1901)
	goto L122
L121:
	;
	v336 = v157
	goto L122
L122:
	;
	v337 = v336
	goto L74
L123:
	;
	v750 = int32(4)
	v752 = v337
	v754 = v117
	goto L33
L124:
	;
	v750 = v342
	v752 = int64(12)
	v754 = v117
	goto L33
L125:
	;
	goto L126
L126:
	;
	v347 = base.I64_extend_i32_s(v343)
	if int32(12) < v343 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v352 = v347 - int64(12)
	goto L129
L128:
	;
	v352 = v347
	goto L129
L129:
	;
	v750 = v342
	v752 = v352
	v754 = v117
	goto L33
L130:
	;
	v371 = int32(131111)
	goto L132
L131:
	;
	v371 = int32(131110)
	goto L132
L132:
	;
	v787 = v371
	goto L31
L133:
	;
	v562 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4))))
	v678 = v543 + (v527 + base.I64_extend_i32_s(v539) + base.I64_extend_i32_s(v540-int32(1))*int64(86400) + v541*int64(3600) + v542*int64(60)) - v562
	goto L43
L134:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414<<(uint(int32(2))%32)+int32(15919696))), 0, 4)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 12, 4)))
	if v535 != 0 {
		goto L172
	} else {
		goto L173
	}
L135:
	;
	v397 = int32(12)
	v398 = base.I32_div_s(v394, v397)
	v401 = v394 - v398*v397
	if v401 < int32(0) {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v413 = v388
	v414 = v394
	goto L137
L137:
	;
	if base.Ui64(v413-int64(2)) <= base.Ui64(int64(136)) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	v406 = v401 + v397
	goto L140
L139:
	;
	v406 = v401
	goto L140
L140:
	;
	v413 = base.I64_extend_i32_s(v398+v401>>(uint(int32(31))%32)) + v388
	v414 = v406
	goto L137
L141:
	;
	v420 = base.I32_wrap_i64(v413)
	v424 = (v420 - int32(68)) >> (uint(int32(2)) % 32)
	if v420&int32(3) == int32(0) {
		goto L146
	} else {
		goto L147
	}
L142:
	;
	goto L143
L143:
	;
	v450 = v413 - int64(100)
	v451 = int64(400)
	v452 = base.I64_div_s(v450, v451)
	v455 = v450 - v452*v451
	if v390 != 0 {
		goto L151
	} else {
		goto L152
	}
L144:
	;
	v527 = base.I64_extend_i32_s(v420*int32(31536000) + v440*int32(86400) + int32(2087447296))
	goto L134
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4))) = v438
	v440 = v437
	goto L144
L146:
	;
	v430 = v424 - int32(1)
	if v390 == int32(0) {
		v440 = v430
		goto L144
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	if v390 == int32(0) {
		v440 = v424
		goto L144
	} else {
		goto L150
	}
L149:
	;
	v437 = v430
	v438 = int32(1)
	goto L145
L150:
	;
	v437 = v424
	v438 = int32(0)
	goto L145
L151:
	;
	v463 = v390
	goto L153
L152:
	;
	v463 = v391 - v385 + int32(12)
	goto L153
L153:
	;
	v464 = base.I32_wrap_i64(v455)
	if v455 < int64(0) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4))) = v503
	v527 = v450*int64(31536000) + base.I64_extend_i32_s(v501*int32(24)+(base.I32_wrap_i64(v455>>(uint(int64(63))%64))+base.I32_wrap_i64(v452))*int32(97)+v502-v503)*int64(86400) + int64(946771200)
	goto L134
L155:
	;
	v469 = v464 + int32(400)
	goto L157
L156:
	;
	v469 = v464
	goto L157
L157:
	;
	if v469 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v501 = int32(0)
	v502 = v373
	v503 = int32(1)
	goto L154
L159:
	;
	goto L160
L160:
	;
	if int32(200) <= v469 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	if v491 == int32(0) {
		v501 = v490
		v502 = v373
		v503 = int32(0)
		goto L154
	} else {
		goto L171
	}
L162:
	;
	if base.Ui32(int32(300)) <= base.Ui32(v469) {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	goto L164
L164:
	;
	v488 = base.B2i32(int32(99) < v469)
	if int32(99) < v469 {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	v490 = int32(3)
	v491 = v469 - int32(300)
	goto L161
L166:
	;
	goto L167
L167:
	;
	v490 = int32(2)
	v491 = v469 - int32(200)
	goto L161
L168:
	;
	v489 = v469 - int32(100)
	goto L170
L169:
	;
	v489 = v469
	goto L170
L170:
	;
	v490 = v488
	v491 = v489
	goto L161
L171:
	;
	v501 = v490
	v502 = int32(base.Ui32(v491) >> (uint(int32(2)) % 32))
	v503 = base.B2i32(v491&int32(3) == int32(0))
	goto L154
L172:
	;
	v536 = v532 + int32(86400)
	goto L174
L173:
	;
	v536 = v532
	goto L174
L174:
	;
	if int32(1) < v414 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v539 = v536
	goto L177
L176:
	;
	v539 = v532
	goto L177
L177:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v541 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))))
	v542 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))))
	v543 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))))
	m.G0 = v386 + int32(16)
	goto L133
L178:
	;
	v571 = v569
	goto L180
L179:
	;
	v571 = int32(7)
	goto L180
L180:
	;
	v678 = base.I64_extend_i32_s(v571)
	goto L43
L181:
	;
	v747 = v117
	v748 = base.I64_extend_i32_u(v674)
	goto L34
L182:
	;
	v674 = v670
	goto L181
L183:
	;
	if v615 != 0 {
		v670 = v615
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v646 = base.I32_rem_u_s(v608+int32(371), int32(7))
	switch v646 - int32(3) {
	case 0:
		goto L193
	case 1:
		v670 = v596
		goto L182
	default:
		goto L192
	}
L186:
	;
	v618 = int32(52)
	v622 = base.I32_rem_u_s(v608+int32(6), int32(7))
	switch v622 - int32(4) {
	case 0:
		goto L187
	case 1:
		goto L188
	default:
		v670 = v618
		goto L182
	}
L187:
	;
	v674 = int32(53)
	goto L181
L188:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v627 = base.I32_rem_s(v625, int32(400))
	if v627&int32(3) != int32(1) {
		v670 = v618
		goto L182
	} else {
		goto L189
	}
L189:
	;
	v635 = (v627 + int32(1899)) & int32(65535)
	v637 = base.I32_rem_u_s(v635, int32(400))
	v639 = base.I32_rem_u_s(v635, int32(100))
	if v639 != 0 {
		goto L187
	} else {
		goto L190
	}
L190:
	;
	if v637 != 0 {
		v670 = v618
		goto L182
	} else {
		goto L191
	}
L191:
	;
	goto L187
L192:
	;
	v670 = int32(1)
	goto L182
L193:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if int32(2147481747) < v649 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v654 = v649 - int32(2000)
	goto L196
L195:
	;
	v654 = v649
	goto L196
L196:
	;
	if v654&int32(3) != 0 {
		goto L192
	} else {
		goto L197
	}
L197:
	;
	v658 = v654 + int32(1900)
	v660 = base.I32_rem_s(v658, int32(400))
	v662 = base.I32_rem_s(v658, int32(100))
	if v662 != 0 {
		v670 = v596
		goto L182
	} else {
		goto L198
	}
L198:
	;
	if v660 == int32(0) {
		v670 = v596
		goto L182
	} else {
		goto L199
	}
L199:
	;
	goto L192
L200:
	;
	v750 = int32(4)
	v752 = v693
	v754 = v117
	goto L33
L201:
	;
	goto L202
L202:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 48, 8))) = v693
	v702 = F_snprintf(m, v110, int32(100), int32(8664705), v114+int32(48))
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L18
	} else {
		goto L203
	}
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v702
	v954 = v110
	goto L26
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(0)
	v954 = int32(8951523)
	goto L26
L205:
	;
	goto L206
L206:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v712 = int32(3600)
	v713 = base.I32_div_s(v711, v712)
	v714 = int32(100)
	v721 = base.I32_div_s(base.I32_extend16_s(v711-v713*v712), int32(60))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 64, 4))) = v713*v714 + base.I32_extend16_s(v721)
	v729 = F_snprintf(m, v110, v714, int32(8695541), v114-int32(-64))
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L18
	} else {
		goto L207
	}
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v729
	v954 = v110
	goto L26
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = int32(0)
	v954 = int32(8951523)
	goto L26
L209:
	;
	goto L210
L210:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v865 = v738
	goto L30
L211:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 8))) = v752
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = v750
	v781 = F_snprintf(m, v110, int32(100), int32(8664692), v114)
	mBase = m.M
	v782 = m.ExcPending
	if v782 != 0 {
		goto L18
	} else {
		goto L221
	}
L212:
	;
	v755 = v74
	goto L214
L213:
	;
	v755 = v754
	goto L214
L214:
	;
	if v755 != int32(95) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	if v755 != int32(45) {
		goto L211
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 40, 8))) = v752
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 4))) = v750
	v774 = F_snprintf(m, v110, int32(100), int32(8664699), v114+int32(32))
	mBase = m.M
	v775 = m.ExcPending
	if v775 != 0 {
		goto L18
	} else {
		goto L220
	}
L218:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 8))) = v752
	v765 = F_snprintf(m, v110, int32(100), int32(8664894), v114+int32(16))
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L18
	} else {
		goto L219
	}
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v765
	v954 = v110
	goto L26
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v774
	v954 = v110
	goto L26
L221:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v781
	v954 = v110
	goto L26
L222:
	;
	v865 = v863
	goto L30
L223:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v794 != 0 {
		goto L226
	} else {
		goto L227
	}
L224:
	;
	goto L225
L225:
	;
	v797 = v787 >> (uint(int32(16)) % 32)
	v798 = int32(65535)
	v799 = v787 & v798
	if v799 != v798 {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	v795 = int32(8808683)
	goto L228
L227:
	;
	v795 = int32(8764423)
	goto L228
L228:
	;
	v863 = v795
	goto L222
L229:
	;
	v812 = int32(8951523)
	switch v797 - int32(1) {
	case 0:
		goto L241
	case 1:
		goto L240
	default:
		v855 = v812
		goto L235
	case 3:
		goto L239
	case 4:
		goto L238
	}
L230:
	;
	if int32(5) < v797 {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v797<<(uint(int32(2))%32))), 0, 4)))
	if v807 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v811 = v807 + int32(8)
	goto L234
L233:
	;
	v811 = int32(8796173)
	goto L234
L234:
	;
	v863 = v811
	goto L222
L235:
	;
	v863 = v855
	goto L222
L236:
	;
	v847 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 1))))
	if v847 == int32(0) {
		v855 = v843
		goto L235
	} else {
		goto L253
	}
L237:
	;
	if v799 != 0 {
		goto L246
	} else {
		goto L247
	}
L238:
	;
	if base.Ui32(int32(3)) < base.Ui32(v799) {
		v855 = v812
		goto L235
	} else {
		goto L245
	}
L239:
	;
	if v799 == int32(0) {
		v843 = v812
		goto L236
	} else {
		goto L244
	}
L240:
	;
	if base.Ui32(int32(49)) < base.Ui32(v799) {
		v855 = v812
		goto L235
	} else {
		goto L243
	}
L241:
	;
	if base.Ui32(int32(1)) < base.Ui32(v799) {
		v855 = v812
		goto L235
	} else {
		goto L242
	}
L242:
	;
	v826 = int32(15895704)
	goto L237
L243:
	;
	v826 = int32(15895712)
	goto L237
L244:
	;
	v855 = v812
	goto L235
L245:
	;
	v826 = int32(15896032)
	goto L237
L246:
	;
	v827 = v826
	v829 = v799
	goto L249
L247:
	;
	v837 = v826
	goto L248
L248:
	;
	if v797 == int32(1) {
		v855 = v837
		goto L235
	} else {
		goto L252
	}
L249:
	;
	v831 = F_strlen(m, v827)
	mBase = m.M
	v833 = int32(1)
	v834 = v831 + v827 + v833
	v836 = v829 - v833
	if v836 != 0 {
		v827 = v834
		v829 = v836
		goto L249
	} else {
		goto L251
	}
L250:
	;
	v837 = v834
	goto L248
L251:
	;
	goto L250
L252:
	;
	v843 = v837
	goto L236
L253:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v797<<(uint(int32(2))%32))), 0, 4)))
	v854 = F___lctrans_impl(m, v843, v853)
	mBase = m.M
	v855 = v854
	goto L235
L254:
	;
	v946 = v945
	goto L27
L255:
	;
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v876 != 0 {
		goto L258
	} else {
		goto L259
	}
L256:
	;
	goto L257
L257:
	;
	v879 = v869 >> (uint(int32(16)) % 32)
	v880 = int32(65535)
	v881 = v869 & v880
	if v881 != v880 {
		goto L261
	} else {
		goto L262
	}
L258:
	;
	v877 = int32(8808683)
	goto L260
L259:
	;
	v877 = int32(8764423)
	goto L260
L260:
	;
	v945 = v877
	goto L254
L261:
	;
	v894 = int32(8951523)
	switch v879 - int32(1) {
	case 0:
		goto L273
	case 1:
		goto L272
	default:
		v937 = v894
		goto L267
	case 3:
		goto L271
	case 4:
		goto L270
	}
L262:
	;
	if int32(5) < v879 {
		goto L261
	} else {
		goto L263
	}
L263:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v879<<(uint(int32(2))%32))), 0, 4)))
	if v889 != 0 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v893 = v889 + int32(8)
	goto L266
L265:
	;
	v893 = int32(8796173)
	goto L266
L266:
	;
	v945 = v893
	goto L254
L267:
	;
	v945 = v937
	goto L254
L268:
	;
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 0, 1))))
	if v929 == int32(0) {
		v937 = v925
		goto L267
	} else {
		goto L285
	}
L269:
	;
	if v881 != 0 {
		goto L278
	} else {
		goto L279
	}
L270:
	;
	if base.Ui32(int32(3)) < base.Ui32(v881) {
		v937 = v894
		goto L267
	} else {
		goto L277
	}
L271:
	;
	if v881 == int32(0) {
		v925 = v894
		goto L268
	} else {
		goto L276
	}
L272:
	;
	if base.Ui32(int32(49)) < base.Ui32(v881) {
		v937 = v894
		goto L267
	} else {
		goto L275
	}
L273:
	;
	if base.Ui32(int32(1)) < base.Ui32(v881) {
		v937 = v894
		goto L267
	} else {
		goto L274
	}
L274:
	;
	v908 = int32(15895704)
	goto L269
L275:
	;
	v908 = int32(15895712)
	goto L269
L276:
	;
	v937 = v894
	goto L267
L277:
	;
	v908 = int32(15896032)
	goto L269
L278:
	;
	v909 = v908
	v911 = v881
	goto L281
L279:
	;
	v919 = v908
	goto L280
L280:
	;
	if v879 == int32(1) {
		v937 = v919
		goto L267
	} else {
		goto L284
	}
L281:
	;
	v913 = F_strlen(m, v909)
	mBase = m.M
	v915 = int32(1)
	v916 = v913 + v909 + v915
	v918 = v911 - v915
	if v918 != 0 {
		v909 = v916
		v911 = v918
		goto L281
	} else {
		goto L283
	}
L282:
	;
	v919 = v916
	goto L280
L283:
	;
	goto L282
L284:
	;
	v925 = v919
	goto L268
L285:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v879<<(uint(int32(2))%32))), 0, 4)))
	v936 = F___lctrans_impl(m, v925, v935)
	mBase = m.M
	v937 = v936
	goto L267
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v949
	if v949 != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v953 = v110
	goto L289
L288:
	;
	v953 = int32(0)
	goto L289
L289:
	;
	v954 = v953
	goto L26
L290:
	;
	if v101 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L291:
	;
	v1142 = l1 - v1129
	if base.Ui32(v1127) < base.Ui32(v1142) {
		goto L329
	} else {
		goto L330
	}
L292:
	;
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 4)))
	v1124 = v954
	v1127 = v968
	v1129 = v40
	goto L291
L293:
	;
	goto L294
L294:
	;
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 1))))
	switch v969 - int32(43) {
	case 0, 2:
		goto L296
	default:
		goto L297
	}
L295:
	;
	if v980&int32(255) != int32(48) {
		v1025 = v979
		v1028 = v981
		goto L298
	} else {
		goto L299
	}
L296:
	;
	v973 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 1, 1))))
	v974 = int32(1)
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 4)))
	v979 = v954 + v974
	v980 = v973
	v981 = v976 - v974
	goto L295
L297:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 4)))
	v979 = v954
	v980 = v969
	v981 = v972
	goto L295
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 4))) = v1028
	v1052 = int32(0)
	goto L306
L299:
	;
	v993 = v979
	v994 = v981
	goto L300
L300:
	;
	v1010 = v993 + int32(1)
	v1011 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v1011-int32(48)) {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	v1025 = v1010
	v1028 = v1017
	goto L298
L302:
	;
	v1025 = v993
	v1028 = v994
	goto L298
L303:
	;
	goto L304
L304:
	;
	v1017 = v994 - int32(1)
	if v1011 == int32(48) {
		v993 = v1010
		v994 = v1017
		goto L300
	} else {
		goto L305
	}
L305:
	;
	goto L301
L306:
	;
	v1070 = v1052 + int32(1)
	v1071 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1025+v1052)), 0, 1))))
	if base.Ui32(v1071-int32(48)) < base.Ui32(int32(10)) {
		v1052 = v1070
		goto L306
	} else {
		goto L308
	}
L307:
	;
	if base.Ui32(v1028) < base.Ui32(v101) {
		goto L309
	} else {
		goto L310
	}
L308:
	;
	goto L307
L309:
	;
	v1077 = v101
	goto L311
L310:
	;
	v1077 = v1028
	goto L311
L311:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if v1079 < int32(-1900) {
		goto L313
	} else {
		goto L314
	}
L312:
	;
	if base.Ui32(v1103) <= base.Ui32(v1028) {
		v1124 = v1025
		v1127 = v1028
		v1129 = v1104
		goto L291
	} else {
		goto L321
	}
L313:
	;
	v1097 = int32(45)
	goto L315
L314:
	;
	if v77 != int32(43) {
		v1103 = v1077
		v1104 = v40
		goto L312
	} else {
		goto L316
	}
L315:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v40)), 0, 1))) = uint8(v1097)
	v1099 = int32(1)
	v1103 = v1077 - v1099
	v1104 = v40 + v1099
	goto L312
L316:
	;
	v1091 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v1091 == int32(67) {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	v1094 = int32(3)
	goto L319
L318:
	;
	v1094 = int32(5)
	goto L319
L319:
	;
	if base.Ui32(v1028^int32(-1)+v1077+v1070) < base.Ui32(v1094) {
		v1103 = v1077
		v1104 = v40
		goto L312
	} else {
		goto L320
	}
L320:
	;
	v1097 = int32(43)
	goto L315
L321:
	;
	if base.Ui32(l1) <= base.Ui32(v1104) {
		v1124 = v1025
		v1127 = v1028
		v1129 = v1104
		goto L291
	} else {
		goto L322
	}
L322:
	;
	v1109 = v1103 + (v1028 ^ int32(-1))
	v1110 = v29 - v1104
	if base.Ui32(v1109) < base.Ui32(v1110) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1112 = v1109
	goto L325
L324:
	;
	v1112 = v1110
	goto L325
L325:
	;
	v1114 = v1112 + int32(1)
	if v1114 != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	base.MemoryFill(m, l0+v1104, int32(48), v1114)
	goto L328
L327:
	;
	goto L328
L328:
	;
	v1124 = v1025
	v1127 = v1028
	v1129 = v1114 + v1104
	goto L291
L329:
	;
	v1144 = v1127
	goto L331
L330:
	;
	v1144 = v1142
	goto L331
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 124, 4))) = v1144
	if v1144 != 0 {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	base.MemoryCopy(m, l0+v1129, v1124, v1144)
	goto L334
L333:
	;
	goto L334
L334:
	;
	v1151 = v107
	v1172 = v1144 + v1129
	goto L9
L335:
	;
	goto L8
L336:
	;
	v1202 = v1198
	goto L338
L337:
	;
	v1202 = v1188
	goto L338
L338:
	;
	v1214 = v1202
	v1227 = int32(0)
	goto L4
}
func F_sc_muladd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v70 int64
	_ = v70
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v118 int64
	_ = v118
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v128 int64
	_ = v128
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v145 int64
	_ = v145
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v152 int64
	_ = v152
	var v158 int64
	_ = v158
	var v160 int32
	_ = v160
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v176 int64
	_ = v176
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v186 int64
	_ = v186
	var v189 int64
	_ = v189
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v199 int64
	_ = v199
	var v201 int32
	_ = v201
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v210 int64
	_ = v210
	var v214 int64
	_ = v214
	var v216 int64
	_ = v216
	var v217 int64
	_ = v217
	var v218 int64
	_ = v218
	var v221 int64
	_ = v221
	var v224 int64
	_ = v224
	var v225 int64
	_ = v225
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v234 int64
	_ = v234
	var v238 int64
	_ = v238
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v249 int64
	_ = v249
	var v252 int64
	_ = v252
	var v263 int64
	_ = v263
	var v265 int64
	_ = v265
	var v266 int64
	_ = v266
	var v268 int64
	_ = v268
	var v270 int64
	_ = v270
	var v271 int64
	_ = v271
	var v280 int64
	_ = v280
	var v283 int64
	_ = v283
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v293 int64
	_ = v293
	var v294 int64
	_ = v294
	var v300 int64
	_ = v300
	var v303 int64
	_ = v303
	var v315 int64
	_ = v315
	var v319 int64
	_ = v319
	var v322 int64
	_ = v322
	var v336 int64
	_ = v336
	var v338 int64
	_ = v338
	var v341 int64
	_ = v341
	var v344 int64
	_ = v344
	var v345 int64
	_ = v345
	var v351 int64
	_ = v351
	var v354 int64
	_ = v354
	var v360 int64
	_ = v360
	var v366 int64
	_ = v366
	var v369 int64
	_ = v369
	var v372 int64
	_ = v372
	var v378 int64
	_ = v378
	var v384 int64
	_ = v384
	var v390 int64
	_ = v390
	var v396 int64
	_ = v396
	var v400 int64
	_ = v400
	var v405 int64
	_ = v405
	var v430 int64
	_ = v430
	var v433 int64
	_ = v433
	var v482 int64
	_ = v482
	var v485 int64
	_ = v485
	var v491 int64
	_ = v491
	var v494 int64
	_ = v494
	var v499 int64
	_ = v499
	var v501 int64
	_ = v501
	var v502 int64
	_ = v502
	var v538 int64
	_ = v538
	var v541 int64
	_ = v541
	var v544 int64
	_ = v544
	var v547 int64
	_ = v547
	var v555 int64
	_ = v555
	var v595 int32
	_ = v595
	var v596 int64
	_ = v596
	var v597 int64
	_ = v597
	var v601 int64
	_ = v601
	var v603 int64
	_ = v603
	var v605 int64
	_ = v605
	var v608 int64
	_ = v608
	var v614 int64
	_ = v614
	var v616 int64
	_ = v616
	var v624 int64
	_ = v624
	var v672 int64
	_ = v672
	var v673 int64
	_ = v673
	var v675 int64
	_ = v675
	var v678 int64
	_ = v678
	var v681 int64
	_ = v681
	var v684 int64
	_ = v684
	var v695 int64
	_ = v695
	var v697 int64
	_ = v697
	var v716 int64
	_ = v716
	var v730 int64
	_ = v730
	var v734 int64
	_ = v734
	var v737 int64
	_ = v737
	var v743 int64
	_ = v743
	var v746 int64
	_ = v746
	var v751 int64
	_ = v751
	var v761 int64
	_ = v761
	var v830 int64
	_ = v830
	var v831 int64
	_ = v831
	var v838 int64
	_ = v838
	var v841 int64
	_ = v841
	var v844 int64
	_ = v844
	var v847 int64
	_ = v847
	var v863 int64
	_ = v863
	var v908 int64
	_ = v908
	var v911 int64
	_ = v911
	var v941 int64
	_ = v941
	var v944 int64
	_ = v944
	var v990 int64
	_ = v990
	var v993 int64
	_ = v993
	var v1018 int64
	_ = v1018
	var v1021 int64
	_ = v1021
	var v1024 int64
	_ = v1024
	var v1027 int64
	_ = v1027
	var v1030 int64
	_ = v1030
	var v1033 int64
	_ = v1033
	var v1036 int64
	_ = v1036
	var v1039 int64
	_ = v1039
	var v1042 int64
	_ = v1042
	var v1045 int64
	_ = v1045
	var v1048 int64
	_ = v1048
	var v1053 int64
	_ = v1053
	var v1055 int64
	_ = v1055
	var v1060 int64
	_ = v1060
	var v1063 int64
	_ = v1063
	var v1072 int64
	_ = v1072
	var v1073 int64
	_ = v1073
	var v1074 int64
	_ = v1074
	var v1076 int64
	_ = v1076
	var v1077 int64
	_ = v1077
	var v1086 int64
	_ = v1086
	var v1087 int64
	_ = v1087
	var v1088 int64
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1107 int64
	_ = v1107
	var v1108 int64
	_ = v1108
	var v1109 int64
	_ = v1109
	var v1112 int64
	_ = v1112
	var v1114 int32
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1130 int64
	_ = v1130
	var v1132 int64
	_ = v1132
	var v1135 int64
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1153 int64
	_ = v1153
	var v1155 int64
	_ = v1155
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1164 int32
	_ = v1164
	var v1170 int64
	_ = v1170
	var v1172 int64
	_ = v1172
	var v1175 int64
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1203 int64
	_ = v1203
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1215 int64
	_ = v1215
	var v1218 int64
	_ = v1218
	var v1220 int64
	_ = v1220
	var v1223 int64
	_ = v1223
	var v1232 int32
	_ = v1232
	var v1240 int32
	_ = v1240
	var v1246 int64
	_ = v1246
	var v1248 int64
	_ = v1248
	var v1254 int32
	_ = v1254
	var v1257 int32
	_ = v1257
	var v1260 int64
	_ = v1260
	var v1263 int64
	_ = v1263
	var v1265 int64
	_ = v1265
	var v1268 int64
	_ = v1268
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1284 int64
	_ = v1284
	var v1293 int32
	_ = v1293
	v53 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v54 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(2))), 0, 4))))
	v62 = l1 + int32(5)
	v63 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	v64 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 1))))
	v70 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(7))), 0, 4))))
	v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(10))), 0, 4))))
	v75 = l1 + int32(13)
	v76 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	v77 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 2, 1))))
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(15))), 0, 4))))
	v85 = l1 + int32(18)
	v86 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 2))))
	v87 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))))
	v92 = l1 + int32(21)
	v93 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
	v94 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 1))))
	v100 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(23))), 0, 4))))
	v102 = l1 + int32(26)
	v103 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	v104 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 1))))
	v110 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(28))), 0, 4))))
	v111 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v112 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v118 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(2))), 0, 4))))
	v120 = l2 + int32(5)
	v121 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	v122 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 2, 1))))
	v128 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(7))), 0, 4))))
	v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(10))), 0, 4))))
	v133 = l2 + int32(13)
	v134 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 2))))
	v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 2, 1))))
	v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(15))), 0, 4))))
	v143 = l2 + int32(18)
	v144 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))))
	v145 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 1))))
	v150 = l2 + int32(21)
	v151 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))))
	v152 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 2, 1))))
	v158 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(23))), 0, 4))))
	v160 = l2 + int32(26)
	v161 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 2))))
	v162 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 2, 1))))
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4))))
	v169 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v170 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	v176 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(2))), 0, 4))))
	v178 = l3 + int32(5)
	v179 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 2))))
	v180 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 2, 1))))
	v186 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(7))), 0, 4))))
	v189 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(10))), 0, 4))))
	v191 = l3 + int32(13)
	v192 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))))
	v193 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 2, 1))))
	v199 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(15))), 0, 4))))
	v201 = l3 + int32(18)
	v202 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 2))))
	v203 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 2, 1))))
	v208 = l3 + int32(21)
	v209 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 2))))
	v210 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 2, 1))))
	v214 = int64(5)
	v216 = int64(2097151)
	v217 = int64(base.Ui64(v158)>>(uint(v214)%64)) & v216
	v218 = int64(2)
	v221 = int64(base.Ui64(v103|v104<<(uint(int64(16))%64))>>(uint(v218)%64)) & v216
	v224 = (v151 | v152<<(uint(int64(16))%64)) & v216
	v225 = int64(7)
	v227 = int64(4294967295)
	v228 = int64(base.Ui64(v110)>>(uint(v225)%64)) & v227
	v234 = int64(base.Ui64(v161|v162<<(uint(int64(16))%64))>>(uint(v218)%64)) & v216
	v238 = int64(base.Ui64(v100)>>(uint(v214)%64)) & v216
	v244 = int64(base.Ui64(v168)>>(uint(v225)%64)) & v227
	v246 = (v93 | v94<<(uint(int64(16))%64)) & v216
	v249 = int64(3)
	v252 = int64(base.Ui64(v144|v145<<(uint(int64(16))%64))>>(uint(v249)%64)) & v216
	v263 = int64(base.Ui64(v86|v87<<(uint(int64(16))%64))>>(uint(v249)%64)) & v216
	v265 = v252*v228 + v221*v224 + v217*v238 + v234*v246 + v244*v263
	v266 = int64(21)
	v268 = v217*v221 + v224*v228 + v234*v238 + v244*v246 + int64(base.Ui64(v265)>>(uint(v266)%64))
	v270 = v268 & v216
	v271 = int64(-1442968)
	v280 = v221*v234 + v217*v228 + v238*v244
	v283 = v221*v244 + v228*v234 + int64(base.Ui64(v280)>>(uint(v266)%64))
	v285 = v283 & v216
	v286 = int64(-1430509)
	v293 = v280&v216 + int64(base.Ui64(v268)>>(uint(v266)%64))
	v294 = int64(-1626855)
	v300 = int64(6)
	v303 = int64(base.Ui64(v141)>>(uint(v300)%64)) & v216
	v315 = int64(base.Ui64(v83)>>(uint(v300)%64)) & v216
	v319 = int64(1)
	v322 = int64(base.Ui64(v134|v135<<(uint(int64(16))%64))>>(uint(v319)%64)) & v216
	v336 = int64(base.Ui64(v76|v77<<(uint(int64(16))%64))>>(uint(v319)%64)) & v216
	v338 = v221*v303 + v322*v228 + v224*v246 + v238*v252 + v217*v263 + v234*v315 + v244*v336
	v341 = v224*v238 + v303*v228 + v221*v252 + v217*v246 + v234*v263 + v244*v315 + int64(base.Ui64(v338)>>(uint(v266)%64))
	v344 = v265&v216 + int64(base.Ui64(v341)>>(uint(v266)%64))
	v345 = int64(-997804)
	v351 = int64(base.Ui64(v118)>>(uint(v214)%64)) & v216
	v354 = (v111 | v112<<(uint(int64(16))%64)) & v216
	v360 = int64(base.Ui64(v121|v122<<(uint(int64(16))%64))>>(uint(v218)%64)) & v216
	v366 = int64(base.Ui64(v128)>>(uint(v225)%64)) & v216
	v369 = int64(4)
	v372 = int64(base.Ui64(v131)>>(uint(v369)%64)) & v216
	v378 = int64(base.Ui64(v73)>>(uint(v369)%64)) & v216
	v384 = int64(base.Ui64(v70)>>(uint(v225)%64)) & v216
	v390 = int64(base.Ui64(v60)>>(uint(v214)%64)) & v216
	v396 = int64(base.Ui64(v63|v64<<(uint(int64(16))%64))>>(uint(v218)%64)) & v216
	v400 = (v53 | v54<<(uint(int64(16))%64)) & v216
	v405 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(23))), 0, 4))))
	v430 = v263*v351 + v246*v354 + v315*v360 + v336*v366 + v378*v372 + v322*v384 + v303*v396 + v224*v400 + v252*v390 + (v209|v210<<(uint(int64(16))%64))&v216
	v433 = v351*v246 + v354*v238 + v360*v263 + v366*v315 + v372*v336 + v322*v378 + v303*v384 + v224*v390 + v252*v396 + v217*v400 + int64(base.Ui64(v405)>>(uint(v214)%64))&v216 + int64(base.Ui64(v430)>>(uint(v266)%64))
	v482 = v336*v351 + v315*v354 + v378*v360 + v384*v366 + v396*v372 + v322*v390 + v303*v400 + int64(base.Ui64(v199)>>(uint(v300)%64))&v216
	v485 = v315*v351 + v263*v354 + v336*v360 + v378*v366 + v384*v372 + v322*v396 + v303*v390 + v252*v400 + int64(base.Ui64(v202|v203<<(uint(int64(16))%64))>>(uint(v249)%64))&v216 + int64(base.Ui64(v482)>>(uint(v266)%64))
	v491 = v293*v286 + v270*v294 + v344*v271 + int64(base.Ui64(v485)>>(uint(v266)%64)) + v430&v216
	v494 = v270*v271 + v285*v286 + v293*v294 + v344*v345 + v433&v216 + v491>>(uint(v266)%64)
	v499 = v228 * v244
	v501 = int64(base.Ui64(v499) >> (uint(v266) % 64))
	v502 = int64(-683900)
	v538 = v221*v372 + v228*v366 + v238*v322 + v246*v303 + v224*v315 + v263*v252 + v217*v336 + v234*v378 + v244*v384
	v541 = v221*v322 + v228*v372 + v238*v303 + v224*v263 + v246*v252 + v217*v315 + v234*v336 + v244*v378 + int64(base.Ui64(v538)>>(uint(v266)%64))
	v544 = v501*v502 + v338&v216 + int64(base.Ui64(v541)>>(uint(v266)%64))
	v547 = v341&v216 + v544>>(uint(v266)%64)
	v555 = v499&v216 + int64(base.Ui64(v283)>>(uint(v266)%64))
	v595 = l3 + int32(26)
	v596 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 2))))
	v597 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 2, 1))))
	v601 = int64(2)
	v603 = int64(2097151)
	v605 = v238*v351 + v221*v354 + v246*v360 + v263*v366 + v315*v372 + v336*v322 + v303*v378 + v224*v396 + v252*v384 + v217*v390 + v234*v400 + int64(base.Ui64(v596|v597<<(uint(int64(16))%64))>>(uint(v601)%64))&v603
	v608 = v555*v286 + v285*v294 + v270*v345 + v293*v271 + v344*int64(-1960495) + int64(base.Ui64(v433)>>(uint(v266)%64)) + v605&v603
	v614 = int64(-683900)
	v616 = int64(-1960495)
	v624 = int64(-997804)
	v672 = v221*v360 + v228*v351 + v238*v366 + v246*v372 + v263*v322 + v315*v303 + v224*v378 + v336*v252 + v217*v384 + v234*v396 + v244*v390
	v673 = int64(21)
	v675 = v221*v366 + v228*v360 + v238*v372 + v246*v322 + v263*v303 + v224*v336 + v315*v252 + v217*v378 + v234*v384 + v244*v396 + int64(base.Ui64(v672)>>(uint(v673)%64))
	v678 = v285*v614 + v501*v624 + v555*v616 + v538&v603 + int64(base.Ui64(v675)>>(uint(v673)%64))
	v681 = v555*v614 + v501*v616 + v541&v603 + v678>>(uint(v673)%64)
	v684 = v544&v603 + v681>>(uint(v673)%64)
	v695 = int64(-1626855)
	v697 = int64(-1430509)
	v716 = int64(1)
	v730 = int64(4)
	v734 = v384*v351 + v378*v354 + v396*v360 + v390*v366 + v400*v372 + int64(base.Ui64(v189)>>(uint(v730)%64))&v603
	v737 = v378*v351 + v336*v354 + v384*v360 + v396*v366 + v390*v372 + v322*v400 + int64(base.Ui64(v192|v193<<(uint(int64(16))%64))>>(uint(v716)%64))&v603 + int64(base.Ui64(v734)>>(uint(v673)%64))
	v743 = v344*v697 + int64(base.Ui64(v737)>>(uint(v673)%64)) + v482&v603
	v746 = v344*v695 + v270*v697 + v485&v603 + v743>>(uint(v673)%64)
	v751 = v681 & v603
	v761 = int64(-1442968)
	v830 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(28))), 0, 4))))
	v831 = int64(7)
	v838 = v221*v351 + v228*v354 + v238*v360 + v246*v366 + v263*v372 + v315*v322 + v336*v303 + v224*v384 + v252*v378 + v217*v396 + v234*v390 + v244*v400 + int64(base.Ui64(v830)>>(uint(v831)%64))&int64(4294967295) + int64(base.Ui64(v605)>>(uint(v673)%64))
	v841 = v285*v624 + v501*v695 + v555*v761 + v270*v614 + v293*v616 + v672&v603 + int64(base.Ui64(v838)>>(uint(v673)%64))
	v844 = v285*v616 + v501*v761 + v555*v624 + v293*v614 + v675&v603 + v841>>(uint(v673)%64)
	v847 = v678&v603 + v844>>(uint(v673)%64)
	v863 = v844 & v603
	v908 = v285*v761 + v501*v697 + v555*v695 + v270*v616 + v293*v624 + v344*v614 + v838&v603 + v608>>(uint(v673)%64)
	v911 = v841&v603 + v908>>(uint(v673)%64)
	v941 = v390*v351 + v396*v354 + v400*v360 + int64(base.Ui64(v179|v180<<(uint(int64(16))%64))>>(uint(v601)%64))&v603
	v944 = v396*v351 + v384*v354 + v390*v360 + v400*v366 + int64(base.Ui64(v186)>>(uint(v831)%64))&v603 + int64(base.Ui64(v941)>>(uint(v673)%64))
	v990 = v400*v354 + (v169|v170<<(uint(int64(16))%64))&v603
	v993 = v400*v351 + v390*v354 + int64(base.Ui64(v176)>>(uint(int64(5))%64))&v603 + int64(base.Ui64(v990)>>(uint(v673)%64))
	v1018 = v911*v697 + v990&v603
	v1021 = v863*v697 + v993&v603 + v911*v695 + v1018>>(uint(v673)%64)
	v1024 = v941&v603 + int64(base.Ui64(v993)>>(uint(v673)%64)) + v863*v695 + v911*v761 + v847*v697 + v1021>>(uint(v673)%64)
	v1027 = v751*v697 + v944&v603 + v863*v761 + v911*v624 + v847*v695 + v1024>>(uint(v673)%64)
	v1030 = v734&v603 + int64(base.Ui64(v944)>>(uint(v673)%64)) + v751*v695 + v684*v697 + v863*v624 + v911*v616 + v847*v761 + v1027>>(uint(v673)%64)
	v1033 = v547*v697 + v737&v603 + v751*v761 + v684*v695 + v863*v616 + v911*v614 + v847*v624 + v1030>>(uint(v673)%64)
	v1036 = v547*v695 + v743&v603 + v751*v624 + v684*v761 + v863*v614 + v847*v616 + v1033>>(uint(v673)%64)
	v1039 = v547*v761 + v746&v603 + v751*v616 + v684*v624 + v847*v614 + v1036>>(uint(v673)%64)
	v1042 = v547*v624 + v746>>(uint(v673)%64) + v751*v614 + v491&v603 + v684*v616 + v1039>>(uint(v673)%64)
	v1045 = v684*v614 + v547*v616 + v494&v603 + v1042>>(uint(v673)%64)
	v1048 = v494>>(uint(v266)%64) + v547*v502 + v608&v603 + v1045>>(uint(v673)%64)
	v1053 = v1048>>(uint(v673)%64) + v908&v603
	v1055 = v1053 >> (uint(v673) % 64)
	v1060 = v1055*v697 + v1018&v603
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v1060)
	v1063 = int64(base.Ui64(v1060) >> (uint(int64(8)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v1063)
	v1072 = v1055*v695 + v1021&v603 + v1060>>(uint(v673)%64)
	v1073 = int64(11)
	v1074 = int64(base.Ui64(v1072) >> (uint(v1073) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v1074)
	v1076 = int64(3)
	v1077 = int64(base.Ui64(v1072) >> (uint(v1076) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v1077)
	v1086 = v1055*v761 + v1024&v603 + v1072>>(uint(v673)%64)
	v1087 = int64(6)
	v1088 = int64(base.Ui64(v1086) >> (uint(v1087) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v1088)
	v1091 = int32(16)
	v1093 = int32(31)
	v1095 = base.I32_wrap_i64(v1072)
	v1096 = int32(5)
	v1098 = int32(base.Ui32(base.I32_wrap_i64(v1060))>>(uint(v1091)%32))&v1093 | v1095<<(uint(v1096)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v1098)
	v1107 = v1055*v624 + v1027&v603 + v1086>>(uint(v673)%64)
	v1108 = int64(9)
	v1109 = int64(base.Ui64(v1107) >> (uint(v1108) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))) = uint8(v1109)
	v1112 = int64(base.Ui64(v1107) >> (uint(v716) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v1112)
	v1114 = int32(19)
	v1116 = int32(3)
	v1118 = base.I32_wrap_i64(v1086)
	v1119 = int32(2)
	v1121 = int32(base.Ui32(v1095)>>(uint(v1114)%32))&v1116 | v1118<<(uint(v1119)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v1121)
	v1130 = v1055*v616 + v1030&v603 + v1107>>(uint(v673)%64)
	v1132 = int64(base.Ui64(v1130) >> (uint(int64(12)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v1132)
	v1135 = int64(base.Ui64(v1130) >> (uint(v730) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v1135)
	v1137 = int32(14)
	v1139 = int32(127)
	v1141 = base.I32_wrap_i64(v1107)
	v1142 = int32(7)
	v1144 = int32(base.Ui32(v1118)>>(uint(v1137)%32))&v1139 | v1141<<(uint(v1142)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))) = uint8(v1144)
	v1153 = v1055*v614 + v1033&v603 + v1130>>(uint(v673)%64)
	v1155 = int64(base.Ui64(v1153) >> (uint(v831) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v1155)
	v1159 = int32(15)
	v1161 = base.I32_wrap_i64(v1130)
	v1164 = int32(base.Ui32(v1141)>>(uint(int32(17))%32))&v1159 | v1161<<(uint(int32(4))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v1164)
	v1170 = v1036&v603 + v1153>>(uint(v673)%64)
	v1172 = int64(base.Ui64(v1170) >> (uint(int64(10)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v1172)
	v1175 = int64(base.Ui64(v1170) >> (uint(v601) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v1175)
	v1179 = int32(1)
	v1181 = base.I32_wrap_i64(v1153)
	v1184 = int32(base.Ui32(v1161)>>(uint(int32(20))%32))&v1179 | v1181<<(uint(v1179)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v1184)
	v1190 = base.I32_wrap_i64(v1170)
	v1193 = int32(base.Ui32(v1181)>>(uint(v1159)%32))&int32(63) | v1190<<(uint(int32(6))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))) = uint8(v1193)
	v1203 = v1039&v603 + v1170>>(uint(v673)%64)
	v1204 = base.I32_wrap_i64(v1203)
	v1207 = int32(base.Ui32(v1190)>>(uint(int32(18))%32))&v1142 | v1204<<(uint(v1116)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v1207)
	v1215 = v1042&v603 + v1203>>(uint(v673)%64)
	v1218 = v1045&v603 + v1215>>(uint(v673)%64)
	v1220 = int64(base.Ui64(v1218) >> (uint(v1073) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))) = uint8(v1220)
	v1223 = int64(base.Ui64(v1218) >> (uint(v1076) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v1223)
	v1232 = base.I32_wrap_i64(v1215)
	v1240 = int32(0)
	__sv4, __sv4__h = base.Simd_p_i8x16_splat(int32(base.Ui32(v1204) >> (uint(v1096) % 32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v1179, int32(base.Ui32(v1204)>>(uint(int32(13))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, v1119, v1232)
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, v1116, int32(base.Ui32(v1232)>>(uint(int32(8))%32)))
	base.Simd_p_v128_store32_lane(m, l0, v1114, v1240, __sv1, __sv1__h)
	v1246 = v1048&v603 + v1218>>(uint(v673)%64)
	v1248 = int64(base.Ui64(v1246) >> (uint(v1087) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))) = uint8(v1248)
	v1254 = base.I32_wrap_i64(v1218)
	v1257 = int32(base.Ui32(v1232)>>(uint(v1091)%32))&v1093 | v1254<<(uint(v1096)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))) = uint8(v1257)
	v1260 = v1246 >> (uint(v673) % 64)
	v1263 = v1260 + v1053&v603
	v1265 = int64(base.Ui64(v1263) >> (uint(int64(17)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))) = uint8(v1265)
	v1268 = int64(base.Ui64(v1263) >> (uint(v1108) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))) = uint8(v1268)
	v1274 = base.I32_wrap_i64(v1246)
	v1277 = int32(base.Ui32(v1254)>>(uint(v1114)%32))&v1116 | v1274<<(uint(v1119)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v1277)
	v1284 = base.I64_extend_i32_u(int32(base.Ui32(base.I32_wrap_i64(v1260)+base.I32_wrap_i64(v1053)) >> (uint(v1179) % 32)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))) = uint8(v1284)
	v1293 = int32(base.Ui32(v1274)>>(uint(v1137)%32))&v1139 | base.I32_wrap_i64(v1263)<<(uint(v1142)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v1293)
	return
}
func F_smart_read_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v10 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v184
L2:
	;
	goto L5
L3:
	;
	goto L4
L4:
	;
	v36 = l0 + int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v42 = v37
	goto L11
L5:
	;
	v20 = F_json_read_keyname_chr(m, l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v27 != 0 {
		v184 = int32(-1)
		goto L1
	} else {
		goto L10
	}
L7:
	;
	return int32(0)
L8:
	;
	if v20 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	goto L4
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32) int32)(m, v45, v36, v42, v46)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v74 - v48
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75<<(uint(int32(2))%32)+int32(15990556))), 0, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L7
	} else {
		goto L25
	}
L13:
	;
	goto L12
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v48
	if v48 <= int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v55) < base.Ui32(v56) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v59) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v58 = int32(14)
	goto L20
L19:
	;
	v58 = int32(0)
	goto L20
L20:
	;
	v74 = v55
	v75 = v58
	goto L13
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v63 = v62 + v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v63
	v74 = v63
	v75 = int32(12)
	goto L13
L22:
	;
	goto L23
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v67 = v66 + v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(int32(2))%32))), 15989504, 4)))
	if v71 == int32(16) {
		v42 = v67
		goto L11
	} else {
		goto L24
	}
L24:
	;
	v74 = v67
	v75 = v71
	goto L13
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v85
	v87 = int32(-1)
	if v83 != 0 {
		v184 = v87
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v90) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v176
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v184 = v178
	goto L1
L28:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v176 = v93
	goto L27
L29:
	;
	goto L30
L30:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	goto L31
L31:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v103 < v94 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v176 = v102 - v167
	goto L27
L33:
	;
	goto L32
L34:
	;
	v108 = v102
	goto L35
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, v112, v36, v108, v113)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L7
	} else {
		goto L38
	}
L36:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v144 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L37:
	;
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v115
	if v115 <= int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v123) < base.Ui32(v124) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v127) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	v126 = int32(14)
	goto L44
L43:
	;
	v126 = int32(0)
	goto L44
L44:
	;
	v143 = v126
	goto L37
L45:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v130 + v115
	v143 = int32(12)
	goto L37
L46:
	;
	goto L47
L47:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v135 = v134 + v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v135
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(int32(2))%32))), 15989504, 4)))
	if v139 == int32(16) {
		v108 = v135
		goto L35
	} else {
		goto L48
	}
L48:
	;
	v143 = v139
	goto L37
L49:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154*int32(60)+v143<<(uint(int32(2))%32)+int32(15990016))), 0, 4)))
	v163 = m.T0[v162].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L7
	} else {
		goto L52
	}
L50:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	if v147 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	return int32(-1)
L52:
	;
	if v163 == int32(0) {
		goto L31
	} else {
		goto L53
	}
L53:
	;
	v184 = v87
	goto L1
}
func F_sort_one_index_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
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
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v140 int64
	_ = v140
	var v148 int64
	_ = v148
	var v154 int64
	_ = v154
	var v162 int64
	_ = v162
	var v163 int64
	_ = v163
	var v173 int64
	_ = v173
	var v184 int64
	_ = v184
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v221 int64
	_ = v221
	var v225 int64
	_ = v225
	var v229 int64
	_ = v229
	var v235 int64
	_ = v235
	var v236 int64
	_ = v236
	var v237 int64
	_ = v237
	var v241 int64
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int64
	_ = v260
	var v263 int64
	_ = v263
	var v264 int32
	_ = v264
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v308 int64
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int64
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v391 int32
	_ = v391
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	v17 = m.G0
	v19 = v17 - int32(144)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	v23 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8))) = v22 + v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4))) = l2
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101544, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = v19 + int32(116) - v30
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 2))))
	v34 = v32 + v33
	if base.Ui32(v31) <= base.Ui32(v34+int32(32768)) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v19 + int32(144)
	return v434
L2:
	;
	F__ma_check_print_error(m, l0, int32(8580753), int32(0))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L7
	} else {
		goto L72
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4))) = v59 + v60
	v67 = F__ma_fetch_keypage(m, v19+int32(40), l1, l2, l3, int32(0), v59)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L7
	} else {
		goto L13
	}
L4:
	;
	v52 = F_my_malloc(m, v34, int32(65552))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	if base.B2i32(base.Ui32(int32(4096)) < base.Ui32(v34))&base.B2i32(base.Ui32(v31) <= base.Ui32(v34+int32(65536))) != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v48 = v19 - (v34+int32(15))&int32(262128)
	m.G0 = v48
	v59 = v48
	v60 = v32
	v61 = int32(1)
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	if v52 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v59 = v52
	v60 = v58
	v61 = int32(0)
	goto L3
L10:
	;
	F_my_free(m, v59)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L7
	} else {
		goto L71
	}
L11:
	;
	v408 = int32(1)
	if v61 != 0 {
		v434 = v408
		goto L1
	} else {
		goto L70
	}
L12:
	;
	v380 = m.G1
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+int32(368))), 0, 4)))
	goto L68
L13:
	;
	if v67 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(1464))), 0, 4))))
	v73 = m.G1
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(368))), 0, 4)))
	goto L17
L15:
	;
	goto L16
L16:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
	if v91 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L17:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v78 = base.I64_div_u_s(l3, v72)
	v80 = v19 + int32(120)
	v82 = F_longlong10_to_str(m, v78, v80, int32(-10))
	mBase = m.M
	goto L18
L18:
	;
	if v77 != int32(126) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v80
	F__ma_check_print_error(m, l0, int32(8515598), v19+int32(16))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L7
	} else {
		goto L20
	}
L20:
	;
	goto L11
L21:
	;
	v338 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	v340 = v338 - v339
	if v340 != 0 {
		goto L56
	} else {
		goto L57
	}
L22:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 1))))
	if v94 != int32(4) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1380, 4)))
	v100 = v97 + v98 + v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4))) = v100
	v105 = int32(0) - v91
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
	v114 = v100
	goto L26
L25:
	;
	goto L24
L26:
	;
	if v91 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v125 = v114 - v91
	switch v91 - int32(1) {
	case 0:
		goto L33
	case 1:
		goto L34
	case 2:
		goto L35
	case 3:
		goto L36
	case 4:
		goto L37
	case 5:
		goto L38
	case 6:
		goto L39
	default:
		v260 = int64(-1)
		goto L32
	}
L29:
	;
	v273 = v114
	goto L30
L30:
	;
	if base.Ui32(v97+v106) <= base.Ui32(v273) {
		goto L21
	} else {
		goto L43
	}
L31:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	F__ma_kpointer(m, l1, v264+v105, v266)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L7
	} else {
		goto L40
	}
L32:
	;
	v263 = v260
	goto L31
L33:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v260 = base.I64_extend_i32_u(v256 * v257)
	goto L32
L34:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1, 1))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v263 = base.I64_extend_i32_u(v247 * (v248 | v249<<(uint(int32(8))%32)))
	goto L31
L35:
	;
	v235 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v236 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 2, 1))))
	v237 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1, 1))))
	v241 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v263 = v235 * (v236 | v237<<(uint(int64(8))%64) | v241<<(uint(int64(16))%64))
	goto L31
L36:
	;
	v219 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v220 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3, 1))))
	v221 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 2, 1))))
	v225 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 1, 1))))
	v229 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v263 = v219 * (v220 | v221<<(uint(int64(8))%64) | v225<<(uint(int64(16))%64) | v229<<(uint(int64(24))%64))
	goto L31
L37:
	;
	v198 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v199 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(1))), 0, 4)))
	v210 = int32(8)
	v263 = v198 * (v199<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v204^base.I32_rotr(v204, int32(16)))&int32(-16711936))>>(uint(v210)%32))^base.I32_rotr(v204, v210)))
	goto L31
L38:
	;
	v162 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v163 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))))
	v173 = int64(8)
	v184 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(4))), 0, 2))))
	v263 = v162 * (v163<<(uint(int64(40))%64)&int64(280375465082880) | v163<<(uint(int64(24))%64)&int64(1095216660480) | (v163<<(uint(v173)%64)&int64(4278190080) | int64(base.Ui64(v163)>>(uint(v173)%64))&int64(16711680) | (v184<<(uint(v173)%64)&int64(65280) | int64(base.Ui64(v184<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L31
L39:
	;
	v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4))))
	v131 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))))
	v140 = int64(16)
	v148 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 2))))
	v154 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))))
	v263 = v130 * (v131<<(uint(int64(48))%64)&int64(71776119061217280) | (v131<<(uint(int64(32))%64)&int64(280375465082880) | v131<<(uint(v140)%64)&int64(1095216660480)) | (v131&int64(4278190080) | v148<<(uint(v140)%64)&int64(16711680) | (v154 | v148&int64(65280))))
	goto L31
L40:
	;
	v269 = F_sort_one_index_2(m, l0, l1, l2, v263, l4)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L7
	} else {
		goto L41
	}
L41:
	;
	if v269 != 0 {
		goto L11
	} else {
		goto L42
	}
L42:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v273 = v271
	goto L30
L43:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 4)))
	v281 = m.T0[v280].(func(*base.Module, int32, int32, int32, int32) int32)(m, v19+int32(92), v277, v91, v19+int32(112))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	if v281 == int32(0) {
		goto L21
	} else {
		goto L45
	}
L45:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 1))))
	if v285 != int32(4) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v114 = v321
	goto L26
L47:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	if v289 != int32(255) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v303 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+v301)), 0, 1))))
	if int32(0) <= v303 {
		goto L46
	} else {
		goto L52
	}
L49:
	;
	v301 = v289 + int32(1)
	goto L48
L50:
	;
	goto L51
L51:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 2, 1))))
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 1, 1))))
	v301 = v294 | v295<<(uint(int32(8))%32) + int32(3)
	goto L48
L52:
	;
	v308 = F__ma_row_pos_from_key(m, v19+int32(92))
	mBase = m.M
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 112, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1372, 4)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	F__ma_dpointer(m, v21, v309+v105-v311, v313)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L7
	} else {
		goto L53
	}
L53:
	;
	v316 = F_sort_one_index_2(m, l0, l1, v21+int32(1004), v308, l4)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L7
	} else {
		goto L54
	}
L54:
	;
	if v316 != 0 {
		goto L11
	} else {
		goto L55
	}
L55:
	;
	goto L46
L56:
	;
	base.MemoryFill(m, v339+v59, int32(0), v340)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 46, 2))))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 140, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 136, 4))) = v21
	v350 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1464, 4))))
	v351 = base.I64_div_u_s(v22, v350)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 128, 8))) = v351
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1408, 4)))
	v356 = m.T0[v355].(func(*base.Module, int32) int32)(m, v19+int32(120))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 120, 4)))
	v361 = F_my_pwrite(m, l4, v358, v344, v22, v345&int32(36))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L7
	} else {
		goto L60
	}
L60:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1412, 4)))
	m.T0[v365].(func(*base.Module, int32, int32))(m, v361, v19+int32(120))
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L7
	} else {
		goto L61
	}
L61:
	;
	if v361 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v368 = m.G1
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(368))), 0, 4)))
	goto L65
L63:
	;
	goto L64
L64:
	;
	v377 = int32(0)
	if v61 == v377 {
		v411 = v377
		goto L10
	} else {
		goto L67
	}
L65:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v372
	F__ma_check_print_error(m, l0, int32(8697308), v19)
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L7
	} else {
		goto L66
	}
L66:
	;
	goto L11
L67:
	;
	v434 = v377
	goto L1
L68:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v80
	F__ma_check_print_error(m, l0, int32(8697262), v19+int32(32))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L7
	} else {
		goto L69
	}
L69:
	;
	goto L11
L70:
	;
	v411 = v408
	goto L10
L71:
	;
	v434 = v411
	goto L1
L72:
	;
	v434 = int32(-1)
	goto L1
}
func F_sprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v11 = F_vsnprintf(m, l0, int32(2147483647), l1, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v11
	}
}
func F_srv_monitor_task(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v195 int64
	_ = v195
	var v201 int64
	_ = v201
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v287 int64
	_ = v287
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v328 int64
	_ = v328
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v334 int64
	_ = v334
	var v346 int32
	_ = v346
	var v347, v347__h uint64
	_, _ = v347, v347__h
	var v364 int32
	_ = v364
	var v365, v365__h uint64
	_, _ = v365, v365__h
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v371, v371__h uint64
	_, _ = v371, v371__h
	var v374, v374__h uint64
	_, _ = v374, v374__h
	var v375, v375__h uint64
	_, _ = v375, v375__h
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381, v381__h uint64
	_, _ = v381, v381__h
	var v391 int32
	_ = v391
	var v392, v392__h uint64
	_, _ = v392, v392__h
	var v409 int32
	_ = v409
	var v410, v410__h uint64
	_, _ = v410, v410__h
	var v413, v413__h uint64
	_, _ = v413, v413__h
	var v416, v416__h uint64
	_, _ = v416, v416__h
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v420, v420__h uint64
	_, _ = v420, v420__h
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426, v426__h uint64
	_, _ = v426, v426__h
	var v434 int32
	_ = v434
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	v10 = m.G0
	v12 = v10 - int32(160)
	m.G0 = v12
	v16 = base.AtomicLoad32_8u(m, int32(27742984), int32(0))
	if v16&int32(1) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = F__Z11log_get_lsnv(m)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L10
	}
L2:
	;
	v20 = F___cxa_guard_acquire(m, int32(27742984))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	if v20 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742976, 0, 8))) = v26
	F___cxa_guard_release(m, int32(27742984))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L1
L7:
	;
	F__ZN2ib5fatalD2Ev(m, v113)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L3
	} else {
		goto L88
	}
L8:
	;
	v182 = m.G0
	v184 = v182 - int32(16)
	m.G0 = v184
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8))) = int64(0)
	v189 = int64(1000000000)
	v192 = F___wasi_clock_time_get(m, int32(0), v189, v184+int32(8))
	mBase = m.M
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 8, 8)))
	v195 = base.I64_div_u_s(v193, v189)
	goto L46
L9:
	;
	v174 = F__ZN2ib4warnD2Ev(m, v143)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L3
	} else {
		goto L42
	}
L10:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742976, 0, 8)))
	if base.Ui64(v34) <= base.Ui64(v31) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742976, 0, 8))) = v31
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617404, 0, 4)))
	v40 = int32(27617400)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 8))) = int64(0)
	v45 = int32(27617456)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617456, 0, 4)))
	v50 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617456, 0, 4))) = (v47 + int32(1)) & v50
	v54 = v47 << (uint(v50) % 32)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 27617424, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 27617424, 4))) = v41
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 27617428, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 27617428, 4))) = v39
	v59 = int32(27617408)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617408, 0, 4))) = v61 + (v41 - v55)
	v65 = int32(27617412)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617412, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617412, 0, 4))) = v67 + (v39 - v57)
	v74 = m.G0
	v75 = int32(16)
	v76 = v74 - v75
	m.G0 = v76
	v79 = F___clock_gettime(m, int32(0), v76)
	mBase = m.M
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 8)))
	v81 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))))
	m.G0 = v76 + v75
	v88 = base.I64_div_u_s(v81, int64(1000))
	v89 = v80*int64(1000000) + v88
	goto L14
L12:
	;
	goto L13
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8545317), int32(8701563), int32(1046))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L3
	} else {
		goto L41
	}
L14:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740928, 0, 4)))
	v94 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18739584), int32(0), 8)))))
	if base.Ui64(v89) <= base.Ui64(v94-int64(1)) {
		goto L8
	} else {
		goto L15
	}
L15:
	;
	v100 = base.I64_div_u_s(v89-v94, int64(1000000))
	v101 = base.I32_wrap_i64(v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = v101
	if base.Ui32(v91) <= base.Ui32(v101) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	F__ZNK10buf_pool_t16print_flush_infoEv(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v128 = int32(base.Ui32(v91) >> (uint(int32(2)) % 32))
	if v128 == v101 {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	base.MemoryFill(m, v12+int32(12), int32(0), int32(140))
	goto L20
L20:
	;
	goto L23
L22:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZN2ib5fatalD2Ev(m, v120)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L3
	} else {
		goto L28
	}
L23:
	;
	v113 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12+int32(12))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v115 = int32(16874480)
	v117 = F_strlen(m, v115)
	mBase = m.M
	v118 = F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m, v113, v115, v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		v120 = v113
		goto L22
	} else {
		goto L27
	}
L25:
	;
	v120 = v91
	goto L22
L26:
	;
	goto L24
L27:
	;
	goto L7
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	v137 = v12 + int32(12)
	base.MemoryFill(m, v137, int32(0), int32(140))
	v143 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v137)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L3
	} else {
		goto L33
	}
L30:
	;
	if int32(base.Ui32(v91)>>(uint(int32(1))%32)) == v101 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if v128*int32(3) != v101 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	goto L29
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4))) = int32(8895889)
	goto L34
L34:
	;
	v149 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v143, v12+int32(156))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v162 = int32(m.ExcTag)
	v163 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v166 = F__ZN2ib4warnD2Ev(m, v143)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L3
	} else {
		goto L40
	}
L37:
	;
	v153 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v149, v12+int32(152))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4))) = int32(8593830)
	v159 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v153, v12+int32(156))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L9
L40:
	;
	{
		m.ExcTag = uint32(v162)
		m.ExcVals[0] = uint64(v163)
		m.ExcPending = 1
	}
	goto L3
L41:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L42:
	;
	goto L8
L43:
	;
	v285 = F___pthread_mutex_lock(m, int32(27742924))
	mBase = m.M
	v287 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742952, 0, 8)))
	goto L70
L44:
	;
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742960, 0, 8)))
	goto L48
L46:
	;
	goto L47
L47:
	;
	m.G0 = v184 + int32(16)
	goto L44
L48:
	;
	if base.F64_ge(base.F64_convert_i64_s(v195-v201), float64(15)) == int32(0) {
		goto L43
	} else {
		goto L49
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742960, 0, 8))) = v195
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742796, 0, 1))))
	if v211 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v248 != 0 {
		goto L43
	} else {
		goto L62
	}
L51:
	;
	v213 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742972, 0, 1))))
	if v213 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742960, 0, 8))) = int64(0)
	goto L50
L54:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v228 = int32(0)
	v230 = F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_(m, v227, v225, v228, v228)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L3
	} else {
		goto L58
	}
L55:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4)))
	v225 = base.B2i32(base.Ui32(v215) < base.Ui32(int32(2)))
	goto L54
L56:
	;
	goto L57
L57:
	;
	v219 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742972, 0, 1))) = uint8(v219)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4))) = int32(0)
	v225 = v219
	goto L54
L58:
	;
	if v230 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v234 = int32(27742968)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4))) = v236 + int32(1)
	goto L50
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4))) = int32(0)
	goto L50
L62:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742740, 0, 4)))
	if v250 == int32(0) {
		goto L43
	} else {
		goto L63
	}
L63:
	;
	v254 = F___pthread_mutex_lock(m, int32(27742832))
	mBase = m.M
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742860, 0, 4)))
	F_rewind(m, v256)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L3
	} else {
		goto L64
	}
L64:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742860, 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4)))
	v265 = int32(0)
	v267 = F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_(m, v260, base.B2i32(base.Ui32(v262) < base.Ui32(int32(2))), v265, v265)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L3
	} else {
		goto L65
	}
L65:
	;
	v269 = int32(27742968)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4)))
	if v267 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v275 = int32(0)
	goto L68
L67:
	;
	v275 = v272 + int32(1)
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742968, 0, 4))) = v275
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742860, 0, 4)))
	v279 = F__Z15os_file_set_eofP8_IO_FILE(m, v278)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L3
	} else {
		goto L69
	}
L69:
	;
	v282 = F___pthread_mutex_unlock(m, int32(27742832))
	mBase = m.M
	goto L43
L70:
	;
	if base.F64_lt(base.F64_convert_i64_s(v195-v287), float64(60)) == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27742952, 0, 8))) = v195
	v297 = int32(27616696)
	v298 = int32(0)
	v299 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v297, int32(0), 4)))))
	v303 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616688), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616720, 0, 4))) = v303
	v308 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27616692), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616724, 0, 4))) = v308
	v313 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v297, int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616728, 0, 4))) = v313
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616704, 0, 4))) = v298
	goto L74
L72:
	;
	goto L73
L73:
	;
	v445 = F___pthread_mutex_unlock(m, int32(27742924))
	mBase = m.M
	m.G0 = v12 + int32(160)
	return
L74:
	;
	v321 = m.G0
	v323 = v321 - int32(16)
	m.G0 = v323
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 8))) = int64(0)
	v328 = int64(1000000000)
	v331 = F___wasi_clock_time_get(m, int32(0), v328, v323+int32(8))
	mBase = m.M
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 8)))
	v334 = base.I64_div_u_s(v332, v328)
	goto L79
L75:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27616712, 0, 8))) = v334
	v346 = int32(-8192)
	v347, v347__h = 0x0, 0x0
	goto L81
L77:
	;
	goto L75
L79:
	;
	goto L80
L80:
	;
	m.G0 = v323 + int32(16)
	goto L77
L81:
	;
	v364 = int32(0)
	v375, v375__h = base.Simd_p_fx191(m, v346+int32(27576448)-int32(-8192), v346, v347, v347__h)
	v377 = v346 + int32(256)
	if v377 != 0 {
		v346 = v377
		v347, v347__h = v375, v375__h
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v378 = int32(0)
	v381, v381__h = base.Simd_p_fx96(m, v375, v375__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v381, v381__h)
	base.Simd_p_v128_store32_lane(m, v378, int32(27584640), v378, __sv1, __sv1__h)
	v391 = int32(-8192)
	v392, v392__h = 0x0, 0x0
	goto L84
L83:
	;
	goto L82
L84:
	;
	v409 = int32(0)
	v420, v420__h = base.Simd_p_fx192(m, v391+int32(27568192)-int32(-8192), v391, v392, v392__h)
	v422 = v391 + int32(256)
	if v422 != 0 {
		v391 = v422
		v392, v392__h = v420, v420__h
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v423 = int32(0)
	v426, v426__h = base.Simd_p_fx96(m, v420, v420__h)
	__sv2, __sv2__h = base.Simd_p_fx97(m, v426, v426__h)
	base.Simd_p_v128_store32_lane(m, v423, int32(27576384), v423, __sv2, __sv2__h)
	F__Z20buf_refresh_io_statsv(m)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L3
	} else {
		goto L87
	}
L86:
	;
	goto L85
L87:
	;
	goto L73
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F_srv_purge_worker_task_low(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v11 = F___pthread_mutex_lock(m, int32(18740992))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741024, 0, 4)))
	if v13 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L18
	} else {
		goto L23
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8782483), int32(8701563), int32(1389))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L18
	} else {
		goto L22
	}
L4:
	;
	v15 = v13
	goto L7
L5:
	;
	goto L6
L6:
	;
	v69 = F___pthread_mutex_unlock(m, int32(18740992))
	mBase = m.M
	return
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v20 != int32(13) {
		goto L3
	} else {
		goto L9
	}
L8:
	;
	goto L6
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741020, 0, 4)))
	if v24 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741032, 0, 4)))
	v29 = v15 + v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v37 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v28)), 0, 4))) = v32
	v37 = v32
	goto L11
L13:
	;
	goto L14
L14:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741028, 0, 4))) = v35
	v37 = v35
	goto L11
L15:
	;
	v40 = v37 + v28
	goto L17
L16:
	;
	v40 = int32(18741020)
	goto L17
L17:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = int64(0)
	v45 = int32(18741020)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741020, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741020, 0, 4))) = v47 - int32(1)
	v52 = F___pthread_mutex_unlock(m, int32(18740992))
	mBase = m.M
	v53 = F__Z10thd_to_trxPK3THD(m, v9)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 92, 4))) = v53
	F__Z15que_run_threadsP9que_thr_t(m, v15)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v60 = F___pthread_mutex_lock(m, int32(18740992))
	mBase = m.M
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741024, 0, 4)))
	if v62 != 0 {
		v15 = v62
		goto L7
	} else {
		goto L21
	}
L21:
	;
	goto L8
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F_sslconnect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int64
	_ = v93
	var v104 int32
	_ = v104
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = F_wolfSSL_new(m, v8)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v9 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v15 = F_wc_GetErrorNodeErr(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v20 = F_wolfSSL_clear(m, v9)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v15
	return int32(1)
L7:
	;
	v22 = F_wolfSSL_get_session(m, v9)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v26 = F_ClientSessionToSession(m, v22)
	mBase = m.M
	if l2 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v9 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	goto L9
L11:
	;
	if v26 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = l2
	goto L10
L13:
	;
	if v9 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	goto L13
L15:
	;
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 456, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 452, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v9 + int32(452)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v9 + int32(456)
	goto L13
L17:
	;
	if v9 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = l1
	goto L20
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v50 = F_wolfSSL_set_options(m, v9, int32(268435456))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L25
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = l1
	goto L24
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = v9
	goto L27
L26:
	;
	v76 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = v76
	if v9 == v76 {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v59 = F_wolfSSL_connect(m, v9)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L29
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = int32(0)
	v69 = F_wc_GetErrorNodeErr(m)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L1
	} else {
		goto L33
	}
L29:
	;
	if int32(0) < v59 {
		goto L26
	} else {
		goto L30
	}
L30:
	;
	v63 = F_handle_ssl_io_error(m, l1, v59)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	if v63 == int32(0) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v69
	F_wolfSSL_free(m, v9)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	return int32(1)
L35:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	F_my_free(m, v86)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L39
	}
L36:
	;
	v82 = int32(-1)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 452, 4)))
	v82 = v81
	goto L35
L39:
	;
	v89 = int32(0)
	base.MemoryFill(m, l1, v89, int32(240))
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16017580, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v89)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = int64(-1)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16017588, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = int32(1901)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = int32(1902)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = int32(1916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 172, 4))) = int32(1906)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = int32(1907)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4))) = int32(1905)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4))) = int32(1917)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4))) = int32(1918)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 188, 4))) = int32(1919)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4))) = int32(1920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4))) = int32(1921)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = int32(1922)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = int32(1904)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = int32(1903)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 4))) = int32(1923)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = int32(1924)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4))) = int32(1925)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 4))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v83
	if v89 <= v84 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v147 = base.I32_rem_u_s(v84, int32(1000))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	if v149 < int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v201 = v89
	goto L42
L42:
	;
	if v85 < int32(0) {
		v224 = v201
		goto L58
	} else {
		goto L59
	}
L43:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v155 = int32(base.Ui32(v152) >> (uint(int32(31)) % 32))
	goto L45
L44:
	;
	v155 = v89
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v84 - v147
	v157 = int32(0)
	v161 = m.G0
	v163 = v161 - int32(16)
	m.G0 = v163
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	if v166 < v157 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v201 = v195
	goto L42
L47:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v172 = int32(base.Ui32(v169) >> (uint(int32(31)) % 32))
	goto L49
L48:
	;
	v172 = v157
	goto L49
L49:
	;
	if v172 == v155 {
		v195 = v157
		goto L50
	} else {
		goto L51
	}
L50:
	;
	m.G0 = v163 + int32(16)
	goto L46
L51:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v174 < int32(0) {
		v195 = v157
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v172 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v182 = int32(0)
	goto L55
L54:
	;
	v182 = int32(4)
	goto L55
L55:
	;
	v183 = v177&int32(-5) | v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v183
	if v183 == v177 {
		v195 = v157
		goto L50
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v183
	v188 = F_fcntl(m, v174, int32(4), v163)
	mBase = m.M
	if v188 != int32(-1) {
		v195 = v188
		goto L50
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v177
	v195 = int32(-1)
	goto L50
L58:
	;
	return base.B2i32(v224 != int32(0))
L59:
	;
	v205 = base.I32_rem_u_s(v85, int32(1000))
	v207 = int32(0)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	if v208 < v207 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4)))
	v214 = int32(base.Ui32(v211) >> (uint(int32(31)) % 32))
	goto L62
L61:
	;
	v214 = v207
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4))) = v85 - v205
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 4)))
	if v216 == int32(0) {
		v224 = v201
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v220 = m.T0[v216].(func(*base.Module, int32, int32, int32) int32)(m, l1, int32(1), v214)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v224 = v220 | v201
	goto L58
}
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v6 == int32(0) {
		v29 = v5
		v30 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v30 - v29
L2:
	;
	if v5 != v6 {
		v29 = v5
		v30 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = int32(1)
	v14 = l0 + v10
	v15 = l1 + v10
	goto L4
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v19 == int32(0) {
		v29 = v18
		v30 = v19
		goto L1
	} else {
		goto L6
	}
L5:
	;
	v29 = v18
	v30 = v19
	goto L1
L6:
	;
	v22 = int32(1)
	if v18 == v19 {
		v14 = v14 + v22
		v15 = v15 + v22
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L5
}
func F_strncpy(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	if (l0^l1)&int32(3) != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	if v170 != 0 {
		goto L46
	} else {
		goto L47
	}
L2:
	;
	v170 = int32(0)
	v172 = v163
	goto L1
L3:
	;
	v144 = v136
	v145 = v137
	v146 = v138
	goto L40
L4:
	;
	if v126 == int32(0) {
		v163 = v127
		goto L2
	} else {
		goto L39
	}
L5:
	;
	v126 = l2
	v127 = l0
	v128 = l1
	goto L4
L6:
	;
	goto L7
L7:
	;
	v12 = int32(0)
	v13 = base.B2i32(l2 != v12)
	if l1&int32(3) == v12 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v90 == int32(0) {
		v163 = v88
		goto L2
	} else {
		goto L30
	}
L9:
	;
	v87 = l2
	v88 = l0
	v89 = l1
	v90 = v13
	goto L8
L10:
	;
	goto L11
L11:
	;
	if l2 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v87 = l2
	v88 = l0
	v89 = l1
	v90 = v13
	goto L8
L13:
	;
	goto L14
L14:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v20)
	if v20 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v170 = l2
	v172 = l0
	goto L1
L16:
	;
	goto L17
L17:
	;
	v24 = int32(1)
	v25 = l0 + v24
	v27 = l2 - v24
	v28 = int32(0)
	v31 = l1 + v24
	if v31&int32(3) == v28 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v87 = v27
	v88 = v25
	v89 = v31
	v90 = base.B2i32(v27 != v28)
	goto L8
L19:
	;
	if v27 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v38)
	if v38 == int32(0) {
		v170 = v27
		v172 = v25
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v42 = int32(2)
	v43 = l0 + v42
	v45 = l2 - v42
	v46 = int32(0)
	v49 = l1 + v42
	if v49&int32(3) == v46 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v87 = v45
	v88 = v43
	v89 = v49
	v90 = base.B2i32(v45 != v46)
	goto L8
L23:
	;
	if v45 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v56)
	if v56 == int32(0) {
		v170 = v45
		v172 = v43
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v60 = int32(3)
	v61 = l0 + v60
	v63 = l2 - v60
	v64 = int32(0)
	v67 = l1 + v60
	if v67&v60 == v64 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v87 = v63
	v88 = v61
	v89 = v67
	v90 = base.B2i32(v63 != v64)
	goto L8
L27:
	;
	if v63 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v74)
	if v74 == int32(0) {
		v170 = v63
		v172 = v61
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v78 = int32(4)
	v83 = l2 - v78
	v87 = v83
	v88 = l0 + v78
	v89 = l1 + v78
	v90 = base.B2i32(v83 != int32(0))
	goto L8
L30:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v94 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v170 = v87
	v172 = v88
	goto L1
L32:
	;
	goto L33
L33:
	;
	if base.Ui32(v87) < base.Ui32(int32(4)) {
		v126 = v87
		v127 = v88
		v128 = v89
		goto L4
	} else {
		goto L34
	}
L34:
	;
	v101 = v87
	v102 = v88
	v103 = v89
	goto L35
L35:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v111 = int32(-2139062144)
	if (int32(16843008)-v108|v108)&v111 != v111 {
		v136 = v101
		v137 = v102
		v138 = v103
		goto L3
	} else {
		goto L37
	}
L36:
	;
	v126 = v121
	v127 = v117
	v128 = v119
	goto L4
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v108
	v116 = int32(4)
	v117 = v102 + v116
	v119 = v103 + v116
	v121 = v101 - v116
	if base.Ui32(int32(3)) < base.Ui32(v121) {
		v101 = v121
		v102 = v117
		v103 = v119
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v136 = v126
	v137 = v127
	v138 = v128
	goto L3
L40:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))) = uint8(v150)
	if v150 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v163 = v155
	goto L2
L42:
	;
	v170 = v144
	v172 = v145
	goto L1
L43:
	;
	goto L44
L44:
	;
	v154 = int32(1)
	v155 = v145 + v154
	v159 = v144 - v154
	if v159 != 0 {
		v144 = v159
		v145 = v155
		v146 = v146 + v154
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	base.MemoryFill(m, v172, int32(0), v170)
	goto L48
L47:
	;
	goto L48
L48:
	;
	return l0
}
func F_struct_end_cm(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v4<<(uint(int32(2))%32))), 0, 4)))
		v10 = v8
	} else {
		v10 = int32(0)
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10*int32(60)+int32(15990040))), 0, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F_sw_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v10 != l1 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v267 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v267
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v273 | int32(32)
	return v226
L2:
	;
	return v262
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = v13 - v10
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v21 != v10 {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	goto L5
L5:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v107 == int32(0) {
		v247 = v106
		goto L22
	} else {
		goto L23
	}
L6:
	;
	if v102 == int32(-1) {
		v262 = int32(-1)
		goto L2
	} else {
		goto L21
	}
L7:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v84 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v84
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v90 | int32(32)
	v102 = v44
	goto L6
L8:
	;
	v102 = v80
	goto L6
L9:
	;
	v23 = int32(-1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v26 = F_sw_write(m, l0, v21, v24-v21)
	mBase = m.M
	if v26 == v23 {
		v80 = v23
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	if v31 == int32(0) {
		v65 = v30
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v69
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v69 + v72
	v80 = v14
	goto L8
L14:
	;
	if v14 == int32(0) {
		v65 = v30
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v37 = v10
	v40 = v14
	v42 = v30
	goto L16
L16:
	;
	v44 = F_mbtowc(m, v42, v37, v40)
	mBase = m.M
	if v44 < int32(0) {
		goto L7
	} else {
		goto L18
	}
L17:
	;
	v65 = v53
	goto L13
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v49 = v47 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v53 = v51 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v53
	if v49 == int32(0) {
		v65 = v53
		goto L13
	} else {
		goto L19
	}
L19:
	;
	v58 = v40 - v44
	if v58 != 0 {
		v37 = v37 + v44
		v40 = v58
		v42 = v53
		goto L16
	} else {
		goto L20
	}
L20:
	;
	goto L17
L21:
	;
	goto L5
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(0)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v251
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v251
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v251 + v254
	v262 = l2
	goto L2
L23:
	;
	if l2 == int32(0) {
		v247 = v106
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v113 = l1
	v116 = l2
	v118 = v106
	goto L25
L25:
	;
	if v113 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v247 = v235
	goto L22
L27:
	;
	if v226 < int32(0) {
		goto L1
	} else {
		goto L61
	}
L28:
	;
	v226 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	if v116 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v226 = v222
	goto L27
L32:
	;
	v215 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4))) = int32(25)
	v222 = int32(-1)
	goto L31
L33:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v128 = base.I32_extend8_s(v127)
	if int32(0) <= v128 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	if v118 != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v135 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v127
	goto L39
L38:
	;
	goto L39
L39:
	;
	v226 = base.B2i32(v128 != int32(0))
	goto L27
L40:
	;
	if v118 == int32(0) {
		v222 = int32(1)
		goto L31
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v146 = v127 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v146) {
		goto L32
	} else {
		goto L44
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v128 & int32(57343)
	v226 = int32(1)
	goto L27
L44:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146<<(uint(int32(2))%32))), 8960560, 4)))
	if base.Ui32(v116) <= base.Ui32(int32(3)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v154 = int32(6)
	if v151<<(uint(v116*v154-v154)%32) < int32(0) {
		goto L32
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 1, 1))))
	v163 = int32(base.Ui32(v161) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v163-int32(16)|(v163+v151>>(uint(int32(26))%32))) {
		goto L32
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	v176 = v161 - int32(128) | v151<<(uint(int32(6))%32)
	if int32(0) <= v176 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	if v118 == int32(0) {
		v222 = int32(2)
		goto L31
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 2, 1))))
	v186 = v184 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v186) {
		goto L32
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v176
	v226 = int32(2)
	goto L27
L54:
	;
	v190 = v176 << (uint(int32(6)) % 32)
	v191 = v186 | v190
	if int32(0) <= v190 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if v118 == int32(0) {
		v222 = int32(3)
		goto L31
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 3, 1))))
	v201 = v199 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v201) {
		goto L32
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v191
	v226 = int32(3)
	goto L27
L59:
	;
	if v118 == int32(0) {
		v222 = int32(4)
		goto L31
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v201 | v191<<(uint(int32(6))%32)
	v226 = int32(4)
	goto L27
L61:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v231 = v229 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v235 = v233 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v235
	if v231 == int32(0) {
		v247 = v235
		goto L22
	} else {
		goto L62
	}
L62:
	;
	v240 = v116 - v226
	if v240 != 0 {
		v113 = v113 + v226
		v116 = v240
		v118 = v235
		goto L25
	} else {
		goto L63
	}
L63:
	;
	goto L26
}
func F_swprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v58 int64
	_ = v58
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l3
	v14 = m.G0
	v16 = v14 - int32(400)
	m.G0 = v16
	v18 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4))) = l1 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 136, 4))) = l0
	v24 = int32(136)
	base.MemoryFill(m, v16, v5, v24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = int32(256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = int32(66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v16 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v16 + v24
	if l1 == v5 {
		v309 = v18
		m.G0 = v16 + int32(400)
		m.G0 = v11 + int32(16)
		return v309
	} else {
		if l1 < int32(0) {
			v44 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(61)
			v309 = v18
			m.G0 = v16 + int32(400)
			m.G0 = v11 + int32(16)
			return v309
		} else {
			v47 = m.G0
			v49 = v47 - int32(192)
			m.G0 = v49
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 188, 4))) = l3
			v54 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(176))), 0, 4))) = v54
			v58 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(168))), 0, 8))) = v58
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(160))), 0, 8))) = v58
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 152, 8))) = v58
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 144, 8))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 184, 4))) = l3
			v74 = F_wprintf_core(m, v54, l2, v49+int32(184), v49, v49+int32(144))
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				if v74 < int32(0) {
					v207 = int32(-1)
					m.G0 = v49 + int32(192)
					v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
					if v221 != int32(0) {
						v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
						v226 = F_sw_write(m, v16, v221, v224-v221)
						mBase = m.M
						if v226 == int32(-1) {
						} else {
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
							if v231 == int32(0) {
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(0)
							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v269
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v269
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v269 + v272
						}
					} else {
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
						v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
						if v231 == int32(0) {
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(0)
						v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v269
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v269
						v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v269 + v272
					}
					if base.Ui32(l1) <= base.Ui32(v207) {
						v305 = int32(-1)
					} else {
						v305 = v207
					}
					v309 = v305
					m.G0 = v16 + int32(400)
					m.G0 = v11 + int32(16)
					return v309
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
					if int32(0) <= v82 {
						v89 = m.G1
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(4))), 0, 4)))
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
						if v93 == v94&int32(-1073741825) {
							v143 = int32(0)
						} else {
							v101 = v16 + int32(72)
							v102 = int32(0)
							v104 = base.AtomicRmwCmpxchg32(m, v101, v102, v102, v93)
							if v104 == v102 {
							} else {
								v107 = int32(0)
								v109 = v93 | int32(1073741824)
								v111 = base.AtomicRmwCmpxchg32(m, v101, v107, v107, v109)
								if v111 == v107 {
								} else {
									v114 = v111
									for {
										if v114&int32(1073741824) != 0 {
											v126 = v114
											F___wait(m, v101, int32(0), v126)
											mBase = m.M
										} else {
											v122 = v114 | int32(1073741824)
											v124 = base.AtomicRmwCmpxchg32(m, v101, int32(0), v114, v122)
											if v124 != v114 {
											} else {
												v126 = v122
												F___wait(m, v101, int32(0), v126)
												mBase = m.M
											}
										}
										v130 = int32(0)
										v132 = base.AtomicRmwCmpxchg32(m, v101, v130, v130, v109)
										if v132 != 0 {
											v114 = v132
											continue
										} else {
											break
										}
										break
									}
								}
							}
							v143 = int32(1)
						}
						v146 = base.B2i32(v143 == int32(0))
					} else {
						v146 = int32(1)
					}
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
					if v148 < int32(0) {
						v153 = int32(0)
					} else {
						v152 = F___lockfile(m, v16)
						mBase = m.M
						v153 = v152
					}
					v154 = int32(0)
					v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4)))
					if v156 == v154 {
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
						if v162 != 0 {
							v163 = int32(8960528)
						} else {
							v163 = int32(8960504)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 128, 4))) = v163
					} else {
					}
					v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
					if v165 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = int32(1)
					} else {
					}
					if base.B2i32(v153 == v154) == int32(0) {
						F___unlockfile(m, v16)
						mBase = m.M
					} else {
					}
					v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v173 & int32(-33)
					v181 = F_wprintf_core(m, v16, l2, v49+int32(184), v49, v49+int32(144))
					mBase = m.M
					v182 = m.ExcPending
					if v182 != 0 {
						return int32(0)
					} else {
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						v184 = int32(32)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v183 | v173&v184
						if v183&v184 != 0 {
							v191 = int32(-1)
						} else {
							v191 = v181
						}
						if v146 != 0 {
							v207 = v191
						} else {
							v194 = v16 + int32(72)
							for {
								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
								v198 = int32(0)
								v200 = base.AtomicRmwCmpxchg32(m, v194, v198, v197, v198)
								if v197 != v200 {
									continue
								} else {
									break
								}
								break
							}
							if v197&int32(1073741824) != 0 {
								F___wasilibc_futex_wake_wasix(m, v194, int32(1))
								mBase = m.M
							} else {
							}
							v207 = v191
						}
						m.G0 = v49 + int32(192)
						v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4)))
						v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
						if v221 != int32(0) {
							v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
							v226 = F_sw_write(m, v16, v221, v224-v221)
							mBase = m.M
							if v226 == int32(-1) {
							} else {
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
								v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
								if v231 == int32(0) {
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(0)
								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v269
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v269
								v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v269 + v272
							}
						} else {
							v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
							v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
							if v231 == int32(0) {
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4))) = int32(0)
							v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v269
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v269
							v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v269 + v272
						}
						if base.Ui32(l1) <= base.Ui32(v207) {
							v305 = int32(-1)
						} else {
							v305 = v207
						}
						v309 = v305
						m.G0 = v16 + int32(400)
						m.G0 = v11 + int32(16)
						return v309
					}
				}
			}
		}
	}
}
