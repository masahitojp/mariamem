package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int64
	_ = v90
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v195 int64
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	v8 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 1))))
	if v17&int32(2) == v8 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v265
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v264
	m.G0 = v15 + int32(16)
	return
L2:
	;
	v256 = base.AtomicRmwSub32(m, l1, int32(92), int32(1))
	v264 = v249
	v265 = v250
	goto L1
L3:
	;
	v51 = base.I32_wrap_i64(int64(base.Ui64(l3) >> (uint(base.I64_extend_i32_u(v47)) % 64)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 32, 4)))
	if v52 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v22 = int32(27619200)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619200, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619200, 0, 4))) = v24 + l4
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v47 = v28
	v48 = v29
	goto L3
L5:
	;
	goto L6
L6:
	;
	v30 = int32(27709376)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27709376, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27709376, 0, 4))) = v32 + l4
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v38 != int32(3) {
		v47 = v36
		v48 = v37
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v43 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v43) {
		v249 = int32(40)
		v250 = v8
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v47 = v36
	v48 = v37
	goto L3
L9:
	;
	v204 = int32(37)
	v205 = int32(0)
	if v201 == int32(3) {
		v249 = v204
		v250 = v205
		goto L2
	} else {
		goto L51
	}
L10:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	if base.Ui32(v105) <= base.Ui32(v99) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v95 = l3
	v99 = v51
	v100 = v48
	goto L10
L12:
	;
	goto L13
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if base.Ui32(v51) < base.Ui32(v55) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v90 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4))))
	v95 = base.I64_extend_i32_u(v83) << (uint(v90) % 64)
	v99 = v83
	v100 = v84
	goto L10
L15:
	;
	v83 = v51
	v84 = v48
	goto L14
L16:
	;
	goto L17
L17:
	;
	v64 = v51
	v66 = v55
	v67 = v48
	goto L18
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 32, 4)))
	if v69 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v83 = v73
	v84 = v69
	goto L14
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v195 = l3
	v201 = v72
	v202 = v67
	goto L9
L21:
	;
	goto L22
L22:
	;
	v73 = v64 - v66
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4)))
	if base.Ui32(v74) <= base.Ui32(v73) {
		v64 = v73
		v66 = v74
		v67 = v69
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v195 = v95
	v201 = v104
	v202 = v100
	goto L9
L25:
	;
	goto L26
L26:
	;
	if v104 == int32(48) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	if v121 != 0 {
		v249 = v121
		v250 = v100
		goto L2
	} else {
		goto L50
	}
L28:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v129 == int32(-2) {
		v249 = v128
		v250 = v100
		goto L2
	} else {
		goto L35
	}
L29:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))))
	v113 = v111 & int32(249)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 1))) = uint8(v113)
	v128 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v104
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = l6
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v119
	v121 = F__Z6os_aioRK9IORequestPvym(m, v15, l5, v95, l4)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v123&int32(17) != int32(16) {
		goto L27
	} else {
		goto L34
	}
L34:
	;
	v128 = v121
	goto L28
L35:
	;
	v132 = int32(1)
	v135 = base.AtomicLoad32_8u(m, int32(18739442), int32(0))
	if v135 != v132 {
		v249 = v128
		v250 = v100
		goto L2
	} else {
		goto L36
	}
L36:
	;
	v140 = v132
	goto L37
L37:
	;
	v153 = base.AtomicRmwCmpxchg32(m, l1, int32(92), v140, v140|int32(268435456))
	v154 = base.B2i32(v153 == v140)
	if v154 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v154 == int32(0) {
		v249 = v128
		v250 = v100
		goto L2
	} else {
		goto L43
	}
L39:
	;
	if v153&int32(1342177280) == int32(0) {
		v140 = v153
		goto L37
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	goto L41
L43:
	;
	goto L44
L44:
	;
	v165 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 1))))
	if v166 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 1))) = uint8(v169)
	v171 = int32(18739452)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739452, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739452, 0, 4))) = v173 + v169
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739444, 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v179
	goto L49
L48:
	;
	goto L49
L49:
	;
	v187 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v249 = v128
	v250 = v100
	goto L2
L50:
	;
	v264 = int32(0)
	v265 = v100
	goto L1
L51:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4)))
	v209 = m.G0
	v211 = v209 - int32(32)
	m.G0 = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(16))), 0, 4))) = v208
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 8))) = v195
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 4, 4))) = l4
	v223 = int32(base.Ui32(v201&int32(2)) >> (uint(int32(1)) % 32))
	if v223 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v224 = int32(8695054)
	goto L54
L53:
	;
	v224 = int32(8619558)
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4))) = v224
	goto L55
L55:
	;
	F__Z15sql_print_errorPKcz(m, int32(8515337), v211)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v223 != 0 {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v211
	F__ZSt9terminatev(m)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L32
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	v240 = F__ZNK11fil_space_t13set_corruptedEv(m, l1)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L32
	} else {
		goto L65
	}
L61:
	;
	m.G0 = v211 + int32(32)
	goto L60
L62:
	;
	goto L63
L63:
	;
	F_abort(m)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L32
	} else {
		goto L64
	}
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	v249 = v204
	v250 = v205
	goto L2
}
