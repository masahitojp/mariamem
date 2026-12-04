package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13rw_trx_hash_t23rw_trx_hash_constructorEPh(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v34 int64
	_ = v34
	var v38 int64
	_ = v38
	var v42 int64
	_ = v42
	v3, v3__h = 0x0, 0x0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16003488, 0, 4)))
	v7 = l0 + v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v7, int32(16), v3, v3__h)
	base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
	v21 = m.G0
	v23 = v21 - int32(32)
	v25 = v23 + int32(16)
	v26 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = v26
	v29 = v23 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8))) = v26
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(12))), 0, 8))) = v34
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(20))), 0, 8))) = v38
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(28))), 0, 8))) = v42
	return
}
