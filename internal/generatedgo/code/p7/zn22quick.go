package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN22QUICK_ROR_UNION_SELECTD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16757624)
	goto L1
L1:
	;
	F_delete_queue(m, l0-int32(-64))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if l0 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v12 != int32(18586424) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v16 = v12
	goto L8
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = l0 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 404, 4)))
	if v40 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v19 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	if v20 != int32(18586424) {
		v16 = v20
		goto L8
	} else {
		goto L17
	}
L13:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	m.T0[v22].(func(*base.Module, int32))(m, v19)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	goto L3
L16:
	;
	goto L14
L17:
	;
	goto L9
L18:
	;
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 352, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 404, 4))) = v41
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 644, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v39)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	F_free_root(m, l0+int32(100), int32(0))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L3
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	goto L2
L23:
	;
	return
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	return
L26:
	;
	F_dlfree(m, l0)
	mBase = m.M
	goto L25
L27:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v67 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v71 = F_malloc_usable_size(m, l0)
	mBase = m.M
	v74 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v71))
	goto L26
}
