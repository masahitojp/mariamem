package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16489192)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v9 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return l0
L4:
	;
	v15 = v9<<(uint(int32(2))%32) - int32(4)
	v16 = v9
	goto L7
L5:
	;
	goto L6
L6:
	;
	v45 = F__ZNSt3__26localeD1Ev(m, l0+int32(28))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L13
	} else {
		goto L16
	}
L7:
	;
	goto L9
L8:
	;
	goto L6
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v15)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v15)), 0, 4)))
	m.T0[v24].(func(*base.Module, int32, int32, int32))(m, int32(0), l0, v21)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v38 = v16 - int32(1)
	if v38 != 0 {
		v15 = v15 - int32(4)
		v16 = v38
		goto L7
	} else {
		goto L15
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L15:
	;
	goto L8
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v47 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v60 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	F_dlfree(m, v47)
	mBase = m.M
	goto L17
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v51 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v55 = F_malloc_usable_size(m, v47)
	mBase = m.M
	v58 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v55))
	goto L18
L21:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v73 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	F_dlfree(m, v60)
	mBase = m.M
	goto L21
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v64 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v68 = F_malloc_usable_size(m, v60)
	mBase = m.M
	v71 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v68))
	goto L22
L25:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v86 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	F_dlfree(m, v73)
	mBase = m.M
	goto L25
L27:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v77 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v81 = F_malloc_usable_size(m, v73)
	mBase = m.M
	v84 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v81))
	goto L26
L29:
	;
	goto L3
L30:
	;
	F_dlfree(m, v86)
	mBase = m.M
	goto L29
L31:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v90 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v94 = F_malloc_usable_size(m, v86)
	mBase = m.M
	v97 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v94))
	goto L30
}
