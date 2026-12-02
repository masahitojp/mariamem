package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_partitioned_key_cache_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v110 int32
	_ = v110
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v16 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v17 = base.I64_div_u_s(l3, v16)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v21 = base.I32_rem_u_s(l1+base.I32_wrap_i64(v17), v20)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v14 | int64(1)<<(uint(base.I64_extend_i32_u(v21))%64)
	v26 = int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v21<<(uint(int32(2))%32))), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v36 = v32 - base.I32_wrap_i64(l3-v16*v17)
	if base.Ui32(l6) < base.Ui32(v36) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v110
L2:
	;
	v38 = l6
	goto L4
L3:
	;
	v38 = v36
	goto L4
L4:
	;
	v39 = F_simple_key_cache_write(m, v31, l1, l0, l3, l4, l5, v38, l0, l8)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v39 != 0 {
		v110 = v26
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v43 = l6 - v38
	if v43 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v50 = l3 + base.I64_extend_i32_u(v38)
	v53 = v43
	v54 = l5 + v38
	goto L11
L9:
	;
	goto L10
L10:
	;
	v110 = int32(0)
	goto L1
L11:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v63 = base.I64_div_u_s(v50, v62)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v67 = base.I32_rem_u_s(l1+base.I32_wrap_i64(v63), v66)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v60 | int64(1)<<(uint(base.I64_extend_i32_u(v67))%64)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v67<<(uint(int32(2))%32))), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v53) < base.Ui32(v77) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L10
L13:
	;
	v79 = v53
	goto L15
L14:
	;
	v79 = v77
	goto L15
L15:
	;
	v80 = F_simple_key_cache_write(m, v76, l1, l0, v50, l4, v54, v79, l0, l8)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	if v80 != 0 {
		v110 = v26
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v85 = v53 - v79
	if v85 != 0 {
		v50 = v50 + base.I64_extend_i32_u(v79)
		v53 = v85
		v54 = v79 + v54
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L12
}
