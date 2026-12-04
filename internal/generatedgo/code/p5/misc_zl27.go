package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL27delete_table_check_foreignsRK12dict_table_t16enum_sql_command(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v7 = l0 + int32(196)
	if v5 == v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l1 == int32(37) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v79 = F___pthread_mutex_lock(m, int32(27619004))
	mBase = m.M
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	F_rewind(m, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L12
	} else {
		goto L41
	}
L4:
	;
	v13 = v5
	goto L7
L5:
	;
	goto L6
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4)))
	if v45 != l0 {
		v73 = v44
		goto L3
	} else {
		goto L26
	}
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	if l0 != v16 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v20 = F__Z24dict_tables_have_same_dbPKcS0_(m, v18, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v26 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	return int32(0)
L13:
	;
	if v20 == int32(0) {
		v73 = v15
		goto L3
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	if v41 != v7 {
		v13 = v41
		goto L7
	} else {
		goto L25
	}
L16:
	;
	v28 = v26
	goto L19
L17:
	;
	goto L18
L18:
	;
	v34 = v13
	goto L22
L19:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v31 != 0 {
		v28 = v31
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v41 = v28
	goto L15
L22:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v34 != v37 {
		v34 = v36
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v41 = v36
	goto L15
L24:
	;
	goto L23
L25:
	;
	goto L1
L26:
	;
	v49 = v5
	goto L27
L27:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v51 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v73 = v69
	goto L3
L29:
	;
	if v66 == v7 {
		goto L1
	} else {
		goto L39
	}
L30:
	;
	v53 = v51
	goto L33
L31:
	;
	goto L32
L32:
	;
	v59 = v49
	goto L36
L33:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v56 != 0 {
		v53 = v56
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v66 = v53
	goto L29
L36:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	if v59 != v62 {
		v59 = v61
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v66 = v61
	goto L29
L38:
	;
	goto L37
L39:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4)))
	if v70 == l0 {
		v49 = v66
		goto L27
	} else {
		goto L40
	}
L40:
	;
	goto L28
L41:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	F__Z18ut_print_timestampP8_IO_FILE(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L12
	} else {
		goto L42
	}
L42:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	v91 = F_fputs(m, int32(8924313), v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L12
	} else {
		goto L43
	}
L43:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v94, int32(0), v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L12
	} else {
		goto L44
	}
L44:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	v102 = F_fputs(m, int32(8917164), v101)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L12
	} else {
		goto L45
	}
L45:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 12, 4)))
	F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m, v105, int32(0), v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L12
	} else {
		goto L46
	}
L46:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
	F_fputc(m, int32(10), v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L12
	} else {
		goto L47
	}
L47:
	;
	v116 = F___pthread_mutex_unlock(m, int32(27619004))
	mBase = m.M
	return int32(1)
}
func F__ZL27fix_proxy_protocol_networksP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27536532, 0, 4)))
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v14 = F__ZL14parse_networksPKcPP6subnetPm(m, v5, v8+int32(12), v8+int32(8))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v14 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v20 = int32(27752116)
	v23 = F___pthread_rwlock_trywrlock(m, v20)
	mBase = m.M
	if v23 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	m.G0 = v8 + int32(16)
	return base.B2i32(v14 != int32(0))
L6:
	;
	v89 = int32(27752152)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752152, 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752152, 0, 4))) = v92
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752112, 0, 4))) = v95
	v97 = int32(27752116)
	goto L32
L7:
	;
	goto L6
L8:
	;
	v28 = int32(-100)
	goto L9
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 0, 4)))
	if v30 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v43 = F___pthread_rwlock_trywrlock(m, v20)
	mBase = m.M
	if v43 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 4, 4)))
	if v33 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v34 = base.AtomicFence(m)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 0, 4)))
	if v35 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 4, 4)))
	if v38 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v39 = base.AtomicFence(m)
	v41 = v28 + int32(2)
	if v41 != 0 {
		v28 = v41
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 0, 4)))
	if v49 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v83 = F___pthread_rwlock_trywrlock(m, v20)
	mBase = m.M
	if v83 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 4, 4)))
	v59 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v55, v55+int32(1))
	if v55 != v59 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v62 = v49 | int32(-2147483648)
	v64 = base.AtomicRmwCmpxchg32(m, v20, int32(0), v49, v62)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 8, 4)))
	v66 = F___timedwait(m, v20, v62)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 4, 4)))
	v74 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v70, v70-int32(1))
	if v70 != v74 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v66 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v66 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	F_my_free(m, v90)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L1
	} else {
		goto L44
	}
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752116, 0, 4)))
	v109 = int32(1)
	v113 = v108 & int32(2147483647)
	if v113 != v109 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v120 != 0 {
		goto L41
	} else {
		goto L42
	}
