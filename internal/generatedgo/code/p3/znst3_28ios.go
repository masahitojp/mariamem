package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__28ios_base15sync_with_stdioEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v1 = l0
	v3 = int32(18556436)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18556436, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18556436, 0, 1))) = uint8(v1)
	return v4
}
func F__ZNSt3__28ios_base5imbueERKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v6 = m.G0
	v8 = l1 + int32(28)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v9
	if v9 != int32(27464528) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v16 = F__ZNSt3__26localeaSERKS0_(m, v8, l2)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v15 = base.AtomicRmwAdd32(m, v9, int32(4), int32(1))
	goto L4
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	return
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v23 = v18
	v25 = v18<<(uint(int32(2))%32) - int32(4)
	goto L10
L8:
	;
	goto L9
L9:
	;
	return
L10:
	;
	goto L12
L11:
	;
	goto L9
L12:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v25)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v25)), 0, 4)))
	m.T0[v34].(func(*base.Module, int32, int32, int32))(m, int32(1), l1, v31)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v47 = v23 - int32(1)
	if v47 != 0 {
		v23 = v47
		v25 = v25 - int32(4)
		goto L10
	} else {
		goto L17
	}
L14:
	;
	v37 = int32(m.ExcTag)
	v38 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v6
	v41 = F__ZNSt3__26localeD1Ev(m, l0)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	{
		m.ExcTag = uint32(v37)
		m.ExcVals[0] = uint64(v38)
		m.ExcPending = 1
	}
	goto L5
L17:
	;
	goto L11
}
