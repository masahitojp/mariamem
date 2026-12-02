package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN30Frame_range_current_row_bottom12pre_next_rowEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v4 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(104))
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		if v4 < int32(0) {
			v8 = int32(1)
			v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
			if v9 != v8 {
				v15 = v8
			} else {
				v12 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v12)
				v15 = v12
			}
		} else {
			v12 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v12)
			v15 = v12
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 1))) = uint8(v15)
		return
	}
}
func F__ZN30Frame_range_current_row_bottom18pre_next_partitionEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v7 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(104))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v16 != 0 {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	return
L3:
	;
	if v7 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	if v11 != int32(1) {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v14 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))) = uint8(v14)
	goto L1
L7:
	;
	goto L6
L8:
	;
	v31 = F__Z21test_if_group_changedR4ListI11Cached_itemE(m, l0+int32(80))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L2
	} else {
		goto L16
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = l1
	goto L8
L10:
	;
	goto L11
L11:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v23 = v19 + v20*base.I32_wrap_i64(l1)
	if base.Ui32(v18) < base.Ui32(v23) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v25 = v18
	goto L14
L13:
	;
	v25 = v23
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v25
	goto L8
L15:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 1))) = uint8(v40)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v42 != 0 {
		goto L21
	} else {
		goto L22
	}
L16:
	;
	if v31 < int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))))
	if v35 != int32(1) {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v38 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v38)
	goto L15
L20:
	;
	goto L19
L21:
	;
	return
L22:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v44 = v43
	goto L23
L23:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v48 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L26
	}
L26:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v44 = v55
	goto L23
}
func F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	v8 = l0 + int32(24)
	v9 = F__ZN21Partition_read_cursor4nextEv(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	return
L3:
	;
	if v9 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v12 = l0 + int32(104)
	v14 = v12
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v40 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	if v23 == int32(0) {
		v14 = v19
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v27 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	if v28 == int64(0) {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v34 == v35 {
		goto L1
	} else {
		goto L16
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v28 - int64(1)
	return
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v34 - v37
	return
L17:
	;
	v62 = F__ZN21Partition_read_cursor4nextEv(m, v8)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L2
	} else {
		goto L23
	}
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v43 = v41
	goto L19
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v48 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 900, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v48)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v43 = v55
	goto L19
L23:
	;
	if v62 == int32(0) {
		v14 = v12
		goto L5
	} else {
		goto L24
	}
L24:
	;
	goto L6
}
func F__ZN30Frame_range_current_row_bottomD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(17023124)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v8 != int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	v29 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17023216)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v35 != v29 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	m.T0[v18].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v16 != int32(18584248) {
		v12 = v16
		goto L4
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L8
L11:
	;
	goto L5
L12:
	;
	v39 = v35
	goto L15
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(17023368)
	goto L23
L15:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v42 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
	m.T0[v45].(func(*base.Module, int32))(m, v42)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v43 != int32(18584248) {
		v39 = v43
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L16
L22:
	;
	return l0
L23:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v60 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L22
L25:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L9
	} else {
		goto L33
	}
L26:
	;
	F_my_free(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L25
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v63 == int32(0) {
		goto L22
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	F_end_slave_io_cache(m, v63)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	goto L24
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
