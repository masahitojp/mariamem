package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12dict_index_t16assign_new_v_colEm(m *base.Module, l0 int32, l1 int32) {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(36))), 0, 4)))
	v16 = v14 + int32(8)
	if base.Ui32(v11) < base.Ui32(v16) {
		v19 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v7, int32(8))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(36))), 0, 4)))
			v26 = v19
			v27 = v23 + int32(8)
			v28 = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(36))), 0, 4))) = v27
			v32 = v26 + v28
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = l1
			return
		}
	} else {
		v26 = v8
		v27 = v16
		v28 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(36))), 0, 4))) = v27
		v32 = v26 + v28
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v32
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = l1
		return
	}
}
func F__ZN12dict_table_t12init_instantERKS_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v208 int32
	_ = v208
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(24))), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	v20 = int32(1023)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
	v26 = int32(base.Ui32(v22)>>(uint(int32(10))%32)) & v20
	v28 = v26 + int32(2)
	v31 = (v19&v20 - v28) << (uint(int32(1)) % 32)
	v35 = (v31 + int32(6)) & int32(-8)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(36))), 0, 4)))
	v39 = v35 + v38
	if base.Ui32(v17) < base.Ui32(v39) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v31 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v42 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v13, v31)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v50 = v14
	v51 = v39
	v52 = v38
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
	v60 = v50 + v52
	goto L1
L5:
	;
	return
L6:
	;
	if v42 == int32(0) {
		v60 = int32(0)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4)))
	v50 = v42
	v51 = v48 + v35
	v52 = v48
	goto L4
L8:
	;
	base.MemoryFill(m, v60, int32(0), v31)
	goto L10
L9:
	;
	goto L10
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4))) = v60
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if base.Ui32(v28) < base.Ui32(v65&int32(1023)) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8574696), int32(222))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L5
	} else {
		goto L43
	}
L12:
	;
	v75 = v60
	v79 = v26*int32(12) + int32(24)
	v83 = v28
	goto L15
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v86 = v85 + v79
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	v89 = int32(1023)
	v90 = v88 & v89
	if v90 != v89 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L14
L17:
	;
	v185 = v83 + int32(1)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if base.Ui32(v185) < base.Ui32(v186&int32(1023)) {
		v75 = v75 + int32(2)
		v79 = v79 + int32(12)
		v83 = v185
		goto L15
	} else {
		goto L42
	}
L18:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	v94 = v93 | v90
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v94)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(4))), 0, 4)))
	v100 = v98 & int32(255)
	if base.Ui32(int32(14)) < base.Ui32(v100) {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v104 = int32(1) << (uint(v100) % 32)
	if v104&int32(1868) != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
	v140 = v138 | int32(-32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v140)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 1, 1))))
	if v143&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L23:
	;
	v131 = int32(base.Ui32(v98)>>(uint(int32(8))%32)) & int32(65535)
	if base.Ui32(v131) <= base.Ui32(int32(768)) {
		goto L30
	} else {
		goto L31
	}
L24:
	;
	v107 = int32(0)
	if v104&int32(22578) != 0 {
		v136 = v107
		goto L22
	} else {
		goto L25
	}
L25:
	;
	if v100 != int32(13) {
		goto L11
	} else {
		goto L26
	}
L26:
	;
	if (int32(base.Ui32(v98)>>(uint(int32(24))%32))^int32(base.Ui32(v98)>>(uint(int32(27))%32)))&int32(7) == int32(0) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	if v121&int32(1024) != 0 {
		goto L23
	} else {
		goto L28
	}
L28:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v124&int32(1) != 0 {
		v136 = v107
		goto L22
	} else {
		goto L29
	}
L29:
	;
	goto L23
L30:
	;
	v135 = v131
	goto L32
L31:
	;
	v135 = int32(0)
	goto L32
L32:
	;
	v136 = v135
	goto L22
L33:
	;
	v147 = v138 | int32(-16384)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v147)
	v149 = v147
	goto L35
L34:
	;
	v149 = v140
	goto L35
L35:
	;
	if v136 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v165 = v163 | v149
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))) = uint16(v165)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = v168 + (v169 - v171)
	goto L17
L37:
	;
	v163 = v136 + int32(1)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v152 = int32(1)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	if v154&int32(16711680) != 0 {
		v163 = v152
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v158 = v154 & int32(255)
	if v158 == int32(5) {
		v163 = v152
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v163 = base.B2i32(v158 == int32(14))
	goto L36
L42:
	;
	goto L16
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