L34:
	;
	v116 = v108 - v109
	goto L36
L35:
	;
	v116 = int32(0)
	goto L36
L36:
	;
	if v113 != int32(2147483647) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v120 = v116
	goto L39
L38:
	;
	v120 = int32(0)
	goto L39
L39:
	;
	v122 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v108, v120)
	if v122 != v108 {
		goto L32
	} else {
		goto L40
	}
L40:
	;
	goto L33
L41:
	;
	goto L31
L42:
	;
	v124 = int32(0)
	if base.B2i32(v107 == v124)&base.B2i32(v124 <= v108) != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	F___wasilibc_futex_wake_wasix(m, v97, v113)
	mBase = m.M
	goto L41
L44:
	;
	goto L5
}
func F__ZL27get_partition_id_hash_nosubP14partition_infoPjPx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v6 = F__ZL16get_part_id_hashjP4ItemPjPx(m, v4, v5, l1, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZL27heap_update_optimizer_costsP15OPTIMIZER_COSTS(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v5 int64
	_ = v5
	v2, v2__h = 0x0, 0x0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(4530849790900670080)
	v5 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = int64(4522621427938116364)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v5
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v5
	base.Simd_p_v128_store(m, l0, int32(0), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(32), v2, v2__h)
	return
}
func F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v419 int64
	_ = v419
	v12 = m.G0
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v14 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 8)))
	if v15 == v16 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(24))), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(36))), 0, 4)))
	v39 = v37 + int32(136)
	if base.Ui32(v34) < base.Ui32(v39) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	if v18 == (v19-v20)>>(uint(int32(2))%32) {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F__Z24que_graph_free_recursivePv(m, v25)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	return
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(0)
	goto L4
L11:
	;
	v42 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v30, int32(136))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	v49 = v37
	v50 = v31
	v51 = v39
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 4))) = v51
	v55 = v49 + v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 104, 8))) = int64(0)
	v58 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 56, 4))) = v58
	v60, v60__h = 0x0, 0x0
	v62, v62__h = base.Simd_p_i32x4_replace_lane(v60, v60__h, v58, v13)
	base.Simd_p_v128_store(m, v55, int32(40), v62, v62__h)
	base.Simd_p_v128_store(m, v55, int32(60), v60, v60__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 76, 4))) = int32(0)
	v70 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v70
	base.Simd_p_v128_store(m, v55, int32(4), v60, v60__h)
	base.Simd_p_v128_store(m, v55, int32(20), v60, v60__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 36, 4))) = v70
	goto L15
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4)))
	v49 = v46
	v50 = v42
	v51 = v46 + int32(136)
	goto L13
L15:
	;
	v80 = int32(0)
	v83 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v80, int32(128), v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	if v83 != 0 {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v85 = int32(m.ExcTag)
	v86 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 64, 4)))
	if v89 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 68, 4))) = v89
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 72, 4)))
	if v89 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	{
		m.ExcTag = uint32(v85)
		m.ExcVals[0] = uint64(v86)
		m.ExcPending = 1
	}
	goto L9
L22:
	;
	goto L21
L23:
	;
	F_dlfree(m, v89)
	mBase = m.M
	goto L22
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v95 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v99 = F_malloc_usable_size(m, v89)
	mBase = m.M
	v102 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v99))
	goto L23
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4))) = v83
	goto L28
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 128, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v55
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v115 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(24))), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(36))), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 36, 4)))
	v133 = v126 + int32(base.Ui32(v128)>>(uint(int32(12))%32))&int32(8)
	v137 = (v133 + int32(7)) & int32(-8)
	v138 = v125 + v137
	if base.Ui32(v122) < base.Ui32(v138) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(24))), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(44))), 0, 4)))
	v175 = int32(20)
	v177 = int32(1023)
	v178 = int32(base.Ui32(v174)>>(uint(v175)%32)) & v177
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(40))), 0, 4)))
	v185 = int32(base.Ui32(v181)>>(uint(int32(10))%32)) & v177
	v188 = (v178 + v185) * v175
	v192 = (v188 + v175) & int32(131064)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+int32(36))), 0, 4)))
	v196 = v192 + v195
	if base.Ui32(v171) < base.Ui32(v196) {
		goto L38
	} else {
		goto L39
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v159
	goto L31
L33:
	;
	v141 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v118, v133)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L9
	} else {
		goto L36
	}
