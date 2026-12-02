package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z23dict_mem_foreign_createv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52, v52__h uint64
	_, _ = v52, v52__h
	v1 = int32(0)
	v5, v5__h = 0x0, 0x0
	v9 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1, int32(100), v1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v25 = v16
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9
			v25 = v9
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4)))
		v30 = v28 + int32(56)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(24))), 0, 4)))
		if base.Ui32(v33) < base.Ui32(v30) {
			v36 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(56))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4)))
				v43 = v36
				v44 = v40 + int32(56)
				v45 = v40
				v46 = int32(36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v46)), 0, 4))) = v44
				v49 = v43 + v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 52, 4))) = int32(0)
				v52, v52__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v49, v46, v52, v52__h)
				base.Simd_p_v128_store(m, v49, int32(20), v5, v5__h)
				base.Simd_p_v128_store(m, v49, int32(4), v5, v5__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v9
				return v49
			}
		} else {
			v43 = v25
			v44 = v30
			v45 = v28
			v46 = int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v46)), 0, 4))) = v44
			v49 = v43 + v45
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 52, 4))) = int32(0)
			v52, v52__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v49, v46, v52, v52__h)
			base.Simd_p_v128_store(m, v49, int32(20), v5, v5__h)
			base.Simd_p_v128_store(m, v49, int32(4), v5, v5__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v9
			return v49
		}
	}
}
