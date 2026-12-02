package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15sp_cursor_arrayD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v7 = m.G0
	goto L1
L1:
	;
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	goto L4
L2:
	;
	goto L28
L3:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L26
	} else {
		goto L27
	}
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	F_delete_dynamic(m, l0)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L25
	}
L6:
	;
	v16 = v12
	v17 = int32(0)
	goto L7
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v17<<(uint(int32(2))%32))), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 72, 4)))
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v30 == int32(0) {
		goto L5
	} else {
		goto L14
	}
L9:
	;
	v27 = F__ZN9sp_cursor5closeEP3THD(m, v25, v11)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	v30 = v16
	goto L11
L11:
	;
	v32 = v17 + int32(1)
	if base.Ui32(v32) < base.Ui32(v30) {
		v16 = v30
		v17 = v32
		goto L7
	} else {
		goto L13
	}
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v30 = v29
	goto L11
L13:
	;
	goto L8
L14:
	;
	v36 = int32(0)
	v39 = v30
	v40 = v36
	v41 = v36
	goto L15
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v40)), 0, 4)))
	if v46 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L5
L17:
	;
	goto L20
L18:
	;
	v52 = v39
	goto L19
L19:
	;
	v56 = v41 + int32(1)
	if base.Ui32(v56) < base.Ui32(v52) {
		v39 = v52
		v40 = v40 + int32(4)
		v41 = v56
		goto L15
	} else {
		goto L24
	}
L20:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	m.T0[v48].(func(*base.Module, int32))(m, v46)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = v51
	goto L19
L22:
	;
	goto L3
L23:
	;
	goto L21
L24:
	;
	goto L16
L25:
	;
	goto L2
L26:
	;
	return
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	F_delete_dynamic(m, l0)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	return
L30:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
