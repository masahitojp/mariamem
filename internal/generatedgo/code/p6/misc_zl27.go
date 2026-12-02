package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL27create_json_schema_max_propP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16748108)
		} else {
		}
		return v7
	}
}
func F__ZL27emb_read_change_user_resultP8st_mysql(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(8951523)
	if l0 != 0 {
		v9 = l0 + int32(88)
	} else {
		v9 = int32(27456944)
	}
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v10 != 0 {
		v11 = int32(-1)
	} else {
		v11 = int32(1)
	}
	return v11
}
func F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v43 int64
	_ = v43
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v115 int64
	_ = v115
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v229 int32
	_ = v229
	var v249 int32
	_ = v249
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v17 = base.B2i32(base.Ui32(l2) <= base.Ui32(v16))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v17)
	if v17 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v14 + int32(16)
	return v249
L3:
	;
	goto L7
L4:
	;
	goto L5
L5:
	;
	v249 = int32(0)
	goto L2
L6:
	;
	goto L5
L7:
	;
	v22 = base.AtomicLoad32_8u(m, l1, int32(24))
	if v22 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L6
L9:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L61
	} else {
		goto L62
	}
L10:
	;
	v26 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(100000000)
	v35 = m.G0
	v37 = v35 - int32(16)
	m.G0 = v37
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 8)))
	if v39 <= int64(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	goto L12
L12:
	;
	v75 = int32(1)
	base.AtomicStore32_8(m, l1, int32(24), v75)
	v79 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v83&int32(16) != 0 {
		goto L24
	} else {
		goto L25
	}
L13:
	;
	v249 = int32(1)
	goto L2
L14:
	;
	m.G0 = v37 + int32(16)
	goto L13
L15:
	;
	v43 = base.I64_div_u_s(v39, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v43
	v47 = v43*int64(3294967296) + v39
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = uint32(v47)
	v49 = m.G1
	goto L16
L16:
	;
	v55 = F_clock_nanosleep(m, v37)
	mBase = m.M
	if v55 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L14
L18:
	;
	v56 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v55
	v60 = int32(-1)
	goto L20
L19:
	;
	v60 = int32(0)
	goto L20
L20:
	;
	if v60 != int32(-1) {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v63 == int32(27) {
		goto L16
	} else {
		goto L22
	}
L22:
	;
	goto L17
L23:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v109 = base.I64_extend_i32_u(v106)
	v110 = v81 - v80
	v115 = v109 * base.I64_extend_i32_u(l2-v110) & int64(-4096)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v120 = base.I64_extend_i32_u(int32(4) << (uint(v118) % 32))
	if base.Ui64(v120) < base.Ui64(v115) {
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v89 = v83&int32(15) - int32(3)
	if base.Ui32(v89) < base.Ui32(int32(5)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v100 = int32(base.Ui32(v83)>>(uint(int32(1))%32)) & int32(7)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v100 != 0 {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(int32(2))%32))), 16874144, 4)))
	v95 = v94
	goto L29
L28:
	;
	v95 = int32(0)
	goto L29
L29:
	;
	v106 = v95
	goto L23
L30:
	;
	v104 = int32(512) << (uint(v100) % 32)
	goto L32
L31:
	;
	v104 = v103
	goto L32
L32:
	;
	v106 = v104
	goto L23
L33:
	;
	v122 = v115
	goto L35
L34:
	;
	v122 = v120
	goto L35
L35:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v128 = F__Z16os_file_set_sizePKciyb(m, v107, v108, v122, base.B2i32(v123&int32(6) == int32(2)))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L9
	} else {
		goto L36
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v128)
	v132 = int32(1)
	v133 = v128 ^ v132
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27616700, 0, 1))) = uint8(v133)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v136 == v132 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v156 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v158 = base.AtomicLoad32_8u(m, l1, int32(24))
	if v158 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v139 = F__Z18os_file_flush_funci(m, v135)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L9
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v141 = F__Z16os_file_get_sizei(m, v135)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L9
	} else {
		goto L42
	}
L41:
	;
	v153 = l2
	goto L37
L42:
	;
	if v141 == int64(-1) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8889812), int32(8704066), int32(630))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L9
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v150 = base.I64_div_u_s(v141, v109)
	v153 = v110 + base.I32_wrap_i64(v150)
	goto L37
L46:
	;
	goto L1
L47:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8691354), int32(8704066), int32(637))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L9
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v166 = int32(0)
	base.AtomicStore32_8(m, l1, int32(24), v166)
	v169 = v153 - v110
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v169) < base.Ui32(v170) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L1
L51:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8612473), int32(8704066), int32(639))
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L9
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v177 + (v169 - v170)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v169
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v188 = int32(-1) << (uint(int32(20)-v185) % 32) & v169
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	switch v189 + int32(2) {
	case 0:
		goto L56
	default:
		goto L57
	case 2:
		goto L58
	}
L54:
	;
	goto L1
L55:
	;
	v207 = base.AtomicRmwAdd32(m, l0, int32(92), int32(1))
	v209 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	F__ZN11fil_space_t9flush_lowEv(m, l0)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L9
	} else {
		goto L60
	}
L56:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547848, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201-int32(188))), 0, 4))) = v188
	goto L6
L57:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	if v197 == int32(0) {
		goto L55
	} else {
		goto L59
	}
L58:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547784, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193-int32(188))), 0, 4))) = v188
	goto L55
L59:
	;
	goto L6
L60:
	;
	v214 = base.AtomicRmwSub32(m, l0, int32(92), int32(1))
	v216 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	goto L8
L61:
	;
	return int32(0)
L62:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL27join_init_quick_read_recordP13st_join_table(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = F__ZL20test_if_quick_selectP13st_join_table(m, l0)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		switch v4 + int32(1) {
		case 0:
			return int32(-1)
		case 1:
			v14 = int32(1)
			return v14
		default:
			v12 = F__Z21join_init_read_recordP13st_join_table(m, l0)
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				v14 = v12
				return v14
			}
		}
	}
}
