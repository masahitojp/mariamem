package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5trx_t4freeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var __phi204 int32
	_ = __phi204
	var v205 int32
	_ = v205
	var __phi205 int32
	_ = __phi205
	var v206 int32
	_ = v206
	var __phi206 int32
	_ = __phi206
	var v207 int32
	_ = v207
	var __phi207 int32
	_ = __phi207
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v252 int32
	_ = v252
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 4))) = int32(0)
	v19 = base.AtomicRmwAdd32(m, int32(36), int32(18742016), v14)
	goto L3
L2:
	;
	goto L3
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 8))) = int64(0)
	v22 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1438, 1))) = uint8(v22)
	goto L4
L4:
	;
	v27 = int32(0)
	v31 = base.AtomicRmwCmpxchg32(m, int32(18639936), v27, v27, int32(2147483647))
	goto L8
L5:
	;
	if v31 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L5
L8:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(18639936))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v39 = int32(18639876)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639876, 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639872, 0, 4)))
	if base.Ui32(v40+int32(1)) < base.Ui32((v44-v46)>>(uint(int32(4))%32)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	v51 = int32(18639888)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639888, 0, 4)))
	v53 = int32(4)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52-v53)), 0, 4)))
	v58 = v46 + v40<<(uint(v53)%32)
	v61 = int32(0)
	v62 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v44-int32(16), int32(0), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v58, int32(0), 8))), uint64(v62))
	v65 = int32(8)
	v68 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v44-v65, int32(0), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v58, int32(8), 8))), uint64(v68))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639884, 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639888, 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78-v53)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v73<<(uint(int32(2))%32))), 0, 4))) = v81
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 68, 4))) = v83
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639876, 0, 4)))
	v89 = v86
	goto L18
L17:
	;
	v89 = v44
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639876, 0, 4))) = v89 - int32(16)
	v93 = int32(18639888)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639888, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639888, 0, 4))) = v95 - int32(4)
	goto L19
L19:
	;
	v99 = int32(18639936)
	goto L23
L20:
	;
	goto L35
L22:
	;
	goto L20
L23:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639936, 0, 4)))
	v111 = int32(1)
	v115 = v110 & int32(2147483647)
	if v115 != v111 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v122 != 0 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v118 = v110 - v111
	goto L27
L26:
	;
	v118 = int32(0)
	goto L27
L27:
	;
	if v115 != int32(2147483647) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v122 = v118
	goto L30
L29:
	;
	v122 = int32(0)
	goto L30
L30:
	;
	v124 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v110, v122)
	if v124 != v110 {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	goto L24
L32:
	;
	goto L22
L33:
	;
	v126 = int32(0)
	if base.B2i32(v109 == v126)&base.B2i32(v126 <= v110) != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v115)
	mBase = m.M
	goto L32
L35:
	;
	v135 = int32(18640064)
	v136 = F___pthread_mutex_lock(m, v135)
	mBase = m.M
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 4, 4))) = v137
	v142 = F___pthread_mutex_unlock(m, v135)
	mBase = m.M
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))))
	v145 = v143 | int32(24)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 1))) = uint8(v145)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4)))
	if v147 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	m.G0 = v12 + int32(16)
	return
L37:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L14
	} else {
		goto L59
	}
L38:
	;
	F_lf_pinbox_put_pins(m, v147)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4))) = int32(0)
	v155 = l0 + int32(1576)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1564, 4)))
	if v155 != v156 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1772, 4))) = int32(0)
	goto L40
L42:
	;
	goto L45
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 4))) = int32(0)
	v172 = l0 + int32(-64)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v176 = F___pthread_mutex_lock(m, v173+int32(32))
	mBase = m.M
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v172
	F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m, v177+int32(16), v12+int32(12))
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L37
	} else {
		goto L50
	}
L45:
	;
	F_my_free(m, v156)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1572, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1564, 4))) = v155
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L37
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
	v188 = int32(2)
	v189 = (v185 - v186) >> (uint(v188) % 32)
	if v189 < v188 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v242 = F___pthread_mutex_unlock(m, v239+int32(32))
	mBase = m.M
	goto L36
L52:
	;
	v192 = int32(2)
	v195 = int32(base.Ui32(v189-v192) >> (uint(int32(1)) % 32))
	v198 = v186 + v195<<(uint(v192)%32)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v201 = v185 - int32(4)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
	if base.Ui32(v199) <= base.Ui32(v202) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	__phi204 = v195
	__phi205 = v198
	__phi206 = v201
	__phi207 = v199
	v204 = __phi204
	v205 = __phi205
	v206 = __phi206
	v207 = __phi207
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v207
	if v204 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v202
	goto L51
L56:
	;
	goto L55
L57:
	;
	v216 = int32(1)
	v219 = int32(base.Ui32(v204-v216) >> (uint(v216) % 32))
	v222 = v186 + v219<<(uint(int32(2))%32)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if base.Ui32(v202) < base.Ui32(v223) {
		__phi204 = v219
		__phi205 = v222
		__phi206 = v205
		__phi207 = v223
		v204 = __phi204
		v205 = __phi205
		v206 = __phi206
		v207 = __phi207
		goto L54
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
