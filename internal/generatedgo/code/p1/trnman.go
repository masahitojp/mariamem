package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_trnman_can_read_from(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = l1
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	if base.Ui64(l1) < base.Ui64(v12) {
		v36 = int32(1)
		m.G0 = v8 + int32(16)
		return v36
	} else {
		v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
		if base.Ui64(v14) <= base.Ui64(l1) {
			v36 = base.B2i32(l1 == v14)
			m.G0 = v8 + int32(16)
			return v36
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v19 = int32(8)
			v22 = F_lf_hash_search(m, int32(18998912), v18, v8+v19, v19)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				switch v22 {
				case 0:
					v36 = v22
				case 1:
					v36 = int32(-1)
				default:
					v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v31 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(8), 4))), uint32(v31))
					v36 = base.B2i32(base.Ui64(v29) < base.Ui64(v27))
				}
				m.G0 = v8 + int32(16)
				return v36
			}
		}
	}
}
func F_trnman_destroy(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4)))
	if v5 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v6 = v5
	goto L7
L5:
	;
	goto L6
L6:
	;
	F_lf_hash_destroy(m, int32(18998912))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L13
	} else {
		goto L16
	}
L7:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4))) = v8
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	goto L10
L8:
	;
	goto L6
L9:
	;
	F_my_free(m, v6)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	return
L14:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4)))
	if v21 != 0 {
		v6 = v21
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999032, 0, 4)))
	goto L18
L17:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4)))
	F_my_free(m, v34+int32(4))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L13
	} else {
		goto L21
	}
L18:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4))) = int32(0)
	goto L3
}