L34:
	;
	v149 = v119
	v150 = v125
	v151 = v138
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(36))), 0, 4))) = v151
	v159 = v149 + v150
	goto L32
L36:
	;
	if v141 == int32(0) {
		v159 = int32(0)
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(36))), 0, 4)))
	v149 = v141
	v150 = v147
	v151 = v147 + v137
	goto L35
L38:
	;
	v200 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v167, v188+int32(16))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L9
	} else {
		goto L41
	}
L39:
	;
	v206 = v168
	v207 = v195
	v208 = v196
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(36))), 0, 4))) = v208
	v212 = v206 + v207
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 6, 2))) = uint16(v178)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2, 2))) = uint16(v185)
	v215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v215)
	v218 = v212 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4))) = v218
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 2))) = uint16(v185)
	if v178 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(36))), 0, 4)))
	v206 = v200
	v207 = v204
	v208 = v204 + v192
	goto L40
L42:
	;
	v225 = v218 + v185*int32(20)
	goto L44
L43:
	;
	v225 = v215
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4))) = v225
	v227 = int32(0)
	v235 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2, 2))))
	if v235 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t(m, v55, v212)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L9
	} else {
		goto L61
	}
L46:
	;
	v240 = v227
	v242 = v227
	goto L49
L47:
	;
	goto L48
L48:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
	v319 = int32(base.Ui32(v315)>>(uint(int32(10))%32)) & int32(1023)
	v320 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 6, 2))))
	if base.Ui32(v319) < base.Ui32(v320) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	v247 = v246 + v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(0)
	v250 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v250)), 0, 4))) = int32(-1)
	v254 = int32(4)
	v255 = v247 + v254
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v258 = v256 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v258)
	v261 = v247 + int32(16)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
	v263 = v262 + v240
	v265 = v263 + v254
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v270 = v266 | v267&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v270
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(12))), 0, 4))) = v274
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(5))), 0, 2))))
	v283 = v270&int32(-16776961) | v280<<(uint(v250)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v283
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	v290 = v283&int32(-117440513) | v287&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v290
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4))) = v290&int32(-939524097) | v294&int32(939524096)
	v302 = v242 + int32(1)
	v303 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2, 2))))
	if base.Ui32(v302) < base.Ui32(v303) {
		v240 = v240 + int32(20)
		v242 = v302
		goto L49
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	goto L50
L52:
	;
	v322 = v319
	goto L54
L53:
	;
	v322 = v320
	goto L54
L54:
	;
	if v322 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v325 = int32(0)
	v331 = v325
	v332 = v325
	goto L58
L56:
	;
	goto L57
L57:
	;
	goto L45
L58:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 12, 4)))
	v338 = v337 + v332
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))) = int32(0)
	v341 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v341)), 0, 4))) = int32(-1)
	v345 = int32(4)
	v346 = v338 + v345
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v349 = v347 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))) = uint8(v349)
	v352 = v338 + int32(16)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	v354 = v353 + v331
	v356 = v354 + v345
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v361 = v357 | v358&int32(-256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v361
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+int32(12))), 0, 4))) = v365
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354+int32(5))), 0, 2))))
	v374 = v361&int32(-16776961) | v371<<(uint(v341)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v374
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v381 = v374&int32(-117440513) | v378&int32(117440512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v381
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v381&int32(-939524097) | v385&int32(939524096)
	v393 = v332 + int32(20)
	if v322*int32(20) != v393 {
		v331 = v331 + int32(32)
		v332 = v393
		goto L58
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	goto L59
L61:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v409 = F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m, v55, v407, v408, l0)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L9
	} else {
		goto L62
	}
L62:
	;
	v411 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 44, 4))) = v411
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(4))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v415
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 44, 4))) = v411
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v419
	goto L1
}
func F__ZL27tc_remove_all_unused_tablesP11TDC_elementP8I_P_ListI5TABLE11TABLE_share21I_P_List_null_counter21I_P_List_no_push_backIS2_EE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751904, 0, 4)))
	if v12 != 0 {
		v19 = int32(0)
		for {
			v26 = v19 << (uint(int32(6)) % 32)
			v27 = int32(27751908)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
			v30 = F___pthread_mutex_lock(m, v26+v28)
			mBase = m.M
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751908, 0, 4)))
			v35 = l0 + int32(568) + v19*int32(68)
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			if v36 != 0 {
				v37 = v26 + v32
				v38 = v36
				for {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
					if v49 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v48
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v49
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 36, 4))) = v52 - int32(1)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
					if v57 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 28, 4))) = v56
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = v56
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v57
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4)))
					if v62 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 20, 4))) = v61
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = v62
					v66 = v38 + int32(8)
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v67
					if v67 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 12, 4))) = v66
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = l1
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					if v72 != 0 {
						v38 = v72
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v84 = F___pthread_mutex_unlock(m, v26+v32)
			mBase = m.M
			v86 = v19 + int32(1)
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751904, 0, 4)))
			if base.Ui32(v86) < base.Ui32(v88) {
				v19 = v86
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
func F__ZL27xa_recover_callback_verbosePvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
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
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v240 int64
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int64
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v287 int32
	_ = v287
	var v288 int64
	_ = v288
	var v295 int32
	_ = v295
	var v297 int64
	_ = v297
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v388 int64
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int64
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(288)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = v14 + v15
	if v16 <= v3 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v379 == int32(2) {
		goto L65
	} else {
		goto L66
	}
L2:
	;
	v228 = int32(1)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v230 == v228 {
		v378 = v221 + v228
		goto L1
	} else {
		goto L38
	}
L3:
	;
	v121 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))) = uint8(v121)
	if int32(0) < v115 {
		goto L26
	} else {
		goto L27
	}
