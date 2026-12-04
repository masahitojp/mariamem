package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	v5 = m.G0
	v7 = v5 - int32(32)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(16))), 0, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8512714), v7)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(32)
		return int32(-1)
	}
}
func F__ZN19binlog_chunk_reader4seekEyy(m *base.Module, l0 int32, l1 int64, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l1
	v12 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 2))) = uint16(v12)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 42, 1))) = uint8(v4)
	v19 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	v20 = int64(base.Ui64(l2) >> (uint(v19) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = uint32(v20)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739268, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4))) = base.I32_wrap_i64(l2) & (v24 - int32(1))
	F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m, l0, v7+int32(8))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		return
	} else {
		m.G0 = v7 + int32(48)
		return
	}
}
