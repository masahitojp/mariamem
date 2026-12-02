package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7Manager6finishEP7Sessionjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int64
	_ = v111
	var v117 int32
	_ = v117
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int64
	_ = v196
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = int64(0)
	goto L6
L1:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v226 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L2:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 8))) = v196 + int64(1)
	F__ZNSt3__218condition_variable10notify_oneEv(m, l0+int32(120))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L72
	} else {
		goto L76
	}
L3:
	;
	v221 = int32(1)
	goto L1
L4:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L72
	} else {
		goto L75
	}
L5:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v187)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L72
	} else {
		goto L74
	}
L6:
	;
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v176 = int32(m.ExcTag)
	v177 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v13+int32(8))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L72
	} else {
		goto L73
	}
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v22 = l0 + v19<<(uint(int32(3))%32)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 216, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 220, 4)))
	if v24 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v27 = base.AtomicRmwAdd32(m, v24, int32(4), int32(1))
	goto L12
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v23
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v24
	if v29 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v33 = base.AtomicRmwAdd32(m, v29, int32(4), int32(-1))
	if v33 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v43 = v23
	goto L15
L15:
	;
	if v43 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	goto L19
L17:
	;
	goto L18
L18:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v43 = v42
	goto L15
L19:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	m.T0[v37].(func(*base.Module, int32))(m, v29)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v29)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L8
	} else {
		goto L23
	}
L21:
	;
	goto L8
L22:
	;
	goto L20
L23:
	;
	goto L18
L24:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L8
	} else {
		goto L44
	}
L25:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L8
	} else {
		goto L43
	}
L26:
	;
	if l1 != v43 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v47 != 0 {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
	if v48 != 0 {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 222, 1))))
	if v49 != 0 {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 291, 1))) = uint8(v50)
	goto L31
L31:
	;
	v53 = v43 + int32(16)
	F__ZNSt3__25mutex4lockEv(m, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v88 = int32(m.ExcTag)
	v89 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L8
	} else {
		goto L42
	}
L34:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 223, 1))) = uint8(v57)
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 216, 1))))
	F__ZNSt3__25mutex6unlockEv(m, v53)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	if l3 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 232, 4))) = int32(4)
	F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m, l0, v13+int32(8))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L33
	} else {
		goto L41
	}
L37:
	;
	if v59&int32(1) == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v68 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 280, 1))) = uint8(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 232, 4))) = int32(5)
	F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m, l0, v13+int32(8))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	v221 = v68
	goto L1
L41:
	;
	goto L24
L42:
	;
	{
		m.ExcTag = uint32(v88)
		m.ExcVals[0] = uint64(v89)
		m.ExcPending = 1
	}
	goto L8
L43:
	;
	goto L3
L44:
	;
	v99 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v99)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v103 = v101 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v103
	F__ZNSt3__25mutex4lockEv(m, v103)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L8
	} else {
		goto L45
	}
L45:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 217, 1))))
	if v108 != 0 {
		goto L5
	} else {
		goto L46
	}
L46:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 176, 8)))
	v117 = v107
	goto L47
L47:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 192, 8)))
	if base.Ui64(v122) < base.Ui64(v111) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v131 = int32(1)
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))))
	if v132 == v131 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v107-int32(-64), v13)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L8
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
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 217, 1))))
	if v127 != int32(1) {
		v117 = v126
		goto L47
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L8
	} else {
		goto L61
	}
L55:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v135)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L8
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui64(v122) < base.Ui64(v111) {
		v221 = v131
		goto L1
	} else {
		goto L60
	}
L58:
	;
	if base.Ui64(v111) <= base.Ui64(v122) {
		goto L54
	} else {
		goto L59
	}
L59:
	;
	v221 = v131
	goto L1
L60:
	;
	goto L54
L61:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
	if v142 != 0 {
		goto L4
	} else {
		goto L62
	}
L62:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
	if v143 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 240, 4))) = l2
	v146 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 288, 1))) = uint8(v146)
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 280, 1))) = uint8(v148)
	if l3 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v153 = int32(5)
	goto L66
L65:
	;
	v153 = v146
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 232, 4))) = v153
	goto L67
L67:
	;
	v156 = l0 + int32(24)
	F__ZNSt3__25mutex4lockEv(m, v156)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v159 = int32(m.ExcTag)
	v160 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L8
	} else {
		goto L71
	}
L70:
	;
	goto L2
L71:
	;
	{
		m.ExcTag = uint32(v159)
		m.ExcVals[0] = uint64(v160)
		m.ExcPending = 1
	}
	goto L8
L72:
	;
	return int32(0)
L73:
	;
	{
		m.ExcTag = uint32(v176)
		m.ExcVals[0] = uint64(v177)
		m.ExcPending = 1
	}
	goto L72
L74:
	;
	goto L3
L75:
	;
	v221 = v131
	goto L1
L76:
	;
	F__ZNSt3__25mutex6unlockEv(m, v156)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 8))) = v206 + int64(1)
	F__ZNSt3__218condition_variable10notify_allEv(m, l0+int32(72))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L72
	} else {
		goto L78
	}
L78:
	;
	F__ZNSt3__25mutex6unlockEv(m, l0)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L72
	} else {
		goto L79
	}
L79:
	;
	v221 = v148
	goto L1
L80:
	;
	m.G0 = v13 + int32(16)
	return v221
L81:
	;
	v231 = base.AtomicRmwAdd32(m, v226, int32(4), int32(-1))
	if v231 != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	m.T0[v233].(func(*base.Module, int32))(m, v226)
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L72
	} else {
		goto L83
	}
L83:
	;
	F__ZNSt3__219__shared_weak_count14__release_weakEv(m, v226)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L72
	} else {
		goto L84
	}
L84:
	;
	goto L80
}
