package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ERR_clear_error(m *base.Module) {
	var v2 int32
	_ = v2
	F_wc_ClearErrorNodes(m)
	v2 = m.ExcPending
	if v2 != 0 {
		return
	} else {
		return
	}
}
func F_wolfSSL_ERR_load_ERR_strings(m *base.Module) int32 {
	return int32(1)
}
func F_wolfSSL_ERR_print_errors_fp(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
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
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(96)
	m.G0 = v6
	v8 = F_wolfSSL_ERR_reason_error_string(m, l1)
	mBase = m.M
	v10 = F_strncpy(m, v6, v8, int32(80))
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 79, 1))) = uint8(v3)
	v13 = F_fputs(m, v6, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		m.G0 = v6 + int32(96)
		return
	}
}
