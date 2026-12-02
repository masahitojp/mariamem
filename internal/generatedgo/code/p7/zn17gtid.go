package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Gtid_index_writerD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZN17Gtid_index_writerD2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		return
	}
}
func F__ZN17Gtid_index_writerD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	v7 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16948680)
	goto L2
L1:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, l0+int32(544))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L48
	} else {
		goto L50
	}
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 642, 1))))
	if v10 == int32(1) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L48
	} else {
		goto L49
	}
L5:
	;
	v14 = F___pthread_mutex_lock(m, int32(27749188))
	mBase = m.M
	F__ZN17Gtid_index_writer5closeEv(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	if int32(0) < v19 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v18 = F___pthread_mutex_unlock(m, int32(27749188))
	mBase = m.M
	goto L7
L9:
	;
	v23 = F_my_close(m, v19, int32(0))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v25 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	v33 = int32(0)
	goto L14
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v33<<(uint(int32(2))%32))), 0, 4)))
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	F_my_free(m, v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L47
	}
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v39 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v106 = v33 + int32(1)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	if base.Ui32(v106) <= base.Ui32(v107) {
		v33 = v106
		goto L14
	} else {
		goto L46
	}
L19:
	;
	v41 = v39
	goto L22
L20:
	;
	goto L21
L21:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v38+int32(12))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L4
	} else {
		goto L30
	}
L22:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	goto L24
L23:
	;
	goto L21
L24:
	;
	F_my_free(m, v41)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v46 != 0 {
		v41 = v46
		goto L22
	} else {
		goto L29
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L4
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	goto L23
L30:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v65 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v67 = v65
	goto L34
L32:
	;
	goto L33
L33:
	;
	if v38 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L34:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	goto L36
L35:
	;
	goto L33
L36:
	;
	F_my_free(m, v67)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v72 != 0 {
		v67 = v72
		goto L34
	} else {
		goto L41
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L4
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	goto L35
L42:
	;
	goto L18
L43:
	;
	F_dlfree(m, v38)
	mBase = m.M
	goto L42
L44:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v90 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v94 = F_malloc_usable_size(m, v38)
	mBase = m.M
	v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
	goto L43
L46:
	;
	goto L15
L47:
	;
	goto L3
L48:
	;
	return int32(0)
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16948700)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v138 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	goto L54
L52:
	;
	goto L53
L53:
	;
	return l0
L54:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F_my_free(m, v139)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L48
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
