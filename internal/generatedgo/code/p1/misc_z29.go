package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	if l1 != 0 {
		v5 = int32(496)
	} else {
		v5 = int32(232)
	}
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v5)), 0, 4)))
	return v7
}
func F__Z29get_or_create_optimizer_costsPKcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(18586320)
L2:
	;
	goto L3
L3:
	;
	v14 = int32(27475232)
	goto L6
L4:
	;
	return v127
L5:
	;
	v38 = m.G0
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895548, 0, 4)))
	v43 = F_my_malloc(m, int32(104), int32(48))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L16
	}
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v16 == int32(27475236) {
		goto L5
	} else {
		goto L8
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v34 != 0 {
		v127 = v34
		goto L4
	} else {
		goto L13
	}
L8:
	;
	if v16 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v24, v25, v26, l0, l1, int32(0))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v30 != 0 {
		v14 = v16 + int32(8)
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	goto L5
L14:
	;
	v127 = v125
	goto L4
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v64
	v91 = int32(27475240)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = int32(27475236)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475240, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v97
	v99, v99__h = 0xbff0000000000000, 0xbff0000000000000
	base.Simd_p_v128_store(m, v43, int32(80), v99, v99__h)
	base.Simd_p_v128_store(m, v43, int32(64), v99, v99__h)
	base.Simd_p_v128_store(m, v43, int32(48), v99, v99__h)
	base.Simd_p_v128_store(m, v43, int32(32), v99, v99__h)
	base.Simd_p_v128_store(m, v43, int32(16), v99, v99__h)
	base.Simd_p_v128_store(m, v43, int32(0), v99, v99__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 8))) = int64(-4616189618054758400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27475240, 0, 4))) = v47 + int32(8)
	v125 = v43
	goto L14
L16:
	;
	if v43 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L20
L18:
	;
	v89 = int32(0)
	goto L19
L19:
	;
	v125 = v89
	goto L14
L20:
	;
	v47 = F_my_malloc(m, int32(24), int32(4120))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v47 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L10
	} else {
		goto L24
	}
L23:
	;
	goto L21
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(16824012)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = l1
	goto L28
L26:
	;
	goto L27
L27:
	;
	F_my_free(m, v43)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L10
	} else {
		goto L43
	}
L28:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414716, 0, 4)))
	v64 = F_my_strndup(m, l0, l1, int32(16))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v66 = int32(m.ExcTag)
	v67 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v71 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L15
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v70
	goto L34
L33:
	;
	goto L34
L34:
	;
	if v70 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v73
	goto L37
L36:
	;
	goto L37
L37:
	;
	goto L38
L38:
	;
	F_my_free(m, v47)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	{
		m.ExcTag = uint32(v66)
		m.ExcVals[0] = uint64(v67)
		m.ExcPending = 1
	}
	goto L10
L40:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L10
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
	v89 = int32(0)
	goto L19
}
