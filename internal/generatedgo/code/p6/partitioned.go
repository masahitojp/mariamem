package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_partitioned_key_cache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int64
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int64
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v91 int32
	_ = v91
	v9 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v15 = base.I64_extend_i32_u(v14)
	v16 = base.I64_div_u_s(l2, v15)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v20 = base.I32_rem_u_s(l1+base.I32_wrap_i64(v16), v19)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v20<<(uint(int32(2))%32))), 0, 4)))
	v28 = v14 - base.I32_wrap_i64(l2-v15*v16)
	if base.Ui32(l5) < base.Ui32(v28) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v91
L2:
	;
	v30 = l5
	goto L4
L3:
	;
	v30 = v28
	goto L4
L4:
	;
	v31 = F_simple_key_cache_read(m, v24, l1, l2, l3, l4, v30, l5, l5)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v31 == int32(0) {
		v91 = v9
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v37 = l5 - v30
	if v37 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v43 = l2 + base.I64_extend_i32_u(v30)
	v46 = v37
	v49 = l4 + v30
	goto L11
L9:
	;
	goto L10
L10:
	;
	v91 = l4
	goto L1
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v55 = base.I64_div_u_s(v43, base.I64_extend_i32_u(v53))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v59 = base.I32_rem_u_s(l1+base.I32_wrap_i64(v55), v58)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v59<<(uint(int32(2))%32))), 0, 4)))
	if base.Ui32(v46) < base.Ui32(v53) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v65 = v46
	goto L15
L14:
	;
	v65 = v53
	goto L15
L15:
	;
	v66 = F_simple_key_cache_read(m, v63, l1, v43, l3, v49, v65, v46, v46)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	if v66 == int32(0) {
		v91 = v9
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v73 = v46 - v65
	if v73 != 0 {
		v43 = v43 + base.I64_extend_i32_u(v65)
		v46 = v73
		v49 = v65 + v49
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
}
