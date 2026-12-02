package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26binlog_checkpoint_callbackPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F___pthread_mutex_lock(m, int32(27465680))
	mBase = m.M
	v9 = int32(27467360)
	goto L2
L1:
	;
	v26 = F___pthread_mutex_unlock(m, int32(27465680))
	mBase = m.M
	return
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	if v11 == int32(27467364) {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v20 + int32(1)
	goto L1
L4:
	;
	if v11 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if v18 != v4 {
		v9 = v11 + int32(8)
		goto L2
	} else {
		goto L6
	}
L6:
	;
	goto L3
}
func F__ZL26get_partition_id_key_nosubP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v8 = F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v8
		v13 = base.I64_rem_u_s(v8, v6)
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = uint32(v13)
		return int32(0)
	}
}
func F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	v7 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(640)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	base.MemoryFill(m, v21+int32(520), v7, int32(120))
	if l5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v32 = int32(2)
	goto L3
L2:
	;
	v32 = int32(1)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 632, 4))) = v32
	if l4 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v21 + int32(640)
	return v230
L5:
	;
	v34 = v24
	goto L7
L6:
	;
	v34 = v23
	goto L7
L7:
	;
	if v34 == int32(0) {
		v230 = v7
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v53 = v34
	v54 = l0 + int32(16)
	v55 = l0 + int32(28)
	goto L9
L9:
	;
	if l4 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v230 = int32(0)
	goto L4
L11:
	;
	v220 = v53 - int32(1)
	if v220 != 0 {
		v53 = v220
		v54 = v63
		v55 = v64
		goto L9
	} else {
		goto L48
	}
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 84, 4)))
	if base.Ui32(int32(6)) < base.Ui32(v67) {
		goto L11
	} else {
		goto L16
	}
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v63 = v54
	v64 = v61
	v65 = v61
	goto L12
L14:
	;
	goto L15
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v63 = v62
	v64 = v55
	v65 = v62
	goto L12
L16:
	;
	if int32(1)<<(uint(v67)%32)&int32(76) == int32(0) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v81 = base.B2i32(v67 == int32(3))&base.B2i32(v24 != int32(0)) | base.B2i32(v67 == int32(6))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v82 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v83 = int32(1)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
	if base.Ui32(v84) <= base.Ui32(v83) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 616, 4))) = v153
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 80, 4)))
	switch v156 {
	case 0:
		v163 = int32(8749509)
		goto L36
	case 1:
		goto L37
	default:
		goto L38
	}
L21:
	;
	v87 = v83
	goto L23
L22:
	;
	v87 = v84
	goto L23
L23:
	;
	v101 = v66 + int32(4)
	v106 = v87
	goto L24
L24:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 616, 4))) = v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 4)))
	switch v115 {
	case 0:
		v122 = int32(8749509)
		goto L26
	case 1:
		goto L27
	default:
		goto L28
	}
L25:
	;
	goto L11
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 536, 4))) = v122
	v124 = F_strlen(m, v122)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 540, 4))) = v124
	v126 = int32(1)
	v130 = F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m, v21, int32(513), l2, v66+int32(56), v111+int32(56), v81)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v122 = int32(8722012)
	goto L26
L28:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116<<(uint(int32(2))%32))), 27458080, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v122 = v120
	goto L26
L29:
	;
	return int32(0)
L30:
	;
	if v130 != 0 {
		v230 = v126
		goto L4
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 520, 4))) = v21
	v135 = F_strlen(m, v21)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 524, 4))) = v135
	v141 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v21+int32(520), v21+int32(516))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	if v141 != 0 {
		v230 = v126
		goto L4
	} else {
		goto L33
	}
L33:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 516, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 64, 4))) = v143
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v143
	goto L34
L34:
	;
	v152 = v106 - int32(1)
	if v152 != 0 {
		v101 = v110
		v106 = v152
		goto L24
	} else {
		goto L35
	}
L35:
	;
	goto L25
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 536, 4))) = v163
	v165 = F_strlen(m, v163)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 540, 4))) = v165
	v167 = int32(1)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 4)))
	v171 = F__Z21create_partition_namePcmPKcS1_jb(m, v21, int32(513), l2, v169, v81, v167)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L29
	} else {
		goto L39
	}
L37:
	;
	v163 = int32(8722012)
	goto L36
L38:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157<<(uint(int32(2))%32))), 27458080, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v163 = v161
	goto L36
L39:
	;
	if v171 != 0 {
		v230 = v167
		goto L4
	} else {
		goto L40
	}
L40:
	;
	switch l5 - int32(1) {
	case 0:
		goto L42
	case 1:
		goto L44
	default:
		goto L43
	}
L41:
	;
	v191 = F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m, v21+int32(520), v21+int32(516))
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L29
	} else {
		goto L45
	}
L42:
	;
	v181 = F_strlen(m, l3)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 524, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 520, 4))) = l3
	v184 = F_strlen(m, v21)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 532, 4))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 528, 4))) = v21
	goto L41
L43:
	;
	v178 = F_strlen(m, v21)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 524, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 520, 4))) = v21
	goto L41
L44:
	;
	v175 = F_strlen(m, l3)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 532, 4))) = v175
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 528, 4))) = l3
	goto L43
L45:
	;
	if v191 != 0 {
		v230 = v167
		goto L4
	} else {
		goto L46
	}
L46:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 516, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 64, 4))) = v193
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 12, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v193
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v193
	goto L47
L47:
	;
	goto L11
L48:
	;
	goto L10
}
