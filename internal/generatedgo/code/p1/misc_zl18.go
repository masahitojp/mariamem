package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18buf_dump_load_funcPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617389, 0, 1))))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617389, 0, 1))) = uint8(v26)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v29 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18740941, 0, 1))))
	if v5 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	m.T0[v12].(func(*base.Module, int32, int32))(m, v9, int32(0))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	F__ZL8buf_loadv(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	m.T0[v21].(func(*base.Module, int32, int32))(m, v18, int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L1
L8:
	;
	return
L9:
	;
	goto L12
L10:
	;
	goto L11
L11:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18740940, 0, 1))))
	if v83 == int32(0) {
		goto L8
	} else {
		goto L36
	}
L12:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617156, 0, 1))))
	if v34 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v38 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617156, 0, 1))) = uint8(v38)
	F__ZL8buf_dumpm(m, int32(1))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617157, 0, 1))))
	if v44 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617157, 0, 1))) = uint8(v48)
	F__ZL8buf_loadv(m)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617156, 0, 1))))
	if v70 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L21:
	;
	v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v55 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	goto L20
L23:
	;
	v57 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v59 = int32(0)
	v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v60 == v59 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	v68 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	goto L25
L27:
	;
	goto L29
L29:
	;
	goto L30
L30:
	;
	v66 = F_pthread_cond_signal(m, int32(27586900))
	mBase = m.M
	goto L26
L31:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27617157, 0, 1))))
	if v74 != int32(1) {
		goto L8
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v78 == int32(0) {
		goto L12
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	goto L13
L36:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742736, 0, 4)))
	if v87 == int32(2) {
		goto L8
	} else {
		goto L37
	}
L37:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742425, 0, 1))))
	if v91 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v92 = int32(0)
	F__ZL15buf_dump_status15status_severityPKcz(m, v92, int32(8619786), v92)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L4
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	F__ZL8buf_dumpm(m, int32(0))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L4
	} else {
		goto L42
	}
L41:
	;
	return
L42:
	;
	goto L8
}
func F__ZL18check_row_equalityP3THDPK14Arg_comparatorP4ItemP8Item_rowP10COND_EQUALP4ListIS4_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int64
	_ = v116
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int64
	_ = v139
	var v155 int32
	_ = v155
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v188, v188__h uint64
	_, _ = v188, v188__h
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v284 int32
	_ = v284
	v21, v21__h = 0x0, 0x0
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 684, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(32)
	return v284
L2:
	;
	return int32(0)
L3:
	;
	if v28 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v284 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v49 = l1 + int32(32)
	v50 = int32(0)
	goto L7
L7:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 688, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32, int32) int32)(m, l2, v50)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	v284 = v269
	goto L1
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
	v67 = m.T0[v66].(func(*base.Module, int32, int32) int32)(m, l3, v50)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 112, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v63)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L2
	} else {
		goto L14
	}
L11:
	;
	v269 = int32(1)
	v271 = v50 + v269
	if v28 != v271 {
		v49 = v49 + int32(304)
		v50 = v271
		goto L7
	} else {
		goto L46
	}
L12:
	;
	goto L22
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = int32(0)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49-int32(24))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 8))) = v90
	v94 = F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m, l0, v24+int32(8), v63, v67, l4)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L2
	} else {
		goto L20
	}
L14:
	;
	if v71 != int32(17) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 4)))
	v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v67)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	if v77 != int32(17) {
		goto L13
	} else {
		goto L17
	}
L17:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v82 = F__ZL18check_row_equalityP3THDPK14Arg_comparatorP4ItemP8Item_rowP10COND_EQUALP4ListIS4_E(m, l0, v81, v63, v67, l4, l5)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	if v82 == int32(0) {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	goto L11
L20:
	;
	if v94 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	goto L12
L22:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v98 = F_alloc_root(m, v96, int32(448))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v106 = int32(0)
	if v98 == v106 {
		v284 = v106
		goto L1
	} else {
		goto L27
	}
L24:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L2
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	v109 = F__ZN4ItemC2EP3THD(m, v98, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 96, 4))) = int32(2)
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 4))) = v112
	v114 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 112, 1))) = uint8(v114)
	v116 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 104, 8))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 92, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 88, 4))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 120, 8))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(16360184)
	v124 = v109 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 84, 4))) = v124
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 68, 2))))
	v128 = v126 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 68, 2))) = uint16(v128)
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
	v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(16361128)
	v137 = v130 | v131
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 70, 2))) = uint16(v137)
	v139 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 200, 8))) = v139
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 192, 4))) = v109 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 184, 8))) = v116
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 168, 4))) = v112
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 164, 1))) = uint8(v114)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 144, 4))) = int32(18767492)
	v155 = v109 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 140, 4))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 136, 4))) = v124
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 208, 2))) = uint16(v112)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 300, 8))) = v139
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 309, 1))) = uint8(v112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 292, 4))) = v109 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 196, 4))) = v112
	v171 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v173 = v171 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v173)>>(uint(int64(32))%64))) != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v178 = int32(-1)
	goto L30
