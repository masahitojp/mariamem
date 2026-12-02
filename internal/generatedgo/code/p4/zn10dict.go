package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int64
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int64
	_ = v222
	var v229 int32
	_ = v229
	var v247 int32
	_ = v247
	v7 = m.G0
	v9 = v7 - int32(752)
	m.G0 = v9
	goto L1
L1:
	;
	v11 = F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L5
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L58
	} else {
		goto L59
	}
L4:
	;
	m.G0 = v9 + int32(752)
	return v229
L5:
	;
	if v11 != 0 {
		v229 = v11
		goto L4
	} else {
		goto L6
	}
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 8))) = int64(0)
	v15, v15__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v9, int32(728), v15, v15__h)
	v19 = v9 + int32(8)
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(372))), 0, 4)))
	goto L7
L7:
	;
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v24 = F__Z10thd_to_trxPK3THD(m, v23)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L3
	} else {
		goto L11
	}
L9:
	;
	v27 = int32(0)
	goto L10
L10:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v9 + int32(40)
	v42 = v9 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 176, 4))) = v42
	v45 = v9 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 164, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 172, 4))) = v42
	goto L12
L11:
	;
	v27 = v24
	goto L10
L12:
	;
	v51 = F__ZL19dict_load_table_oneR5mtr_tRKN3st_4spanIKcEE17dict_err_ignore_tRNSt3__25dequeIPS3_12ut_allocatorISA_Lb1EEEE(m, v19, l0, l1, v9+int32(728))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 748, 4)))
	if v59 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	F__ZN5mtr_tD2Ev(m, v19)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L3
	} else {
		goto L29
	}
L16:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(base.Ui32(v61)>>(uint(int32(8))%32))&int32(16777212))), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v61&int32(1023)<<(uint(int32(2))%32))), 0, 4)))
	v74 = F_strlen(m, v73)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v73
	v77 = F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE(m, v9)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L3
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	if v77 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v83 = F__ZL19dict_load_table_oneR5mtr_tRKN3st_4spanIKcEE17dict_err_ignore_tRNSt3__25dequeIPS3_12ut_allocatorISA_Lb1EEEE(m, v19, v9, l1, v9+int32(728))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L3
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 748, 4)))
	v86 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 748, 4))) = v85 - v86
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 4)))
	v91 = v89 + v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 4))) = v91
	if base.Ui32(v91) < base.Ui32(int32(2048)) {
		goto L14
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v96 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4))) = v109 + int32(4)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 4))) = v113 - int32(1024)
	goto L14
L26:
	;
	F_dlfree(m, v96)
	mBase = m.M
	goto L25
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v100 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v104 = F_malloc_usable_size(m, v96)
	mBase = m.M
	v107 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v104))
	goto L26
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 748, 4))) = int32(0)
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 736, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4)))
	v125 = (v121 - v122) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v125) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v128 = v122
	goto L33
L31:
	;
	v157 = v122
	v158 = v125
	v161 = v121
	goto L32
L32:
	;
	switch v158 - int32(1) {
	case 0:
		v167 = int32(512)
		goto L41
	case 1:
		goto L42
	default:
		goto L40
	}
L33:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if v134 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v157 = v149
	v158 = v154
	v161 = v151
	goto L32
L35:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4)))
	v149 = v147 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4))) = v149
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 736, 4)))
	v153 = int32(2)
	v154 = (v151 - v149) >> (uint(v153) % 32)
	if base.Ui32(v153) < base.Ui32(v154) {
		v128 = v149
		goto L33
	} else {
		goto L39
	}
L36:
	;
	F_dlfree(m, v134)
	mBase = m.M
	goto L35
L37:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v138 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v142 = F_malloc_usable_size(m, v134)
	mBase = m.M
	v145 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v142))
	goto L36
L39:
	;
	goto L34
L40:
	;
	if v157 == v161 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 744, 4))) = v167
	goto L40
L42:
	;
	v167 = int32(1024)
	goto L41
L43:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 728, 4)))
	if v209 == int32(0) {
		v229 = v51
		goto L4
	} else {
		goto L53
	}
L44:
	;
	v171 = v157
	goto L45
L45:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	if v177 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 732, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 736, 4)))
	if v193 == v194 {
		goto L43
	} else {
		goto L52
	}
L47:
	;
	v191 = v171 + int32(4)
	if v191 != v161 {
		v171 = v191
		goto L45
	} else {
		goto L51
	}
L48:
	;
	F_dlfree(m, v177)
	mBase = m.M
	goto L47
L49:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v181 == int32(0) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v185 = F_malloc_usable_size(m, v177)
	mBase = m.M
	v188 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v185))
	goto L48
L51:
	;
	goto L46
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 736, 4))) = v194 + (v193-v194+int32(3))&int32(-4)
	goto L43
L53:
	;
	if v209 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v229 = v51
	goto L4
L55:
	;
	F_dlfree(m, v209)
	mBase = m.M
	goto L54
L56:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v215 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v219 = F_malloc_usable_size(m, v209)
	mBase = m.M
	v222 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v219))
	goto L55
L58:
	;
	return int32(0)
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN10dict_sys_t4lockEv(m *base.Module) {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	v5 = int32(0)
	v9 = base.AtomicRmwCmpxchg32(m, int32(18739648), v5, v5, int32(2147483647))
	if v9 != 0 {
		F__ZN10dict_sys_t9lock_waitEv(m)
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
