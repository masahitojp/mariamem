package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_keys_compare_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 420, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v12*int32(68))), 32, 4)))
	v21 = F_ha_key_cmp(m, v16, l1, l2, int32(2416), int32(4), v7+int32(8))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(16)
		return v21
	}
}
func F_keys_free_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	v7 = m.G0
	v9 = v7 - int32(2560)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1120, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v17 = v13 + v14*int32(116)
	switch l1 {
	case 0:
		goto L4
	case 1:
		goto L3
	case 2:
		goto L2
	default:
		goto L1
	}
L1:
	;
	m.G0 = v9 + int32(2560)
	return int32(0)
L2:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1539, 1))))
	if v200 == int32(0) {
		goto L1
	} else {
		goto L62
	}
L3:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 42, 1))))
	if v99&int32(40) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1539, 1))))
	if v18 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v22 = v17 + int32(4)
	v25 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v25 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = v91 + int32(1)
	goto L1
L7:
	;
	goto L6
L8:
	;
	v30 = int32(-100)
	goto L9
L9:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v32 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v45 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v45 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v35 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v36 = base.AtomicFence(m)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v37 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v40 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v41 = base.AtomicFence(m)
	v43 = v30 + int32(2)
	if v43 != 0 {
		v30 = v43
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v51 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v85 = F___pthread_rwlock_trywrlock(m, v22)
	mBase = m.M
	if v85 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v61 = base.AtomicRmwCmpxchg32(m, v22, int32(4), v57, v57+int32(1))
	if v57 != v61 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v64 = v51 | int32(-2147483648)
	v66 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v51, v64)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v68 = F___timedwait(m, v22, v64)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v76 = base.AtomicRmwCmpxchg32(m, v22, int32(4), v72, v72-int32(1))
	if v72 != v76 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v68 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v68 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v17
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 1052, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v177
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1372, 4)))
	if v177 != v181 {
		goto L54
	} else {
		goto L55
	}
L32:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 50, 2))))
	v174 = v104
	goto L31
L33:
	;
	goto L34
L34:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 20, 1))))
	if v106 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 2))))
	v174 = v165 + (v162 - l0)
	goto L31
L36:
	;
	v161 = v105
	v162 = l0
	goto L35
L37:
	;
	goto L38
L38:
	;
	v111 = v105
	v112 = l0
	goto L39
L39:
	;
	v117 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(14))), 0, 2))))
	if v117&int32(16) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	v161 = v155
	v162 = v153
	goto L35
L41:
	;
	v155 = v111 + int32(24)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(44))), 0, 1))))
	if v158 != 0 {
		v111 = v155
		v112 = v153
		goto L39
	} else {
		goto L53
	}
L42:
	;
	if v117&int32(41) != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v127 = v112
	goto L42
L44:
	;
	goto L45
L45:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	v124 = v112 + int32(1)
	if v122 == int32(0) {
		v153 = v124
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v127 = v124
	goto L42
L47:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 1))))
	if v131 != int32(255) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(16))), 0, 2))))
	v153 = v127 + v147
	goto L41
L50:
	;
	v141 = v131
	v142 = int32(1)
	goto L52
L51:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 2, 1))))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 1, 1))))
	v141 = v135 | v136<<(uint(int32(8))%32)
	v142 = int32(3)
	goto L52
L52:
	;
	v153 = v127 + v142 + v141
	goto L41
L53:
	;
	goto L40
L54:
	;
	v183 = int32(524288)
	goto L56
L55:
	;
	v183 = int32(0)
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v183
	v185 = v174 - v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(32)
	v190 = v185 + v177
	if v190 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	base.MemoryCopy(m, v9+int32(32), l0, v190)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v196 = F__ma_ck_write_btree(m, v176, v9+int32(12))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return int32(0)
L61:
	;
	goto L1
L62:
	;
	v204 = v17 + int32(4)
	goto L64
L63:
	;
	goto L1
L64:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v216 = int32(1)
	v220 = v215 & int32(2147483647)
	if v220 != v216 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v227 != 0 {
		goto L73
	} else {
		goto L74
	}
L66:
	;
	v223 = v215 - v216
	goto L68
L67:
	;
	v223 = int32(0)
	goto L68
L68:
	;
	if v220 != int32(2147483647) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v227 = v223
	goto L71
L70:
	;
	v227 = int32(0)
	goto L71
L71:
	;
	v229 = base.AtomicRmwCmpxchg32(m, v204, int32(0), v215, v227)
	if v229 != v215 {
		goto L64
	} else {
		goto L72
	}
L72:
	;
	goto L65
L73:
	;
	goto L63
L74:
	;
	v231 = int32(0)
	if base.B2i32(v214 == v231)&base.B2i32(v231 <= v215) != 0 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	F___wasilibc_futex_wake_wasix(m, v204, v220)
	mBase = m.M
	goto L73
}