L29:
	;
	v178 = base.I32_wrap_i64(v173)
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v178
	v180 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 308, 1))) = uint8(v180)
	v182 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 392, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 296, 4))) = v180
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 412, 2))) = uint16(v180)
	v188, v188__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v109, int32(396), v188, v188__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 416, 4))) = v182
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 436, 2))) = uint16(v180)
	base.Simd_p_v128_store(m, v109, int32(420), v21, v21__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 4))) = int32(16228340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = int32(16227428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v67
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v63
	v205 = v24 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = int32(18767672)
	goto L31
L31:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 860, 4)))
	m.T0[v211].(func(*base.Module, int32, int32))(m, v24+int32(20), v109)
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L2
	} else {
		goto L32
	}
L32:
	;
	v220 = F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m, v205, v24+int32(20), v24+int32(8), int32(2), int32(0))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	if v220 != 0 {
		v284 = v106
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v222 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 164, 1))) = uint8(v222)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v227 = F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m, v109+int32(136), l0, v109, v226, v124, v155)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L2
	} else {
		goto L35
	}
L35:
	;
	if v227 != 0 {
		v284 = v106
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 60, 4)))
	m.T0[v230].(func(*base.Module, int32))(m, v109)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L2
	} else {
		goto L37
	}
L37:
	;
	goto L38
L38:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v235 = F_alloc_root(m, v233, int32(8))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v235 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L2
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(0)
	goto L11
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4))) = int32(18584248)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v235
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v256 + int32(1)
	goto L11
L46:
	;
	goto L8
}
func F__ZL18check_tx_read_onlyP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v9 != 0 {
		v29 = v4
		m.G0 = v7 + int32(16)
		return v29
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v10&int32(1) == int32(0) {
			v29 = v4
			m.G0 = v7 + int32(16)
			return v29
		} else {
			v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
			if v17 == int64(0) {
				v20 = int32(8773154)
			} else {
				v20 = int32(8718601)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v20
			F_my_error(m, int32(1568), int32(0), v7)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v29 = int32(1)
				m.G0 = v7 + int32(16)
				return v29
			}
		}
	}
}
func F__ZL18discover_existenceP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 284, 4)))
	if v7 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 1))))
	return base.I32_extend8_s(v10)
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v6
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 284, 4)))
	if v14 == int32(3289) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v19 = v17 + v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v23 = int32(512) - v18
	if v23 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	goto L6
L6:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v60 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, v6, v58, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L16
	} else {
		goto L18
	}
L7:
	;
	v50 = F_access(m, v17, int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v25 = v19
	v26 = v21
	v27 = v23
	goto L12
L10:
	;
	v39 = v19
	goto L11
L11:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v43)
	goto L8
L12:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))) = uint8(v29)
	if v29 == int32(0) {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	v39 = v34
	goto L11
L14:
	;
	v33 = int32(1)
	v34 = v25 + v33
	v38 = v27 - v33
	if v38 != 0 {
		v25 = v34
		v26 = v26 + v33
		v27 = v38
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	return base.I32_extend8_s(base.B2i32(v50 == int32(0)))
L18:
	;
	return base.I32_extend8_s(v60)
}
func F__ZL18find_pos_in_binlogymPhPjS0_P18binlog_header_data(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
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
	var v105 int64
	_ = v105
	var v113 int64
	_ = v113
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int64
	_ = v250
	var v257 int32
	_ = v257
	var v274 int32
	_ = v274
	v7 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(4096)
	m.G0 = v19
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v7
	v29 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 61, 1))) = uint8(v29)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 8))) = int64(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = v34
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 8))) = l0
	v43 = F_snprintf(m, v19+int32(96), int32(4000), int32(8708570), v19-int32(-64))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	v57 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v19+int32(96), int32(1), int32(100), base.B2i32(v52 != int32(0)), v19+int32(95))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 95, 1))))
	if v59 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v19 + int32(4096)
	return v274
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v19 + int32(96)
	F__Z17sql_print_warningPKcz(m, int32(8906722), v19+int32(48))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v72 = F__Z16crc32_pread_page13pfs_os_file_tPhjm(m, v57, l2, int32(0))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v274 = int32(-1)
	goto L4