L4:
	;
	v83 = v41
	v84 = int32(0)
	goto L23
L5:
	;
	v54 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))) = uint8(v54)
	v57 = l0 + int32(24)
	v59 = v12 | int32(1)
	if v15 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	v20 = l0 + int32(24)
	v23 = v3
	goto L7
L7:
	;
	v31 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v20)), 0, 1))))
	if v31 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v38 = int32(10072)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 2))) = uint16(v38)
	v41 = v12 | int32(2)
	if int32(0) < v15 {
		goto L4
	} else {
		goto L13
	}
L9:
	;
	goto L8
L10:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 17029984, 1))))
	if v34 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v36 = v23 + int32(1)
	if v36 != v16 {
		v23 = v36
		goto L7
	} else {
		goto L12
	}
L12:
	;
	goto L5
L13:
	;
	v113 = v41
	v114 = int32(0)
	v115 = v14
	v120 = v12
	goto L3
L14:
	;
	base.MemoryCopy(m, v59, v57, v15)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v61 = v59 + v15
	v62 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))) = uint8(v62)
	if int32(0) < v14 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v71 = int32(10028)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 1, 2))) = uint16(v71)
	v74 = v61 + int32(3)
	if v14 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v66 != int32(1) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v378 = v61 + int32(1)
	goto L1
L20:
	;
	base.MemoryCopy(m, v74, v57+v15, v14)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v77 = v74 + v14
	v78 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v78)
	v221 = v77
	goto L2
L23:
	;
	v90 = int32(1)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v20)), 0, 1))))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93&int32(15))), 9692560, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v90)), 0, 1))) = uint8(v96)
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v93)>>(uint(int32(4))%32)))), 9692560, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v100)
	v103 = v83 + int32(2)
	v105 = v84 + v90
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v105 < v106 {
		v83 = v103
		v84 = v105
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v113 = v103
	v114 = v105
	v115 = v108
	v120 = v103 - int32(2)
	goto L3
L25:
	;
	goto L24
L26:
	;
	v130 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 5, 1))) = uint8(v130)
	v132 = int32(22572)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 3, 2))) = uint16(v132)
	v135 = v120 + int32(6)
	if v16 <= v114 {
		v210 = v135
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v125 != int32(1) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v378 = v120 + int32(3)
	goto L1
L29:
	;
	v217 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v217)
	v221 = v210
	goto L2
L30:
	;
	v137 = int32(1)
	v138 = v114 + v137
	if (v16-v114)&v137 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v20)), 0, 1))))
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v143)>>(uint(int32(4))%32)))), 9692560, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 6, 1))) = uint8(v146)
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143&int32(15)+int32(9692560))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 7, 1))) = uint8(v152)
	v156 = v120 + int32(8)
	v157 = v138
	goto L33
L32:
	;
	v156 = v135
	v157 = v114
	goto L33
L33:
	;
	if v138 == v16 {
		v210 = v156
		goto L29
	} else {
		goto L34
	}
L34:
	;
	v165 = v156
	v166 = l0 + v157 + int32(25)
	v167 = v16 - v157
	goto L35
