package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9READ_INFOD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	v5 = m.G0
	goto L1
L1:
	;
	v8 = F_end_io_cache(m, l0+int32(120))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	v19 = v17
	v21 = v16
	goto L10
L8:
	;
	goto L9
L9:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	if v68 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L10:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 1))))
	if v22 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 1))) = uint8(v25)
	goto L15
L13:
	;
	goto L14
L14:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 1))))
	if v36 == int32(1) {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	F_my_free(m, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 1))) = uint8(v39)
	goto L23
L21:
	;
	goto L22
L22:
	;
	if v19 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L23:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
	F_my_free(m, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L5
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v63 != 0 {
		v19 = v63
		v21 = v62
		goto L10
	} else {
		goto L32
	}
L29:
	;
	F_dlfree(m, v19)
	mBase = m.M
	goto L28
L30:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v53 == int32(0) {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v57 = F_malloc_usable_size(m, v19)
	mBase = m.M
	v60 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v57))
	goto L29
L32:
	;
	goto L11
L33:
	;
	v71 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))) = uint8(v71)
	goto L36
L34:
	;
	goto L35
L35:
	;
	return
L36:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	F_my_free(m, v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L35
L38:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