L9:
	;
	if v72 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v76 = F__Z18os_file_close_funci(m, v57)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m, l2, l5)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L1
	} else {
		goto L14
	}
L13:
	;
	v274 = int32(-1)
	goto L4
L14:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 61, 1))))
	if v81 == int32(1) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v19 + int32(96)
	F__Z15sql_print_errorPKcz(m, int32(8906670), v19)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v93 = base.I32_wrap_i64(l0) & int32(3)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 60, 1))))
	if v94 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v274 = int32(-1)
	goto L4
L19:
	;
	v101 = F__Z15fsp_binlog_openPKc13pfs_os_file_tymjPh(m, v19+int32(96), v57, l0, l1, int32(-1), int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 8)))
	if l0 != v113 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v104 = v93 << (uint(int32(3)) % 32)
	v105 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v104, int32(27587360), 8))), uint64(v105))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v104, int32(27587392), 8))), uint64(v105))
	v274 = int32(0) - v101
	goto L4
L23:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v19 + int32(96)
	F__Z15sql_print_errorPKcz(m, int32(8426175), v19+int32(32))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L1
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v125 = int32(1)
	v126 = base.I32_div_u_s(l1, v24)
	if v126 != v125 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v274 = int32(-1)
	goto L4
L27:
	;
	v139 = v126
	v140 = v7
	v141 = int32(1)
	goto L30
L28:
	;
	v172 = v125
	v173 = v7
	goto L29
L29:
	;
	v179 = F__Z16crc32_pread_page13pfs_os_file_tPhjm(m, v57, l2, v173)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L47
	}
L30:
	;
	v148 = int32(base.Ui32(v139+v141) >> (uint(int32(1)) % 32))
	v149 = F__Z16crc32_pread_page13pfs_os_file_tPhjm(m, v57, l2, v148)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L1
	} else {
		goto L32
	}
L31:
	;
	v172 = v161
	v173 = v157
	goto L29
L32:
	;
	if v149 <= int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v153 = F__Z18os_file_close_funci(m, v57)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v156 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v274 = int32(-1)
	goto L4
L37:
	;
	v157 = v148
	goto L39
L38:
	;
	v157 = v140
	goto L39
L39:
	;
	if v156 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v160 = v148 + int32(1)
	goto L42
L41:
	;
	v160 = v141
	goto L42
L42:
	;
	if v156 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v161 = v139
	goto L45
L44:
	;
	v161 = v148
	goto L45
L45:
	;
	if v160 != v161 {
		v139 = v161
		v140 = v157
		v141 = v160
		goto L30
	} else {
		goto L46
	}
L46:
	;
	goto L31
L47:
	;
	if v179 <= int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v183 = F__Z18os_file_close_funci(m, v57)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L1
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v188 = l2 + v24 - int32(4)
	v194 = l2
	goto L56
L51:
	;
	v274 = int32(-1)
	goto L4
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v237
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v242 = F__Z15fsp_binlog_openPKc13pfs_os_file_tymjPh(m, v19+int32(96), v57, l0, l1, v241, v236)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L1
	} else {
		goto L64
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v172 - int32(1)
	v236 = l2
	v237 = v194 - l2
	goto L52
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v172
	v230 = int32(0)
	v236 = v230
	v237 = v230
	goto L52
L55:
	;
	if v194 != v188 {
		goto L53
	} else {
		goto L63
	}
L56:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	if v205 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = v173
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8))) = l0
	F__Z15sql_print_errorPKcz(m, int32(8875975), v19+int32(16))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L1
	} else {
		goto L62
	}
L58:
	;
	if base.Ui32(v188) <= base.Ui32(v194) {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	if v205 == int32(255) {
		goto L54
	} else {
		goto L60
	}
L60:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 1, 1))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 2, 1))))
	v218 = v211 + (v194 + v212<<(uint(int32(8))%32)) + int32(3)
	if base.Ui32(v218) <= base.Ui32(v188) {
		v194 = v218
		goto L56
	} else {
		goto L61
	}
L61:
	;
	goto L57
L62:
	;
	v274 = int32(-1)
	goto L4
L63:
	;
	goto L54
L64:
	;
	v245 = v93 << (uint(int32(3)) % 32)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v250 = base.I64_extend_i32_u(v246 | v247<<(uint(v22)%32))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v245, int32(27587360), 8))), uint64(v250))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v245, int32(27587392), 8))), uint64(v250))
	if v242 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v257 = int32(-1)
	goto L67
L66:
	;
	v257 = int32(1)
	goto L67