L35:
	;
	v172 = int32(2)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	v175 = int32(4)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v174)>>(uint(v175)%32)))), 9692560, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v172)), 0, 1))) = uint8(v177)
	v179 = int32(1)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166-v179)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v181)>>(uint(v175)%32)))), 9692560, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v184)
	v188 = int32(15)
	v190 = int32(9692560)
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174&v188+v190)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(3))), 0, 1))) = uint8(v192)
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181&v188+v190)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v179)), 0, 1))) = uint8(v200)
	v203 = v165 + v175
	v207 = v167 - v172
	if v207 != 0 {
		v165 = v203
		v166 = v166 + v172
		v167 = v207
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v210 = v203
	goto L29
L37:
	;
	goto L36
L38:
	;
	v233 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 1, 1))) = uint8(v233)
	v237 = v221 + int32(2)
	v240 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v241 = int32(0)
	v246 = m.G0
	v248 = v246 - int32(80)
	goto L47
L39:
	;
	v378 = v365 + v361 + v237
	goto L1
L40:
	;
	if v365 != 0 {
		goto L61
	} else {
		goto L62
	}
L41:
	;
	v352 = v276 - v345
	if base.Ui32(v273) < base.Ui32(v352) {
		goto L58
	} else {
		goto L59
	}
L42:
	;
	v323 = v312
	v325 = base.I32_wrap_i64(v313)
	goto L55
L43:
	;
	v287 = v276
	v288 = v274
	goto L51
L44:
	;
	v279 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 63, 1))) = uint8(v279)
	v356 = v237
	v358 = v248 + int32(63)
	v361 = v241
	v365 = int32(1)
	goto L40
L45:
	;
	if base.Ui64(int64(2147483648)) <= base.Ui64(v274) {
		goto L43
	} else {
		goto L50
	}
L46:
	;
	v266 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 64, 1))) = uint8(v266)
	if v240 == int64(0) {
		goto L44
	} else {
		goto L49
	}
L47:
	;
	if int64(0) <= v240 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v253 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))) = uint8(v253)
	v255 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 64, 1))) = uint8(v255)
	v272 = v221 + int32(3)
	v273 = int32(20)
	v274 = int64(0) - v240
	v275 = int32(1)
	v276 = v248 - int32(-64)
	goto L45
L49:
	;
	v272 = v237
	v273 = int32(21)
	v274 = v240
	v275 = v241
	v276 = v248 - int32(-64)
	goto L45
L50:
	;
	v312 = v276
	v313 = v274
	goto L42
L51:
	;
	v295 = v287 - int32(1)
	v297 = base.I64_div_u_s(v288, int64(10))
	v303 = base.I32_wrap_i64(v288+v297*int64(246)) + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 1))) = uint8(v303)
	if base.Ui64(int64(21474836479)) < base.Ui64(v288) {
		v287 = v295
		v288 = v297
		goto L51
	} else {
		goto L53
	}
L52:
	;
	if base.Ui64(v288) < base.Ui64(int64(10)) {
		v345 = v295
		goto L41
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	v312 = v295
	v313 = v297
	goto L42
L55:
	;
	v331 = v323 - int32(1)
	v333 = base.I32_div_u_s(v325, int32(10))
	v338 = v333*int32(246) + v325 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 1))) = uint8(v338)
	if base.Ui32(int32(9)) < base.Ui32(v325) {
		v323 = v331
		v325 = v333
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v345 = v331
	goto L41
L57:
	;
	goto L56
L58:
	;
	v354 = v273
	goto L60
L59:
	;
	v354 = v352
	goto L60
L60:
	;
	v356 = v272
	v358 = v345
	v361 = v275
	v365 = v354
	goto L40
L61:
	;
	base.MemoryCopy(m, v356, v358, v365)
	goto L63
L62:
	;
	goto L63
L63:
	;
	goto L39
L64:
	;
	m.G0 = v12 + int32(288)
	return v421
L65:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 56, 4)))
	m.T0[v383].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v421 = int32(0)
	goto L64
L68:
	;
	return int32(0)
L69:
	;
	v388 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 76, 4)))
	v392 = m.T0[v391].(func(*base.Module, int32, int64, int32) int32)(m, l1, v388, int32(0))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v394 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 76, 4)))
	v398 = m.T0[v397].(func(*base.Module, int32, int64, int32) int32)(m, l1, v394, int32(0))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v400 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 76, 4)))
	v404 = m.T0[v403].(func(*base.Module, int32, int64, int32) int32)(m, l1, v400, int32(0))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L68
	} else {
		goto L72
	}
L72:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 2488, 4)))
	goto L73
L73:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 84, 4)))
	v412 = m.T0[v411].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v12, v378-v12, int32(18485088), v409)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L68
	} else {
		goto L74
	}
L74:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 40, 4)))
	v417 = m.T0[v416].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L68
	} else {
		goto L75
	}
L75:
	;
	if v417 != 0 {
		v421 = int32(1)
		goto L64
	} else {
		goto L76
	}
L76:
	;
	goto L67
}
