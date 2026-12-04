package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___newlocale(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int64
	_ = v238
	var v240 int32
	_ = v240
	var v244 int64
	_ = v244
	var v250 int64
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	F___lock(m, int32(18919124))
	mBase = m.M
	v12 = F___get_locale(m, v2, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v12
	if v12 == int32(-1) {
		v254 = v2
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v255 = int32(18919124)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	if int32(0) <= v257 {
		goto L69
	} else {
		goto L70
	}
L4:
	;
	v20 = F___get_locale(m, int32(1), l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v20
	if v20 == int32(-1) {
		v254 = v2
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v26 = F___get_locale(m, int32(2), l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v26
	if v26 == int32(-1) {
		v254 = v2
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v32 = F___get_locale(m, int32(3), l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v32
	if v32 == int32(-1) {
		v254 = v2
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v38 = F___get_locale(m, int32(4), l0)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v38
	if v38 == int32(-1) {
		v254 = v2
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v44 = F___get_locale(m, int32(5), l0)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = v44
	if v44 == int32(-1) {
		v254 = v2
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v49 = int32(8962632)
	goto L17
L15:
	;
	if v78 == int32(0) {
		v254 = v49
		goto L3
	} else {
		goto L24
	}
L16:
	;
	goto L15
L17:
	;
	v59 = v7 + int32(8)
	v60 = v49
	v61 = int32(24)
	goto L18
L18:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v65 == v66 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v78 = v65 - v66
	goto L16
L20:
	;
	v68 = int32(1)
	v73 = v61 - v68
	if v73 != 0 {
		v59 = v59 + v68
		v60 = v60 + v68
		v61 = v73
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v78 = int32(0)
	goto L16
L24:
	;
	v83 = int32(8962656)
	goto L27
L25:
	;
	if v112 == int32(0) {
		v254 = v83
		goto L3
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	v93 = v7 + int32(8)
	v94 = v83
	v95 = int32(24)
	goto L28
L28:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	if v99 == v100 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v112 = v99 - v100
	goto L26
L30:
	;
	v102 = int32(1)
	v107 = v95 - v102
	if v107 != 0 {
		v93 = v93 + v102
		v94 = v94 + v102
		v95 = v107
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	v112 = int32(0)
	goto L26
L34:
	;
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27464352, 0, 1))))
	if v118 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v124 = F___get_locale(m, int32(0), int32(8953159))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v164 = int32(27464304)
	goto L46
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464304, 0, 4))) = v124
	v130 = F___get_locale(m, int32(1), int32(8953159))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464308, 0, 4))) = v130
	v136 = F___get_locale(m, int32(2), int32(8953159))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464312, 0, 4))) = v136
	v142 = F___get_locale(m, int32(3), int32(8953159))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L1
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464316, 0, 4))) = v142
	v148 = F___get_locale(m, int32(4), int32(8953159))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464320, 0, 4))) = v148
	v154 = F___get_locale(m, int32(5), int32(8953159))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464324, 0, 4))) = v154
	v158 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27464352, 0, 1))) = uint8(v158)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464304, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464328, 0, 4))) = v162
	goto L37
L44:
	;
	if v193 == int32(0) {
		v254 = v164
		goto L3
	} else {
		goto L53
	}
L45:
	;
	goto L44
L46:
	;
	v174 = v7 + int32(8)
	v175 = v164
	v176 = int32(24)
	goto L47
L47:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 1))))
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v180 == v181 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v193 = v180 - v181
	goto L45
L49:
	;
	v183 = int32(1)
	v188 = v176 - v183
	if v188 != 0 {
		v174 = v174 + v183
		v175 = v175 + v183
		v176 = v188
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	goto L48
L52:
	;
	v193 = int32(0)
	goto L45
L53:
	;
	v198 = int32(27464328)
	goto L56
L54:
	;
	if v227 == int32(0) {
		v254 = v198
		goto L3
	} else {
		goto L63
	}
L55:
	;
	goto L54
L56:
	;
	v208 = v7 + int32(8)
	v209 = v198
	v210 = int32(24)
	goto L57
L57:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 1))))
	if v214 == v215 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v227 = v214 - v215
	goto L55
L59:
	;
	v217 = int32(1)
	v222 = v210 - v217
	if v222 != 0 {
		v208 = v208 + v217
		v209 = v209 + v217
		v210 = v222
		goto L57
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	goto L58
L62:
	;
	v227 = int32(0)
	goto L55
L63:
	;
	v233 = F_dlmalloc(m, int32(24))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	if v233 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v254 = int32(0)
	goto L3
L66:
	;
	goto L67
L67:
	;
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 8))) = v238
	v240 = int32(16)
	v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(24))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v240)), 0, 8))) = v244
	v250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v240)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+int32(8))), 0, 8))) = v250
	v254 = v233
	goto L3
L68:
	;
	m.G0 = v7 + int32(32)
	return v254
L69:
	;
	goto L68
L70:
	;
	goto L71
L71:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919124, 0, 4)))
	v266 = base.AtomicRmwCmpxchg32(m, v255, int32(0), v262, v262+int32(2147483647))
	if v262 != v266 {
		goto L71
	} else {
		goto L73
	}
L72:
	;
	if v262 == int32(-2147483647) {
		goto L69
	} else {
		goto L74
	}
L73:
	;
	goto L72
L74:
	;
	F___wasilibc_futex_wake_wasix(m, v255, int32(1))
	mBase = m.M
	goto L69
}
func F_native_password_auth_hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(int32(20)) <= base.Ui32(v11) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(20)
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
		v17 = F_strlen(m, v16)
		mBase = m.M
		v19 = m.G0
		v20 = int32(112)
		v21 = v19 - v20
		m.G0 = v21
		v24 = v21 + int32(12)
		v25 = F_wc_InitSha(m, v24)
		mBase = m.M
		v28 = F_wc_ShaUpdate(m, v24, v16, v17)
		mBase = m.M
		v31 = F_wc_ShaFinal(m, v24, v8)
		mBase = m.M
		m.G0 = v21 + v20
		v37 = m.G0
		v38 = int32(112)
		v39 = v37 - v38
		m.G0 = v39
		v42 = v39 + int32(12)
		v43 = F_wc_InitSha(m, v42)
		mBase = m.M
		v46 = F_wc_ShaUpdate(m, v42, v8, int32(20))
		mBase = m.M
		v49 = F_wc_ShaFinal(m, v42, l1)
		mBase = m.M
		m.G0 = v39 + v38
		v55 = int32(0)
	} else {
		v55 = int32(1)
	}
	m.G0 = v8 + int32(32)
	return v55
}
