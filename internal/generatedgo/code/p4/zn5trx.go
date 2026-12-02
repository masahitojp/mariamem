package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5trx_t11evict_tableEyb(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739692, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739688, 0, 4)))
	v17 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64)))+base.I32_wrap_i64(l1)*int32(31), v16)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v17<<(uint(int32(2))%32))), 0, 4)))
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	if v32 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L3:
	;
	v23 = v21
	goto L6
L4:
	;
	goto L5
L5:
	;
	v32 = int32(0)
	goto L2
L6:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8)))
	if l1 == v24 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v32 = v23
	goto L2
L9:
	;
	goto L10
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v26 != 0 {
		v23 = v26
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 160, 8))) = int64(0)
	v38 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v32, int32(352), 4)))))
	switch v38 {
	case 0:
		goto L13
	case 1:
		goto L1
	default:
		goto L14
	}
L13:
	;
	if l2 != 0 {
		goto L1
	} else {
		goto L17
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8818698), int32(8701352), int32(1579))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 356, 4)))
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v32, int32(1), base.B2i32(v45 != int32(0)))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	if v45 == int32(0) {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	v53 = v32 + v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(0)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v56
	if v56 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v58)), 0, 4))) = v32
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4))) = v32
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 4)))
	if v62 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1320, 4))) = v32
	goto L25
L24:
	;
	goto L25
L25:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4))) = v66 + int32(1)
	goto L1
}
