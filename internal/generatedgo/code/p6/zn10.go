package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	if l1 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v101 = F___cxa_begin_catch(m, l5)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L13
	} else {
		goto L19
	}
L2:
	;
	v22 = l2 & int32(15)
	v45 = int32(0)
	v49 = l1 + (base.I32_wrap_i64(l0) ^ int32(-1))
	v50 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v97 = F___cxa_begin_catch(m, l5)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L13
	} else {
		goto L17
	}
L5:
	;
	v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v60 = v54&int32(127)<<(uint(v45)%32) | v50
	v62 = v49 + int32(1)
	if v54 < int32(0) {
		v45 = v45 + int32(7)
		v49 = v62
		v50 = v60
		goto L5
	} else {
		goto L7
	}
L6:
	;
	m.G0 = v19 + int32(16)
	return base.B2i32(v60 == int32(0))
L7:
	;
	if v60 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	if base.Ui32(int32(12)) < base.Ui32(v22) {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L6
L11:
	;
	if int32(base.Ui32(int32(7197))>>(uint(v22)%32))&int32(1) == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32)+int32(8962104))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = l1 + v67*v60
	v73 = F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm(m, v19+int32(12), l2, l6)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = l4
	v78 = int32(0)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32, int32, int32) int32)(m, v73, l3, v19+int32(8))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v84 == int32(0) {
		v45 = v78
		v49 = v62
		v50 = v78
		goto L5
	} else {
		goto L16
	}
L16:
	;
	goto L10
L17:
	;
	F__ZSt9terminatev(m)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5-int32(36))), 0, 4)))
	F__ZSt11__terminatePFvvE(m, v105)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
