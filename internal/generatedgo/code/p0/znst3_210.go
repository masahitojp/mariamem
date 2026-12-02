package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__210__function16__policy_invokerIFvP16Master_info_fileEE11__call_implB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE4_x24_10S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5117, 1))) = uint8(v4)
	goto L6
L2:
	;
	goto L3
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5112, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l1+int32(5112))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	return
L5:
	;
	goto L4
L6:
	;
	v10 = l1 + int32(5116)
	v11 = v3
	v12 = int32(511)
	goto L9
L8:
	;
	v28 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v28)
	goto L5
L9:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))) = uint8(v14)
	if v14 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v18 = int32(1)
	v19 = v10 + v18
	v23 = v12 - v18
	if v23 != 0 {
		v10 = v19
		v11 = v11 + v18
		v12 = v23
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return
L14:
	;
	return
}
func F__ZNSt3__210__function16__policy_invokerIFvP16Master_info_fileEE11__call_implB8ne200100INS0_20__default_alloc_funcIZ10MYSQLparseP3THDE4_x24_12S4_EEEEvPKNS0_16__policy_storageES3_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5688, 1))))
	if v3 == int32(1) {
		v6 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5688, 1))) = uint8(v6)
	} else {
	}
	return
}
func F__ZNSt3__210__stdinbufIwE9pbackfailEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = int32(-1)
	if l1 == v10 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(32)
	return v96
L2:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	if v13 != 0 {
		v96 = v10
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
	if v19 != int32(1) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(base.B2i32(v14 != int32(-1)))
	v96 = v14
	goto L1
L6:
	;
	v90 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = l1
	v96 = l1
	goto L1
L7:
	;
	if v18&int32(1) == int32(0) {
		goto L6
	} else {
		goto L13
	}
L8:
	;
	if v18&int32(1) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v29 = F_ungetwc(m, v27, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	if v29 == int32(-1) {
		v96 = int32(-1)
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v39
	v41 = int32(-1)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v47 = v8 + int32(20)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v42, v43, v8+int32(16), v47, v8+int32(12), v8+int32(24), v8+int32(32), v47)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	goto L17
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 1))) = uint8(v62)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v8 + int32(25)
	goto L14
L16:
	;
	switch v58 - int32(1) {
	case 0, 1:
		v96 = v41
		goto L1
	case 2:
		goto L15
	default:
		goto L14
	}
L17:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	if base.Ui32(v72) <= base.Ui32(v8+int32(24)) {
		goto L6
	} else {
		goto L19
	}
L18:
	;
	v96 = v41
	goto L1
L19:
	;
	v77 = v72 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v77
	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v81 = F_ungetc(m, v79, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	if v81 != int32(-1) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L18
}
func F__ZNSt3__210__stdinbufIwED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853804)
	v6 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v11 == int32(0) {
			} else {
				v15 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v18 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v15))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
