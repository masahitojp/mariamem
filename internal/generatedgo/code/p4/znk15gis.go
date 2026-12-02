package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Gis_line_string7get_mbrEP3MBRPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 float64
	_ = v26
	var v27 float64
	_ = v27
	var v28 float64
	_ = v28
	var v29 float64
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v39 float64
	_ = v39
	var v40 float64
	_ = v40
	var v45 float64
	_ = v45
	var v46 float64
	_ = v46
	var v49 float64
	_ = v49
	var v52 float64
	_ = v52
	var v55 float64
	_ = v55
	var v58 float64
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v4 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = v14 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v17) < base.Ui32(v16) {
		v66 = v4
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		if base.Ui32(int32(base.Ui32(v17-v16)>>(uint(int32(4))%32))) < base.Ui32(v19) {
			v66 = v4
		} else {
			if v19 == int32(0) {
				v66 = v16
			} else {
				v26 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
				v27 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v28 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v30 = v19
				v33 = v16
				v37 = v26
				v38 = v27
				v39 = v28
				v40 = v29
				for {
					v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(8))), 0, 8)))
					v46 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
					if base.F64_gt(v40, v46) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v46
						v49 = v46
					} else {
						v49 = v40
					}
					if base.F64_gt(v46, v39) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v46
						v52 = v46
					} else {
						v52 = v39
					}
					if base.F64_lt(v45, v38) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v45
						v55 = v45
					} else {
						v55 = v38
					}
					if base.F64_gt(v45, v37) != 0 {
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v45
						v58 = v45
					} else {
						v58 = v37
					}
					v60 = v33 + int32(16)
					v62 = v30 - int32(1)
					if v62 != 0 {
						v30 = v62
						v33 = v60
						v37 = v58
						v38 = v55
						v39 = v52
						v40 = v49
						continue
					} else {
						break
					}
					break
				}
				v66 = v60
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v66
	return base.B2i32(v66 == int32(0))
}
func F__ZNK15Gis_multi_point8is_validEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	v5 = int32(1)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v9) < base.Ui32(v6+int32(4)) {
		v19 = v5
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		if base.Ui32(int32(base.Ui32(v9-v6)>>(uint(int32(4))%32))) < base.Ui32(v11) {
			v19 = v5
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
			v19 = int32(0)
		}
	}
	return v19
}
