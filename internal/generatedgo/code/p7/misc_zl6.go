package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	v14 = l0
	goto L1
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v14
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v28
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(4), 4))), uint32(v28))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v34 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v32, int32(0), 4)))))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v34 != v35 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v47 = int32(200)
	goto L6
L4:
	;
	v72 = v35
	goto L5
L5:
	;
	if v72 != 0 {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v52 = v47 - int32(1)
	if v52 != 0 {
		v47 = v52
		goto L6
	} else {
		goto L8
	}
L7:
	;
	v72 = v62
	goto L5
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v54
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(4), 4))), uint32(v54))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v61 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v59, int32(0), 4)))))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v61 != v62 {
		v47 = int32(200)
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v193
	v14 = v77
	goto L1
L11:
	;
	v77 = v14
	v85 = v72
	goto L14
L12:
	;
	goto L13
L13:
	;
	return int32(0)
L14:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	v93 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(4), 4)))))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v95 = int32(0)
	v96 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v94, int32(0), 4)))))
	v98 = v96 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v98
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(0), 4))), uint32(v98))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v104 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v102, int32(0), 4)))))
	if v104 != v96 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	v115 = int32(200)
	goto L19
L17:
	;
	v144 = v96
	goto L18
L18:
	;
	if v144&int32(1) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v121 = v115 - int32(1)
	if v121 != 0 {
		v115 = v121
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v144 = v124
	goto L18
L21:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v123 = int32(0)
	v124 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v122, int32(0), 4)))))
	v126 = v124 & int32(-2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v126
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(0), 4))), uint32(v126))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v133 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v131, int32(0), 4)))))
	if v124 != v133 {
		v115 = int32(200)
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v227
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(4), 4))), uint32(v227))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	if v231 != 0 {
		v77 = v214
		v85 = v231
		goto L14
	} else {
		goto L49
	}
L24:
	;
	if l7 != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	goto L26
L26:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v193 = base.AtomicRmwCmpxchg32(m, v190, int32(0), v189, v191)
	if v189 != v193 {
		goto L10
	} else {
		goto L44
	}
L27:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v182
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l6, int32(8), 4))), uint32(v182))
	if v91&int32(1) != 0 {
		goto L41
	} else {
		goto L42
	}
L28:
	;
	if v91&int32(1) == int32(0) {
		goto L27
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if base.Ui32(v91) < base.Ui32(l2) {
		goto L27
	} else {
		goto L35
	}
L31:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v159 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, v156+int32(16), l3)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(0)
L33:
	;
	if v159 == int32(0) {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	return int32(1)
L35:
	;
	if base.Ui32(l2) < base.Ui32(v91) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	goto L38
L38:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4)))
	v174 = m.T0[v173].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, v93, v90, l3, l4, int32(0))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	if v174 < int32(0) {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	return base.B2i32(v174 == int32(0))
L41:
	;
	v188 = v77
	goto L43
L42:
	;
	v188 = v182
	goto L43
L43:
	;
	v214 = v188
	goto L23
L44:
	;
	v204 = int32(-200)
	goto L45
L45:
	;
	v210 = v204 + int32(10)
	if v210 != 0 {
		v204 = v210
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	F_lf_pinbox_free(m, l6, v211)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L32
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	v214 = v77
	goto L23
L49:
	;
	goto L15
}
