package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Histogram_json_hb17point_selectivityEP5FieldP12st_key_ranged(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) float64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v31 float64
	_ = v31
	var v34 float64
	_ = v34
	var v36 float64
	_ = v36
	var v40 float64
	_ = v40
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v18 = F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi(m, l0, l1, v11+base.B2i32(v12 != int32(0)), v9+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return float64(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v25 = v22 + v18<<(uint(int32(5))%32)
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 8)))
		if v26 == int64(1) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			if v30 != 0 {
				v40 = float64(0)
			} else {
				v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8)))
				if v18 != 0 {
					v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25-int32(16))), 0, 8)))
					v36 = v34
				} else {
					v36 = float64(0)
				}
				v40 = base.F64_div(base.F64_sub(v31, v36), base.F64_convert_i64_s(v26))
			}
		} else {
			v31 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8)))
			if v18 != 0 {
				v34 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25-int32(16))), 0, 8)))
				v36 = v34
			} else {
				v36 = float64(0)
			}
			v40 = base.F64_div(base.F64_sub(v31, v36), base.F64_convert_i64_s(v26))
		}
		m.G0 = v9 + int32(16)
		return v40
	}
}
func F__ZN17Histogram_json_hb9serializeEP5Field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	v10 = base.B2i32(v8 < int32(0))
	if v8 < int32(0) {
		v11 = v5
	} else {
		v11 = l0 + int32(8)
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v8 < int32(0) {
		v13 = v12
	} else {
		v13 = v8
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v11, v13, int32(18519724))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return
	} else {
		return
	}
}
