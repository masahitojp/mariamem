package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEE6xsgetnEPwl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	v4 = int32(0)
	if l2 <= v4 {
		v61 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v61
L2:
	;
	v11 = l1
	v16 = v4
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v17) < base.Ui32(v18) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v61 = v53
	goto L1
L5:
	;
	v53 = v49 + v16
	if v53 < l2 {
		v11 = v52
		v16 = v53
		goto L3
	} else {
		goto L21
	}
L6:
	;
	v20 = l2 - v16
	v23 = (v18 - v17) >> (uint(int32(2)) % 32)
	if v20 < v23 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 40, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v25 = v20
	goto L11
L10:
	;
	v25 = v23
	goto L11
L11:
	;
	if v25 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v27 = v25 << (uint(int32(2)) % 32)
	if v27 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v30 = v17
	goto L14
L14:
	;
	v33 = v25 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v30 + v33
	v49 = v25
	v52 = v11 + v33
	goto L5
L15:
	;
	base.MemoryCopy(m, v11, v17, v27)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v30 = v29
	goto L14
L18:
	;
	return int32(0)
L19:
	;
	if v39 == int32(-1) {
		v61 = v16
		goto L1
	} else {
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v39
	v49 = int32(1)
	v52 = v11 + int32(4)
	goto L5
L21:
	;
	goto L4
}
func F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEEC2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16855980)
	v6 = F__ZNSt3__26localeC2Ev(m, l0+int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v12 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8))) = v12
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v12
		return l0
	}
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16856140)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16855732)
	v25 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
