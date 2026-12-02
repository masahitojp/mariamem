package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL29innodb_old_blocks_time_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	v7 = int64(65534)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v13 = base.I64_div_u_s(base.I64_extend_i32_u(v8)+int64(999), int64(1000))
	if base.Ui64(v7) <= base.Ui64(v13) {
		v16 = v7
	} else {
		v16 = v13
	}
	base.AtomicStore64_16(m, int32(18740034), int32(0), v16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740572, 0, 4))) = v8
	return
}