L67:
	;
	v274 = v257
	goto L4
}
func F__ZL18opt_find_copy_colsP10sel_node_tmP11func_node_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v8 = l2
	goto L3
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v9 == int32(263) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v20 = F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m, v8, l0, l1+int32(1))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L8
	} else {
		goto L11
	}
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
	F__ZL18opt_find_copy_colsP10sel_node_tmP11func_node_t(m, l0, l1, v12)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	return
L9:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 4)))
	if v17 != 0 {
		v8 = v17
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L1
L11:
	;
	if v20 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v26 = v23 + l1*int32(336)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m, int32(1), v27, v26+int32(164), v26, v8)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L1
}
func F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v48 int32
	_ = v48
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v63 int64
	_ = v63
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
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
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	v9 = m.G0
	v11 = v9 - int32(144)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v17 = int32(base.Ui32(v13)>>(uint(int32(14))%32)) & int32(4095)
	if v17 != 0 {
		v32 = v17
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		v22 = int32(base.Ui32(v18)>>(uint(int32(10))%32)) & int32(1023)
		if v22 == int32(0) {
			v32 = int32(0)
		} else {
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v22<<(uint(int32(1))%32))), 4, 2))))
			v32 = v29 & int32(16383)
		}
	}
	v33 = int32(0)
	v34 = l0 + v32
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 2))))
	v36 = int32(8)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(2))), 0, 4)))
	v60 = base.I64_extend_i32_u(v35<<(uint(v36)%32)|int32(base.Ui32(v35)>>(uint(v36)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v48^base.I32_rotr(v48, int32(16)))&int32(-16711936))>>(uint(v36)%32))^base.I32_rotr(v48, v36))
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 72, 8)))
	if v60 == v61 {
		v143 = v33
		m.G0 = v11 + int32(144)
		return v143
	} else {
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		if base.Ui64(v60) < base.Ui64(v63) {
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
			if base.Ui64(v60) < base.Ui64(v65) {
				v143 = v33
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
				if v67 == v68 {
					v143 = v33
				} else {
					v76 = (v68 - v67) >> (uint(int32(3)) % 32)
					v77 = v67
					for {
						v82 = int32(base.Ui32(v76) >> (uint(int32(1)) % 32))
						v85 = v77 + v82<<(uint(int32(3))%32)
						v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
						v89 = base.B2i32(base.Ui64(v88) < base.Ui64(v60))
						if base.Ui64(v88) < base.Ui64(v60) {
							v90 = v85 + int32(8)
						} else {
							v90 = v77
						}
						if base.Ui64(v88) < base.Ui64(v60) {
							v94 = v76 + (v82 ^ int32(-1))
						} else {
							v94 = v82
						}
						if v94 != 0 {
							v76 = v94
							v77 = v90
							continue
						} else {
							break
						}
						break
					}
					if v90 == v68 {
						v143 = v33
					} else {
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 8)))
						if base.Ui64(v98) <= base.Ui64(v60) {
							v100 = int32(9)
						} else {
							v100 = int32(0)
						}
						v143 = v100
					}
				}
			}
			m.G0 = v11 + int32(144)
			return v143
		} else {
			v104 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637568), int32(0), 8)))))
			if base.Ui64(v60) < base.Ui64(v104) {
				v143 = int32(9)
				m.G0 = v11 + int32(144)
				return v143
			} else {
				base.MemoryFill(m, v11, int32(0), int32(140))
				v109 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11)
				mBase = m.M
				v112 = m.ExcPending
				if v112 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 4))) = int32(8923138)
					v117 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v11+int32(140))
					mBase = m.M
					v118 = m.ExcPending
					if v118 != 0 {
						v131 = int32(m.ExcTag)
						v132 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v135 = F__ZN2ib4warnD2Ev(m, v109)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
						} else {
							{
								m.ExcTag = uint32(v131)
								m.ExcVals[0] = uint64(v132)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v122 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v117, v119+int32(12))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							v131 = int32(m.ExcTag)
							v132 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v135 = F__ZN2ib4warnD2Ev(m, v109)
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
							} else {
								{
									m.ExcTag = uint32(v131)
									m.ExcVals[0] = uint64(v132)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 140, 4))) = int32(8841216)
							v128 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v122, v11+int32(140))
							mBase = m.M
							v129 = m.ExcPending
							if v129 != 0 {
								v131 = int32(m.ExcTag)
								v132 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v135 = F__ZN2ib4warnD2Ev(m, v109)
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
								} else {
									{
										m.ExcTag = uint32(v131)
										m.ExcVals[0] = uint64(v132)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v138 = F__ZN2ib4warnD2Ev(m, v109)
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return int32(0)
								} else {
									v143 = int32(37)
									m.G0 = v11 + int32(144)
									return v143
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m, v7, l0, base.B2i32(l1 != v9))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v16 = F___pthread_mutex_lock(m, int32(27498744))
		mBase = m.M
		v17 = F__Z18ddl_log_delete_frmP16st_ddl_log_statePKc(m, l1, v7)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				if v51 != 0 {
					v52 = v51
					for {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
						v60 = int32(27498776)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v61
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v52
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
						if v65 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v59
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v59
						}
						if v59 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v65
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(1)
						if v56 != 0 {
							v52 = v56
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v77 = F___pthread_mutex_unlock(m, int32(27498744))
				mBase = m.M
				v78 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
				F_my_error(m, int32(1565), v78, v78)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
					return int32(0)
				} else {
					v90 = int32(1)
					m.G0 = v7 + int32(528)
					return v90
				}
			} else {
				if l1 == v9 {
					v40 = int32(0)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
					v45 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v42, v40, l1+int32(4))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							if v51 != 0 {
								v52 = v51
								for {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
									v60 = int32(27498776)
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v61
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v52
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
									if v65 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v59
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v59
									}
									if v59 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v65
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(1)
									if v56 != 0 {
										v52 = v56
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v77 = F___pthread_mutex_unlock(m, int32(27498744))
							mBase = m.M
							v78 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
							F_my_error(m, int32(1565), v78, v78)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								v90 = int32(1)
								m.G0 = v7 + int32(528)
								return v90
							}
						} else {
							v48 = F___pthread_mutex_unlock(m, int32(27498744))
							mBase = m.M
							v90 = int32(0)
							m.G0 = v7 + int32(528)
							return v90
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 113, 1))))
					if v22&int32(32) != 0 {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4)))
						v32 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, v7, int32(512), v28, v29, int32(8951523), int32(0))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return int32(0)
						} else {
							v34 = F__Z18ddl_log_delete_frmP16st_ddl_log_statePKc(m, l1, v7)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								if v34 != 0 {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									if v51 != 0 {
										v52 = v51
										for {
											v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
											v60 = int32(27498776)
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v61
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v52
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
											if v65 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v59
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v59
											}
											if v59 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v65
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(1)
											if v56 != 0 {
												v52 = v56
												continue
											} else {
												break
											}
											break
										}
									} else {
									}
									v77 = F___pthread_mutex_unlock(m, int32(27498744))
									mBase = m.M
									v78 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
									F_my_error(m, int32(1565), v78, v78)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										v90 = int32(1)
										m.G0 = v7 + int32(528)
										return v90
									}
								} else {
									v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
									v40 = v38
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
									v45 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v42, v40, l1+int32(4))
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return int32(0)
									} else {
										if v45 != 0 {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											if v51 != 0 {
												v52 = v51
												for {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
													v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
													v60 = int32(27498776)
													v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v61
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v52
													v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
													if v65 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v59
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v59
													}
													if v59 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v65
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(1)
													if v56 != 0 {
														v52 = v56
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											v77 = F___pthread_mutex_unlock(m, int32(27498744))
											mBase = m.M
											v78 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
											F_my_error(m, int32(1565), v78, v78)
											mBase = m.M
											v84 = m.ExcPending
											if v84 != 0 {
												return int32(0)
											} else {
												v90 = int32(1)
												m.G0 = v7 + int32(528)
												return v90
											}
										} else {
											v48 = F___pthread_mutex_unlock(m, int32(27498744))
											mBase = m.M
											v90 = int32(0)
											m.G0 = v7 + int32(528)
											return v90
										}
									}
								}
							}
						}
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
						v40 = v38
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						v45 = F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m, v42, v40, l1+int32(4))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							if v45 != 0 {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								if v51 != 0 {
									v52 = v51
									for {
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
										v60 = int32(27498776)
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v61
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v52
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
										if v65 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4))) = v59
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v59
										}
										if v59 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4))) = v65
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(1)
										if v56 != 0 {
											v52 = v56
											continue
										} else {
											break
										}
										break
									}
								} else {
								}
								v77 = F___pthread_mutex_unlock(m, int32(27498744))
								mBase = m.M
								v78 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v78
								F_my_error(m, int32(1565), v78, v78)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									v90 = int32(1)
									m.G0 = v7 + int32(528)
									return v90
								}
							} else {
								v48 = F___pthread_mutex_unlock(m, int32(27498744))
								mBase = m.M
								v90 = int32(0)
								m.G0 = v7 + int32(528)
								return v90
							}
						}
					}
				}
			}
		}
	}
}
