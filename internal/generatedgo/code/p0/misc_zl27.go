package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL27do_varstring1_no_truncationPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))) = uint8(v5)
	if v5 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v8 = int32(1)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		base.MemoryCopy(m, v7+v8, v10+v8, v5)
	} else {
	}
	return
}
func F__ZL27mmap_do_checkpoint_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v2 + int32(1)
	return
}
func F__ZL27trx_get_trx_by_xid_callbackPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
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
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	goto L1
L1:
	;
	v12 = l0 + int32(12)
	v13 = F___pthread_mutex_lock(m, v12)
	mBase = m.M
	goto L2
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v17 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L86
L5:
	;
	v246 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	goto L8
L8:
	;
	v21 = v17 + int32(88)
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v28&int32(15) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	if v169 != 0 {
		goto L58
	} else {
		goto L59
	}
L11:
	;
	goto L9
L12:
	;
	v34 = int32(10)
	v36 = base.AtomicRmwCmpxchg32(m, v21, int32(4), int32(0), v34)
	v169 = v36 & v34
	goto L11
L13:
	;
	goto L14
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v42 = v40 & int32(1073741823)
	v43 = m.G1
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	if v42 != v47 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v169 = v162
	goto L11
L16:
	;
	v162 = v156
	goto L15
L17:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v132
	v135 = v46 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v135
	v138 = v17 + int32(104)
	if v132 != v135 {
		goto L54
	} else {
		goto L55
	}
L18:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v119 == int32(0) {
		v129 = v116
		goto L17
	} else {
		goto L50
	}
L19:
	;
	v72 = int32(56)
	if v42 == int32(1073741822) {
		v156 = v72
		goto L16
	} else {
		goto L26
	}
L20:
	;
	if v39&int32(8) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v39&int32(3) != int32(1) {
		goto L19
	} else {
		goto L24
	}
L22:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	if int32(0) <= v53 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = int32(0)
	v116 = v40 & int32(1073741824)
	goto L18
L24:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v65) {
		v156 = int32(6)
		goto L16
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v65 + int32(1)
	v162 = int32(0)
	goto L15
L26:
	;
	if v42 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	if v39&int32(128) != 0 {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	if v40 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v162 = int32(10)
	goto L15
L31:
	;
	if v39&int32(4) != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 76, 4)))
	if v84 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v97 = v47
	goto L35
L35:
	;
	v102 = base.AtomicRmwCmpxchg32(m, v21, int32(4), v40, v97|v40&int32(1073741824))
	if v40 != v102 {
		goto L42
	} else {
		goto L43
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 76, 4))) = int32(-12)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = v17 + int32(104)
	if v89 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v95 = v47 | int32(-2147483648)
	goto L41
L40:
	;
	v95 = v47
	goto L41
L41:
	;
	v97 = v95
	goto L35
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = int32(0)
	v106 = int32(12)
	if v39&v106 == v106 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	if v39&int32(8) == int32(0) {
		v129 = v40
		goto L17
	} else {
		goto L49
	}
L45:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v110 != 0 {
		v156 = v72
		goto L16
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v162 = int32(10)
	goto L15
L48:
	;
	goto L47
L49:
	;
	v116 = v40
	goto L18
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = int32(0)
	if v39&int32(4) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v128 = int32(56)
	goto L53
L52:
	;
	v128 = int32(10)
	goto L53
L53:
	;
	v162 = v128
	goto L15
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(4))), 0, 4))) = v138
	goto L56
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 72, 4))) = v138
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 80, 4))) = v144
	if v129 == v144 {
		v156 = v144
		goto L16
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = int32(0)
	v156 = int32(62)
	goto L16
L58:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v21)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	v177 = int32(0)
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1424, 1))))
	if v178 != int32(1) {
		v238 = v177
		goto L63
	} else {
		goto L64
	}
L61:
	;
	return int32(0)
L62:
	;
	goto L60
L63:
	;
	goto L83
L64:
	;
	v182 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
	if v182 != int32(3) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v186 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
	if v186 != int32(4) {
		v238 = v177
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1612, 4)))
	if v189 == int32(-1) {
		v238 = v177
		goto L63
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	if v193 == int32(-1) {
		v238 = v177
		goto L63
	} else {
		goto L70
	}
L70:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1616, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	if v196 != v197 {
		v238 = v177
		goto L63
	} else {
		goto L71
	}
L71:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1620, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 4)))
	if v199 != v200 {
		v238 = v177
		goto L63
	} else {
		goto L72
	}
L72:
	;
	v206 = v196 + v199
	v207 = int32(0)
	if v206 == v207 {
		v231 = v207
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v231 != 0 {
		v238 = v177
		goto L63
	} else {
		goto L82
	}
L74:
	;
	goto L73
L75:
	;
	v212 = v17 + int32(1624)
	v213 = v192 + int32(12)
	v214 = v206
	goto L76
L76:
	;
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))))
	if v218 == v219 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v231 = v218 - v219
	goto L74
L78:
	;
	v221 = int32(1)
	v226 = v214 - v221
	if v226 != 0 {
		v212 = v212 + v221
		v213 = v213 + v221
		v214 = v226
		goto L76
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v231 = v207
	goto L74
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1612, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v17
	v238 = int32(1)
	goto L63
L83:
	;
	v242 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	goto L84
L84:
	;
	v246 = v238
	goto L4
L86:
	;
	v251 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	goto L87
L87:
	;
	return v246
}
