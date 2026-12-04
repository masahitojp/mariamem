package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11fil_space_t10read_page0EPKhb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v5 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	goto L3
L3:
	;
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v9 = int32(0)
	goto L5
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v19 == int32(-1) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v15 = base.AtomicRmwCmpxchg32(m, l0, int32(92), v9, v9+int32(1))
	if v9 == v15 {
		goto L4
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	if base.Ui32(v15) < base.Ui32(int32(1073741824)) {
		v9 = v15
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	goto L12
L10:
	;
	goto L11
L11:
	;
	v34 = base.AtomicRmwSub32(m, l0, int32(92), int32(1))
	return
L12:
	;
	v22 = int32(0)
	v24 = F__ZL18fil_node_open_fileP10fil_node_tPKhb(m, v7, v22, v22)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	return
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11fil_space_t6renameEPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int64
	_ = v131
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(768)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v18 == v5 {
		v41 = v17
		v42 = v18
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(768)
	return v246
L2:
	;
	if v42-v41 == int32(0) {
		v246 = v5
		goto L1
	} else {
		goto L10
	}
L3:
	;
	goto L2
L4:
	;
	if v17 != v18 {
		v41 = v17
		v42 = v18
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v22 = int32(1)
	v26 = l1 + v22
	v27 = v14 + v22
	goto L6
L6:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if v31 == int32(0) {
		v41 = v30
		v42 = v31
		goto L3
	} else {
		goto L8
	}
L7:
	;
	v41 = v30
	v42 = v31
	goto L3
L8:
	;
	v34 = int32(1)
	if v30 == v31 {
		v26 = v26 + v34
		v27 = v27 + v34
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	goto L11
L11:
	;
	if l2 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	F__ZN5mtr_tD2Ev(m, v168)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L55
	} else {
		goto L57
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L55
	} else {
		goto L56
	}
L14:
	;
	v48 = F__Z19os_file_rename_funcPKcS0_(m, v14, l1)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 767, 1))) = uint8(v80)
	v86 = F__Z14os_file_statusPKcPbP14os_file_type_t(m, v14, v11+int32(767), v11+int32(760))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L13
	} else {
		goto L28
	}
L17:
	;
	if v48 == int32(0) {
		v246 = int32(11)
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v54 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v69 = F_strlen(m, l1)
	mBase = m.M
	v71 = v69 + int32(1)
	v72 = F___wrap_malloc(m, v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L13
	} else {
		goto L23
	}
L20:
	;
	F_dlfree(m, v56)
	mBase = m.M
	goto L19
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v60 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v64 = F_malloc_usable_size(m, v56)
	mBase = m.M
	v67 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v64))
	goto L20
L23:
	;
	if v71 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryCopy(m, v72, l1, v71)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v72
	v78 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v246 = int32(0)
	goto L1
L27:
	;
	if l3 != 0 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	if v86 == int32(0) {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 767, 1))))
	if v90&int32(1) != 0 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v14
	F__Z15sql_print_errorPKcz(m, int32(8831590), v11+int32(32))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L13
	} else {
		goto L31
	}
L31:
	;
	v246 = int32(41)
	goto L1
L32:
	;
	v168 = v11 + int32(40)
	v169 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4))) = v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 160, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4))) = v169
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4))) = v11 + int32(72)
	v184 = v11 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 176, 4))) = v184
	v187 = v11 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 164, 4))) = v187
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v184
	goto L51
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 8))) = int64(0)
	v103 = int32(11)
	v108 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, l1, v11+int32(40), int32(0), int32(1))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L13
	} else {
		goto L34
	}
L34:
	;
	if v108 == int32(0) {
		v246 = v103
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 767, 1))) = uint8(v112)
	v118 = F__Z14os_file_statusPKcPbP14os_file_type_t(m, v108, v11+int32(767), v11+int32(760))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 767, 1))))
	if v108 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v118 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	F_dlfree(m, v108)
	mBase = m.M
	goto L37
L39:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v124 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v128 = F_malloc_usable_size(m, v108)
	mBase = m.M
	v131 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v128))
	goto L38
L41:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 767, 1))) = uint8(v144)
	v150 = F__Z14os_file_statusPKcPbP14os_file_type_t(m, l1, v11+int32(767), v11+int32(760))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L13
	} else {
		goto L45
	}
L42:
	;
	if v120&int32(1) != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	F__Z15sql_print_errorPKcz(m, int32(8831665), v11+int32(16))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L13
	} else {
		goto L44
	}
L44:
	;
	v246 = v103
	goto L1
L45:
	;
	if v150 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 767, 1))))
	if v152&int32(1) == int32(0) {
		goto L32
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v14
	F__Z15sql_print_errorPKcz(m, int32(8832974), v11)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L13
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v246 = int32(39)
	goto L1
L51:
	;
	v191 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 688, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 160, 4))) = v191
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 2))) = uint16(v191)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v191
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 712, 4))) = v191
	v208 = v11 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 176, 4))) = v208
	v211 = v11 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 164, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v208
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))))
	v217 = v215 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 6, 1))) = uint8(v217)
	goto L52
L52:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v221 = F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m, v168, int32(160), v220, v14, l1)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L13
	} else {
		goto L53
	}
L53:
	;
	v223 = F__ZN5mtr_t11commit_fileER11fil_space_tPKc(m, v168, l0, l1)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L13
	} else {
		goto L54
	}
L54:
	;
	goto L12
L55:
	;
	return int32(0)
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	if v223 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v242 = int32(0)
	goto L60
L59:
	;
	v242 = int32(11)
	goto L60
L60:
	;
	v246 = v242
	goto L1
}
