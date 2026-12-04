package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN30Json_schema_pattern_properties8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(112)
	m.G0 = v13
	base.MemoryCopy(m, v13+int32(8), l1, int32(104))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v20 != int32(1) {
		v160 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(112)
	return v160
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v26 = F_json_scan_next(m, v13+int32(8))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v26 != 0 {
		v160 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4)))
	if v30 < v23 {
		v160 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v37 = int32(0)
	goto L7
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+40))
	if v43 != int32(1) {
		v144 = v37
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v160 = v150
	goto L1
L9:
	;
	v150 = int32(0)
	v153 = F_json_scan_next(m, v13+int32(8))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L3
	} else {
		goto L43
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+8))
	goto L11
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+8))
	v60 = F_json_read_keyname_chr(m, v13+int32(8))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L3
	} else {
		goto L13
	}
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+28))
	F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v64+int32(28), v46, v57-v46, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L15
	}
L13:
	;
	if v60 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v73 = F_json_read_value(m, v13+int32(8))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v73 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v160 = int32(1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	if v77 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v127 = int32(1)
	if v120&v127 != 0 {
		v144 = v127
		goto L9
	} else {
		goto L40
	}
L21:
	;
	v120 = v37
	goto L20
L22:
	;
	goto L23
L23:
	;
	v81 = v77
	v83 = v37
	v89 = v76
	goto L24
L24:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 9, 1))))
	if v90 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v120 = v114
	goto L20
L26:
	;
	v98 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+32))
	v100 = F__ZN21Regexp_processor_pcre4execEP4Itemij(m, v81, v98, int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L3
	} else {
		goto L30
	}
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 124, 4)))
	v93 = F__ZN21Regexp_processor_pcre7compileEP4Itemb(m, v81, v91, int32(0))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L3
	} else {
		goto L28
	}
L28:
	;
	if v93 == int32(0) {
		goto L26
	} else {
		goto L29
	}
L29:
	;
	v160 = int32(1)
	goto L1
L30:
	;
	if v100 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v160 = int32(1)
	goto L1
L32:
	;
	goto L33
L33:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 44, 4)))
	if int32(0) <= v103 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v106 = int32(1)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 128, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4)))
	v112 = m.T0[v111].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v13+int32(8), l2, v109)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L3
	} else {
		goto L37
	}
L35:
	;
	v114 = v83
	goto L36
L36:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	if v116 != 0 {
		v81 = v116
		v83 = v114
		v89 = v115
		goto L24
	} else {
		goto L39
	}
L37:
	;
	if v112 != 0 {
		v160 = v106
		goto L1
	} else {
		goto L38
	}
L38:
	;
	v114 = v106
	goto L36
L39:
	;
	goto L25
L40:
	;
	v133 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 20, 4)))
	v135 = m.T0[v134].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v13+int32(8), l2, v46, v57)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L3
	} else {
		goto L41
	}
L41:
	;
	if v135 == int32(0) {
		v144 = int32(0)
		goto L9
	} else {
		goto L42
	}
L42:
	;
	v160 = int32(1)
	goto L1
L43:
	;
	if v153 != 0 {
		v160 = v150
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v155 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+104))
	if v23 <= v155 {
		v37 = v144
		goto L7
	} else {
		goto L45
	}
L45:
	;
	goto L8
}
func F__ZN30Json_schema_pattern_propertiesD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = int32(16748776)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v10 == int32(18586424) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l0
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = v13
	v18 = v10
	goto L4
L4:
	;
	goto L6
L5:
	;
	goto L1
L6:
	;
	F__ZN21Regexp_processor_pcre7cleanupEv(m, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 4))) = int32(0)
	F__ZN21Regexp_processor_pcreD2Ev(m, v17)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L10
	} else {
		goto L12
	}
L8:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v35 != 0 {
		v17 = v35
		v18 = v34
		goto L4
	} else {
		goto L13
	}
L13:
	;
	goto L5
}
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = l1
	v15 = v10
	goto L1
L1:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	return int32(1)
L3:
	;
	v136 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v15))))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 108, 4)))
	v138 = m.T0[v137].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L7
	} else {
		goto L36
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = v117
	return int32(0)
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27751408, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	if v45 == int32(0) {
		goto L3
	} else {
		goto L18
	}
L6:
	;
	if v35 == int32(0) {
		goto L5
	} else {
		goto L15
	}
L7:
	;
	return int32(0)
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v22 == v28 {
		v35 = v22
		goto L6
	} else {
		goto L10
	}
L10:
	;
	if v22 == int32(18770180) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v35 = v28
	goto L6
L12:
	;
	goto L13
L13:
	;
	if v28 != int32(18770180) {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v35 = v22
	goto L6
L15:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v35, v15, v12)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	if v40 != 0 {
		v117 = v40
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L5
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v44))+4))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v44)))))
	if v49&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v103*int32(12))), 8, 4)))
	if v112 == int32(0) {
		goto L3
	} else {
		goto L35
	}
L20:
	;
	v57 = v48
	v58 = int32(0)
	goto L23
L21:
	;
	goto L22
L22:
	;
	v78 = v48
	v79 = int32(0)
	goto L30
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v15 == v64 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L3
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4)))
	if v68 == v12 {
		v103 = v58
		goto L19
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v73 = v58 + int32(1)
	if v45 != v73 {
		v57 = v57 + int32(12)
		v58 = v73
		goto L23
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	goto L24
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+int32(4))), 0, 4)))
	if base.B2i32(v15 == v85)&base.B2i32(v89 == v12) != 0 {
		v103 = v79
		goto L19
	} else {
		goto L32
	}
L31:
	;
	goto L3
L32:
	;
	if base.B2i32(v12 == v85)&base.B2i32(v15 == v89) != 0 {
		v103 = v79
		goto L19
	} else {
		goto L33
	}
L33:
	;
	v98 = v79 + int32(1)
	if v98 != v45 {
		v78 = v78 + int32(12)
		v79 = v98
		goto L30
	} else {
		goto L34
	}
L34:
	;
	goto L31
L35:
	;
	v117 = v112
	goto L4
L36:
	;
	if v138 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v140 = v138
	goto L39
L38:
	;
	v140 = v15
	goto L39
L39:
	;
	v141 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 108, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	if v143 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v145 = v143
	goto L43
L42:
	;
	v145 = v12
	goto L43
L43:
	;
	if v138|v143 != 0 {
		v12 = v145
		v15 = v140
		goto L1
	} else {
		goto L44
	}
L44:
	;
	goto L2
}
func F__ZN30cmp_item_sort_string_in_static11store_valueEP4Item(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32) int32)(m, l1, l0+int32(16))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v7
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+8)) = uint8(v10)
		return
	}
}
func F__ZN31Item_func_regexp_replace_oracleD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16544520)
	F__ZN21Regexp_processor_pcreD2Ev(m, l0+int32(128))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0)))) = int32(16260496)
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v12 == int32(1) {
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+48)) = uint8(v15)
			v17 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+32))
			F_my_free(m, v17)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN31Lock_tables_prelocking_strategy12handle_tableEP3THDP17Query_tables_listP10TABLE_LISTPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 732, 1))))
	if v10 == int32(0) {
		v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 733, 1))))
		if v36 == int32(0) {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if v48 == int32(0) {
				return int32(0)
			} else {
				v56 = v48
				for {
					v61 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 656, 4))) = v61
					v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v56))+4))
					if v64 != 0 {
						v56 = v64
						continue
					} else {
						break
					}
					break
				}
				v65 = v61
				return v65
			}
		} else {
			v39 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v36)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				if v39 == int32(0) {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
					if v48 == int32(0) {
						return int32(0)
					} else {
						v56 = v48
						for {
							v61 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 656, 4))) = v61
							v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v56))+4))
							if v64 != 0 {
								v56 = v64
								continue
							} else {
								break
							}
							break
						}
						v65 = v61
						return v65
					}
				} else {
					return int32(1)
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+556))
		if v13 < int32(7) {
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 733, 1))))
			if v36 == int32(0) {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				if v48 == int32(0) {
					return int32(0)
				} else {
					v56 = v48
					for {
						v61 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 656, 4))) = v61
						v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v56))+4))
						if v64 != 0 {
							v56 = v64
							continue
						} else {
							break
						}
						break
					}
					v65 = v61
					return v65
				}
			} else {
				v39 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v36)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					if v39 == int32(0) {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
						if v48 == int32(0) {
							return int32(0)
						} else {
							v56 = v48
							for {
								v61 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 656, 4))) = v61
								v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v56))+4))
								if v64 != 0 {
									v56 = v64
									continue
								} else {
									break
								}
								break
							}
							v65 = v61
							return v65
						}
					} else {
						return int32(1)
					}
				}
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+148))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 140, 4)))
			if v17 != 0 {
				v18 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v18)
				v21 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v16))+140))
				v22 = F__ZN19Table_triggers_list36add_tables_and_routines_for_triggersEP3THDP17Query_tables_listP10TABLE_LIST(m, l1, l2, l3)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					if v22 != 0 {
						v65 = v18
						return v65
					} else {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l3))+732)))
						v29 = v26
						v30 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 == int32(0) {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
								if v48 == int32(0) {
									return int32(0)
								} else {
									v56 = v48
									for {
										v61 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 656, 4))) = v61
										v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v56))+4))
										if v64 != 0 {
											v56 = v64
											continue
										} else {
											break
										}
										break
									}
									v65 = v61
									return v65
								}
							} else {
								return int32(1)
							}
						}
					}
				}
			} else {
				v29 = v10
				v30 = F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m, l1, l2, l3, l4, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 == int32(0) {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
						if v48 == int32(0) {
							return int32(0)
						} else {
							v56 = v48
							for {
								v61 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 656, 4))) = v61
								v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v56))+4))
								if v64 != 0 {
									v56 = v64
									continue
								} else {
									break
								}
								break
							}
							v65 = v61
							return v65
						}
					} else {
						return int32(1)
					}
				}
			}
		}
	}
}
func F__ZN31Write_rows_compressed_log_event5writeEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN14Rows_log_event16write_compressedEP16Log_event_writer(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZN38Sql_cmd_alter_table_optimize_partition7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4280, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v4))+uint64(_consts[1065]))) = v5 | int32(64)
	v9 = F__ZN22Sql_cmd_optimize_table7executeEP3THD(m, l0, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}
func F__ZN3LEX10add_periodE16Lex_ident_column16Lex_ident_sys_stS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v74 int64
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = F__Z17check_column_nameRK11Lex_cstring(m, l1)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v20
			F_my_error(m, int32(1166), int32(0), v14)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v194 = int32(1)
				m.G0 = v14 + int32(48)
				return v194
			}
		} else {
			v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			v29 = base.I32_wrap_i64(v28)
			v30 = int64(32)
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
			v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v29, base.I32_wrap_i64(int64(base.Ui64(v28)>>(uint(v30)%64))), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(v30)%64))), int32(0))
			mBase = m.M
			v43 = m.ExcPending
			if v43 != 0 {
				return int32(0)
			} else {
				if v42 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v29
					F_my_error(m, int32(1110), int32(0), v14+int32(16))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v194 = int32(1)
						m.G0 = v14 + int32(48)
						return v194
					}
				} else {
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4059, 1))))
					if v54&int32(1) == int32(0) {
						v91 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3484))
						if v91 != 0 {
							v93 = int32(0)
							F_my_error(m, int32(4154), v93, v93)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								v194 = int32(1)
								m.G0 = v14 + int32(48)
								return v194
							}
						} else {
							*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3492)) = v33
							*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3484)) = v28
							v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3476)) = v100
							v102 = m.G1
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(372))), 0, 4)))
							v107 = F_thd_alloc(m, v105, int32(28))
							mBase = m.M
							v108 = m.ExcPending
							if v108 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v114 = m.ExcPending
								if v114 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v107 != 0 {
									v115 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 1))) = uint8(v115)
									v117 = int32(256)
									*(*uint16)(unsafe.Add(mBase, uint64(uint32(v107))+8)) = uint16(v117)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v107))+4)) = int32(127)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v107)))) = int32(18769668)
									v123, v123__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v107, int32(12), v123, v123__h)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504)) = v107
								v127 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
								v128 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v128
								*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+32)) = v128
								v136 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, v127, v14+int32(40), v14+int32(32), l2)
								mBase = m.M
								v137 = m.ExcPending
								if v137 != 0 {
									return int32(0)
								} else {
									v138 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
									v139 = int64(0)
									*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+40)) = v139
									*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+32)) = v139
									v148 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, v138, v14+int32(40), v14+int32(32), l3)
									mBase = m.M
									v149 = m.ExcPending
									if v149 != 0 {
										return int32(0)
									} else {
										v150 = F__ZNK10Lt_creator6createEP3THDP4ItemS3_(m, int32(18547144), v127, v136, v148)
										mBase = m.M
										v151 = m.ExcPending
										if v151 != 0 {
											return int32(0)
										} else {
											v152 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v150
											v154 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504))
											v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v156
											v158 = int32(0)
											*(*uint8)(unsafe.Add(mBase, uint64(uint32(v154))+11)) = uint8(v158)
											v160 = m.G1
											v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(372))), 0, 4)))
											v165 = F_thd_alloc(m, v163, int32(8))
											mBase = m.M
											v166 = m.ExcPending
											if v166 != 0 {
												m.ExcPending = 0
												m.G0 = v14
												F__ZSt9terminatev(m)
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v165 == int32(0) {
													v175 = int32(0)
													v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v175
													v194 = v175
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4))) = v154
													*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(18586424)
													v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v165
													v184 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1848])))
													v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1848]))) = v185
													v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4268, 4)))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1849]))) = v187 + int32(1)
													v194 = int32(0)
												}
												m.G0 = v14 + int32(48)
												return v194
											}
										}
									}
								}
							}
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3480))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						if v61 != 0 {
							v62 = v59
						} else {
							v62 = int32(0)
						}
						if v62 == int32(0) {
							if v59 != v61 {
								v91 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3484))
								if v91 != 0 {
									v93 = int32(0)
									F_my_error(m, int32(4154), v93, v93)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										v194 = int32(1)
										m.G0 = v14 + int32(48)
										return v194
									}
								} else {
									*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3492)) = v33
									*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3484)) = v28
									v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3476)) = v100
									v102 = m.G1
									v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(372))), 0, 4)))
									v107 = F_thd_alloc(m, v105, int32(28))
									mBase = m.M
									v108 = m.ExcPending
									if v108 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v114 = m.ExcPending
										if v114 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v107 != 0 {
											v115 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 1))) = uint8(v115)
											v117 = int32(256)
											*(*uint16)(unsafe.Add(mBase, uint64(uint32(v107))+8)) = uint16(v117)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v107))+4)) = int32(127)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v107)))) = int32(18769668)
											v123, v123__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v107, int32(12), v123, v123__h)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504)) = v107
										v127 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
										v128 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v128
										*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+32)) = v128
										v136 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, v127, v14+int32(40), v14+int32(32), l2)
										mBase = m.M
										v137 = m.ExcPending
										if v137 != 0 {
											return int32(0)
										} else {
											v138 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
											v139 = int64(0)
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+40)) = v139
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+32)) = v139
											v148 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, v138, v14+int32(40), v14+int32(32), l3)
											mBase = m.M
											v149 = m.ExcPending
											if v149 != 0 {
												return int32(0)
											} else {
												v150 = F__ZNK10Lt_creator6createEP3THDP4ItemS3_(m, int32(18547144), v127, v136, v148)
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													return int32(0)
												} else {
													v152 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v150
													v154 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504))
													v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v156
													v158 = int32(0)
													*(*uint8)(unsafe.Add(mBase, uint64(uint32(v154))+11)) = uint8(v158)
													v160 = m.G1
													v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(372))), 0, 4)))
													v165 = F_thd_alloc(m, v163, int32(8))
													mBase = m.M
													v166 = m.ExcPending
													if v166 != 0 {
														m.ExcPending = 0
														m.G0 = v14
														F__ZSt9terminatev(m)
														mBase = m.M
														v172 = m.ExcPending
														if v172 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v165 == int32(0) {
															v175 = int32(0)
															v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v175
															v194 = v175
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4))) = v154
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(18586424)
															v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v165
															v184 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1848])))
															v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1848]))) = v185
															v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4268, 4)))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1849]))) = v187 + int32(1)
															v194 = int32(0)
														}
														m.G0 = v14 + int32(48)
														return v194
													}
												}
											}
										}
									}
								}
							} else {
								v194 = int32(0)
								m.G0 = v14 + int32(48)
								return v194
							}
						} else {
							v67 = int32(0)
							v69 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3476))
							v71 = int64(32)
							v74 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))))
							v81 = *(*int32)(unsafe.Add(mBase, _consts[672]))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
							v83 = m.T0[v82].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v69), base.I32_wrap_i64(int64(base.Ui64(v69)>>(uint(v71)%64))), base.I32_wrap_i64(v74), base.I32_wrap_i64(int64(base.Ui64(v74)>>(uint(v71)%64))), v67)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								if v83 == int32(0) {
									v194 = v67
									m.G0 = v14 + int32(48)
									return v194
								} else {
									v91 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3484))
									if v91 != 0 {
										v93 = int32(0)
										F_my_error(m, int32(4154), v93, v93)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											v194 = int32(1)
											m.G0 = v14 + int32(48)
											return v194
										}
									} else {
										*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3492)) = v33
										*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3484)) = v28
										v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3476)) = v100
										v102 = m.G1
										v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(372))), 0, 4)))
										v107 = F_thd_alloc(m, v105, int32(28))
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											m.ExcPending = 0
											m.G0 = v14
											F__ZSt9terminatev(m)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v107 != 0 {
												v115 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 10, 1))) = uint8(v115)
												v117 = int32(256)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v107))+8)) = uint16(v117)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v107))+4)) = int32(127)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v107)))) = int32(18769668)
												v123, v123__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v107, int32(12), v123, v123__h)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504)) = v107
											v127 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
											v128 = int64(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v128
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+32)) = v128
											v136 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, v127, v14+int32(40), v14+int32(32), l2)
											mBase = m.M
											v137 = m.ExcPending
											if v137 != 0 {
												return int32(0)
											} else {
												v138 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
												v139 = int64(0)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+40)) = v139
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+32)) = v139
												v148 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, v138, v14+int32(40), v14+int32(32), l3)
												mBase = m.M
												v149 = m.ExcPending
												if v149 != 0 {
													return int32(0)
												} else {
													v150 = F__ZNK10Lt_creator6createEP3THDP4ItemS3_(m, int32(18547144), v127, v136, v148)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														v152 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v150
														v154 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3504))
														v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 8))) = v156
														v158 = int32(0)
														*(*uint8)(unsafe.Add(mBase, uint64(uint32(v154))+11)) = uint8(v158)
														v160 = m.G1
														v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(372))), 0, 4)))
														v165 = F_thd_alloc(m, v163, int32(8))
														mBase = m.M
														v166 = m.ExcPending
														if v166 != 0 {
															m.ExcPending = 0
															m.G0 = v14
															F__ZSt9terminatev(m)
															mBase = m.M
															v172 = m.ExcPending
															if v172 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v165 == int32(0) {
																v175 = int32(0)
																v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = v175
																v194 = v175
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4))) = v154
																*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(18586424)
																v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4264, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4))) = v165
																v184 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1848])))
																v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1848]))) = v185
																v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4268, 4)))
																*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1849]))) = v187 + int32(1)
																v194 = int32(0)
															}
															m.G0 = v14 + int32(48)
															return v194
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX10pop_selectEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v5 == int32(0) {
		v8 = int32(0)
		v17 = v8
		v18 = v8
	} else {
		v11 = v5 - int32(1)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060)) = v11
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11<<(uint(int32(2))%32))), 2804, 4)))
		v17 = v11
		v18 = v16
	}
	v19 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792))
	if v19 == int32(18586424) {
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792)) = v22
		v24 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2800))
		v26 = v24 - int32(1)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2800)) = v26
		if v26 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2796)) = l0 + int32(2792)
		}
	}
	if v17 == int32(0) {
		v34 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2104))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2104)) = v34 & int32(-16777217)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320)) = l0 + int32(1608)
		return v18
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v17<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320)) = v47
		return v18
	}
}
func F__ZN3LEX11push_selectEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if base.Ui32(int32(64)) <= base.Ui32(v4) {
		v8 = int32(0)
		F_my_error(m, int32(1473), v8, v8)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	} else {
		v19 = F__ZN3LEX12push_contextEP23Name_resolution_context(m, l0, l1+int32(44))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v19 != 0 {
				v32 = int32(1)
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060))
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060)) = v21 + int32(1)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320)) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v21<<(uint(int32(2))%32))), 2804, 4))) = l1
				v32 = int32(0)
			}
			return v32
		}
	}
}
func F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v10 == int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
		if v22 == int32(0) {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
			v61 = int32(0)
			F_my_error(m, int32(1327), v61, v8)
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return int32(0)
			} else {
				v66 = v61
				m.G0 = v8 + int32(16)
				return v66
			}
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
			if v25 == int32(0) {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
				v61 = int32(0)
				F_my_error(m, int32(1327), v61, v8)
				mBase = m.M
				v65 = m.ExcPending
				if v65 != 0 {
					return int32(0)
				} else {
					v66 = v61
					m.G0 = v8 + int32(16)
					return v66
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2328, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 228, 4)))
				if v29 == int32(0) {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
					v61 = int32(0)
					F_my_error(m, int32(1327), v61, v8)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = v61
						m.G0 = v8 + int32(16)
						return v66
					}
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+224))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					if v33 == int32(0) {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
						v61 = int32(0)
						F_my_error(m, int32(1327), v61, v8)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = v61
							m.G0 = v8 + int32(16)
							return v66
						}
					} else {
						v37 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v33, l2, int32(1))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v37 == int32(0) {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
								v61 = int32(0)
								F_my_error(m, int32(1327), v61, v8)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = v61
									m.G0 = v8 + int32(16)
									return v66
								}
							} else {
								v42 = v37
								v43 = int32(18561508)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v43
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v45
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
								v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 392, 4)))
								v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v47, l1, l2, v8+int32(8), v50, base.B2i32(v51 == int32(0)))
								mBase = m.M
								v57 = m.ExcPending
								if v57 != 0 {
									return int32(0)
								} else {
									v66 = v56
									m.G0 = v8 + int32(16)
									return v66
								}
							}
						}
					}
				}
			}
		}
	} else {
		v14 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v10, l2, int32(0))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			if v14 == int32(0) {
				v22 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
				if v22 == int32(0) {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
					v61 = int32(0)
					F_my_error(m, int32(1327), v61, v8)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = v61
						m.G0 = v8 + int32(16)
						return v66
					}
				} else {
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 4)))
					if v25 == int32(0) {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
						v61 = int32(0)
						F_my_error(m, int32(1327), v61, v8)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = v61
							m.G0 = v8 + int32(16)
							return v66
						}
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2328, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 228, 4)))
						if v29 == int32(0) {
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
							v61 = int32(0)
							F_my_error(m, int32(1327), v61, v8)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = v61
								m.G0 = v8 + int32(16)
								return v66
							}
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v28))+224))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							if v33 == int32(0) {
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
								v61 = int32(0)
								F_my_error(m, int32(1327), v61, v8)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = v61
									m.G0 = v8 + int32(16)
									return v66
								}
							} else {
								v37 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v33, l2, int32(1))
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return int32(0)
								} else {
									if v37 == int32(0) {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v59
										v61 = int32(0)
										F_my_error(m, int32(1327), v61, v8)
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											return int32(0)
										} else {
											v66 = v61
											m.G0 = v8 + int32(16)
											return v66
										}
									} else {
										v42 = v37
										v43 = int32(18561508)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v43
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v45
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
										v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 392, 4)))
										v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v47, l1, l2, v8+int32(8), v50, base.B2i32(v51 == int32(0)))
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return int32(0)
										} else {
											v66 = v56
											m.G0 = v8 + int32(16)
											return v66
										}
									}
								}
							}
						}
					}
				}
			} else {
				v42 = v14
				v43 = int32(18561504)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v43
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 24, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
				v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 392, 4)))
				v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v47, l1, l2, v8+int32(8), v50, base.B2i32(v51 == int32(0)))
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return int32(0)
				} else {
					v66 = v56
					m.G0 = v8 + int32(16)
					return v66
				}
			}
		}
	}
}
func F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v11 == int32(0) {
		v23 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
		if v23 == int32(0) {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
			v62 = int32(0)
			F_my_error(m, int32(1327), v62, v9)
			mBase = m.M
			v66 = m.ExcPending
			if v66 != 0 {
				return int32(0)
			} else {
				v67 = v62
				m.G0 = v9 + int32(16)
				return v67
			}
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
			if v26 == int32(0) {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
				v62 = int32(0)
				F_my_error(m, int32(1327), v62, v9)
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					v67 = v62
					m.G0 = v9 + int32(16)
					return v67
				}
			} else {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2328, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 228, 4)))
				if v30 == int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
					v62 = int32(0)
					F_my_error(m, int32(1327), v62, v9)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v67 = v62
						m.G0 = v9 + int32(16)
						return v67
					}
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v29))+224))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					if v34 == int32(0) {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
						v62 = int32(0)
						F_my_error(m, int32(1327), v62, v9)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v67 = v62
							m.G0 = v9 + int32(16)
							return v67
						}
					} else {
						v38 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v34, l2, int32(1))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if v38 == int32(0) {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
								v62 = int32(0)
								F_my_error(m, int32(1327), v62, v9)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v67 = v62
									m.G0 = v9 + int32(16)
									return v67
								}
							} else {
								v43 = v38
								v44 = int32(18561508)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v44
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v46
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
								v52 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 396, 4)))
								v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v48, l1, l2, v9+int32(8), l3, v51, base.B2i32(v52 == int32(0)))
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return int32(0)
								} else {
									v67 = v57
									m.G0 = v9 + int32(16)
									return v67
								}
							}
						}
					}
				}
			}
		}
	} else {
		v15 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v11, l2, int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v23 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
				if v23 == int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
					v62 = int32(0)
					F_my_error(m, int32(1327), v62, v9)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v67 = v62
						m.G0 = v9 + int32(16)
						return v67
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 72, 4)))
					if v26 == int32(0) {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
						v62 = int32(0)
						F_my_error(m, int32(1327), v62, v9)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v67 = v62
							m.G0 = v9 + int32(16)
							return v67
						}
					} else {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2328, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 228, 4)))
						if v30 == int32(0) {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
							v62 = int32(0)
							F_my_error(m, int32(1327), v62, v9)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								v67 = v62
								m.G0 = v9 + int32(16)
								return v67
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v29))+224))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
							if v34 == int32(0) {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
								v62 = int32(0)
								F_my_error(m, int32(1327), v62, v9)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v67 = v62
									m.G0 = v9 + int32(16)
									return v67
								}
							} else {
								v38 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v34, l2, int32(1))
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return int32(0)
								} else {
									if v38 == int32(0) {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v60
										v62 = int32(0)
										F_my_error(m, int32(1327), v62, v9)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											v67 = v62
											m.G0 = v9 + int32(16)
											return v67
										}
									} else {
										v43 = v38
										v44 = int32(18561508)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v44
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v46
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
										v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
										v52 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 396, 4)))
										v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v48, l1, l2, v9+int32(8), l3, v51, base.B2i32(v52 == int32(0)))
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
											return int32(0)
										} else {
											v67 = v57
											m.G0 = v9 + int32(16)
											return v67
										}
									}
								}
							}
						}
					}
				}
			} else {
				v43 = v15
				v44 = int32(18561504)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v44
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v46
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
				v52 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 396, 4)))
				v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v48, l1, l2, v9+int32(8), l3, v51, base.B2i32(v52 == int32(0)))
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					v67 = v57
					m.G0 = v9 + int32(16)
					return v67
				}
			}
		}
	}
}
func F__ZN3LEX14parsed_TVC_endEv(m *base.Module, l0 int32) int32 {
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3060, 4)))
	if v8 == int32(0) {
		v11 = int32(0)
		v20 = v11
		v21 = v11
	} else {
		v14 = v8 - int32(1)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060)) = v14
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14<<(uint(int32(2))%32))), 2804, 4)))
		v20 = v14
		v21 = v19
	}
	v22 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792))
	if v22 == int32(18586424) {
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792)) = v25
		v27 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2800))
		v29 = v27 - int32(1)
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2800)) = v29
		if v29 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2796)) = l0 + int32(2792)
		}
	}
	if v20 == int32(0) {
		v37 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2104))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2104)) = v37 & int32(-16777217)
		v49 = l0 + int32(1608)
	} else {
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
		v49 = v48
	}
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320)) = v49
	v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	v54 = F_alloc_root(m, v52, int32(48))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v63 = m.ExcPending
		if v63 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v54 == int32(0) {
			v66 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 152, 4))) = v66
			return v66
		} else {
			v70 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2696))
			v71 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2700))
			v72 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2692))
			v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 8))) = v73
			v75 = int32(0)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+32)) = v75
			*(*int64)(unsafe.Add(mBase, uint64(uint32(v54))+24)) = int64(0)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+20)) = v21
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+16)) = v75
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+4)) = v72
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+12)) = v71
			if v71 != 0 {
				v86 = v70
			} else {
				v86 = v54 + int32(4)
			}
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+8)) = v86
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 152, 4))) = v54
			v89 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320))
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 484, 4)))
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2700)) = v90
			v92 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v89))+476))
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2692)) = v92
			v94 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v89))+480))
			if v90 != 0 {
				v97 = v94
			} else {
				v97 = l0 + int32(2692)
			}
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2696)) = v97
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 488, 4)))
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2652)) = v99
			return v21
		}
	}
}
func F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int64
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v11
	if base.I32_wrap_i64(v11&int64(1)) != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v19 = v16
		for {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			if v23 != 0 {
				v19 = v23
				continue
			} else {
				break
			}
			break
		}
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 496, 1))))
		if v24&int32(32) != 0 {
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+4)) = int32(8464453)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v9)))) = int32(8470378)
			F_my_error(m, int32(1221), int32(0), v9)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v56 = int32(1)
				m.G0 = v9 + int32(16)
				return v56
			}
		} else {
			F__ZN15Lex_select_lock6set_toEP13st_select_lex(m, v9+int32(8), v19)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v39 = F__ZN3LEX15select_finalizeEP18st_select_lex_unit(m, l0, l1)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v56 = v39
					m.G0 = v9 + int32(16)
					return v56
				}
			}
		}
	} else {
		v39 = F__ZN3LEX15select_finalizeEP18st_select_lex_unit(m, l0, l1)
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			return int32(0)
		} else {
			v56 = v39
			m.G0 = v9 + int32(16)
			return v56
		}
	}
}
func F__ZN3LEX16make_item_sysvarEP3THD13enum_var_typePK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v6 == int32(0) {
		v32 = F__Z14get_system_varP3THD13enum_var_typePK25st_mysql_const_lex_stringS4_(m, l1, l2, l3, l4)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return int32(0)
		} else {
			if v32 == int32(0) {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
				if base.B2i32(v39 == int32(1))&base.B2i32(v42 != int32(2)) == int32(0) {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
					*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+108)) = v48 | int32(32)
				} else {
				}
				return v32
			}
		}
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		v13 = v11 - int32(5)
		if base.Ui32(v13) <= base.Ui32(int32(2)) {
			v16 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13<<(uint(int32(2))%32))), 16438156, 4)))
			v20 = F_strcasecmp(m, v16, v19)
			mBase = m.M
			v23 = base.B2i32(v20 == int32(0))
		} else {
			v23 = int32(0)
		}
		if v23 == int32(0) {
			v32 = F__Z14get_system_varP3THD13enum_var_typePK25st_mysql_const_lex_stringS4_(m, l1, l2, l3, l4)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v32 == int32(0) {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 4)))
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 4)))
					if base.B2i32(v39 == int32(1))&base.B2i32(v42 != int32(2)) == int32(0) {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+108)) = v48 | int32(32)
					} else {
					}
					return v32
				}
			}
		} else {
			F__ZN3THD11parse_errorEv(m, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		}
	}
}
func F__ZN3LEX16parsed_subselectEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
	if v12 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v12
		v14 = int32(0)
		F_my_error(m, int32(1970), v14, v10)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			v103 = v14
			m.G0 = v10 + int32(16)
			return v103
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060))
		if v21 == int32(0) {
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v21<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
			if v29 == int32(0) {
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
				if v34 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = l1
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v29 + int32(12)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v29))+12)) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v29
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 1))))
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 1))))
				v44 = v42 | v43
				*(*uint8)(unsafe.Add(mBase, uint64(uint32(v29))+40)) = uint8(v44)
				v46 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12))
				if v46 != 0 {
					v47 = v46
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 44, 4))) = v33
						v55 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v47))))
						if v55 != 0 {
							v47 = v55
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 528, 4)))
				v68 = v63
				v69 = v64
				v71 = l1
				for {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4)))
					if v72 != 0 {
						v73 = v72
						v76 = v68
						v77 = v69
						for {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 528, 4)))
							v81 = v80 + v77
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v29))+528)) = v81
							v83 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+512))
							v84 = v83 + v76
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v29))+512)) = v84
							v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v73))))
							if v86 != 0 {
								v73 = v86
								v76 = v84
								v77 = v81
								continue
							} else {
								break
							}
							break
						}
						v90 = v84
						v91 = v81
					} else {
						v90 = v68
						v91 = v69
					}
					v94 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v71))))
					if v94 != 0 {
						v68 = v90
						v69 = v91
						v71 = v94
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v103 = v102
		m.G0 = v10 + int32(16)
		return v103
	}
}
func F__ZN3LEX16sp_continue_loopEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v68 int32
	_ = v68
	var v77 int64
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	v9, v9__h = 0x0, 0x0
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(132))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v10
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 == int32(0) {
			return int32(1)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2352, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
			v30 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v30
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+28)) = v29
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+24)) = v28
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+20)) = v30
			*(*uint16)(unsafe.Add(mBase, uint64(uint32(v13))+16)) = uint16(v30)
			v38 = int32(1)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+12)) = v38
			v41 = int64(0)
			*(*int64)(unsafe.Add(mBase, uint64(uint32(v13))+4)) = v41
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 1))) = uint8(v38)
			*(*int64)(unsafe.Add(mBase, uint64(uint32(v13))+44)) = v41
			*(*uint8)(unsafe.Add(mBase, uint64(uint32(v13))+40)) = uint8(v38)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+36)) = l0
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13)))) = int32(17031480)
			*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+4057)) = uint8(v38)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = int32(18521900)
			v56, v56__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v13, int32(60), v56, v56__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 76, 2))) = uint16(v30)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4))) = v30
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+88)) = v13 + int32(84)
			*(*int64)(unsafe.Add(mBase, uint64(uint32(v13))+80)) = v41
			v68 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4))) = v68
			base.Simd_p_v128_store(m, v13, int32(104), v9, v9__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 120, 4))) = l3
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13))+100)) = int32(17032996)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v13)))) = int32(17032904)
			v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 124, 8))) = v77
			v79 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
			v80 = F__ZN7sp_head9add_instrEP8sp_instr(m, v79, v13)
			mBase = m.M
			v81 = m.ExcPending
			if v81 != 0 {
				return int32(0)
			} else {
				if v80 != 0 {
					v92 = v38
					return v92
				} else {
					v82 = F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m, l0, l1, l2)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return int32(0)
					} else {
						if v82 != 0 {
							v92 = v38
							return v92
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 2352, 4)))
							v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
							v87 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v13))))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 32, 4)))
							m.T0[v88].(func(*base.Module, int32, int32, int32))(m, v13, v85, v86)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								return int32(0)
							} else {
								v92 = int32(0)
								return v92
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX16stmt_grant_proxyEP3THDP8LEX_USER11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v8 = m.G0
	v9 = m.G1
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(372))), 0, 4)))
	v14 = F_thd_alloc(m, v12, int32(8))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v14 != 0 {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2640, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = l2
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v14)))) = v24
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2644, 4)))
			if v27 == l0+int32(2640) {
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2644)) = v14
			} else {
			}
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2640)) = v14
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2648, 4)))
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2648)) = v33 + int32(1)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(34)
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v42 = F_alloc_root(m, v40, int32(24))
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			m.ExcPending = 0
			m.G0 = v8
			F__ZSt9terminatev(m)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v42 != 0 {
				v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4))) = v50
				v52 = int32(0)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v42))+8)) = v52
				*(*uint8)(unsafe.Add(mBase, uint64(uint32(v42))+4)) = uint8(v52)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8))) = l3
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v42)))) = int32(16770680)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v42
			return base.B2i32(v42 == int32(0))
		}
	}
}
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v160 int64
	_ = v160
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v197 int64
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int64
	_ = v204
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v239 int32
	_ = v239
	var v243 int64
	_ = v243
	var v247 int32
	_ = v247
	var v252 int64
	_ = v252
	var v253 int64
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))))
	v20 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))+4))
	v21 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l3))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 9, 1))))
	v23 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v26 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v17+int32(40), l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = int64(0)
	goto L5
L4:
	;
	goto L5
L5:
	;
	v34 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v17+int32(32), l3)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L7
	}
L6:
	;
	m.G0 = v17 + int32(48)
	return v273
L7:
	;
	if v34 != 0 {
		v273 = v5
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	if v36 == int32(0) {
		v273 = v5
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v17))+32))
	if v39 == int32(0) {
		v273 = v5
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v42 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1881, 1))))
	if v151&int32(2) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L12:
	;
	v80 = int32(0)
	v82 = v20 + v21 + base.B2i32(v19 != v80)
	v85 = v23 - base.B2i32(v22 != v80)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 156, 4)))
	if v87 != 0 {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	if v54 == int32(0) {
		goto L11
	} else {
		goto L17
	}
L14:
	;
	v48 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v42, v17+int32(40), int32(0))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if v48 == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v77 = v48
	v78 = int32(18561504)
	goto L12
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 72, 4)))
	if v57 == int32(0) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 2328, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 228, 4)))
	if v61 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v60))+224))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	if v65 == int32(0) {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v71 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v65, v17+int32(40), int32(1))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	if v71 == int32(0) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v77 = v71
	v78 = int32(18561508)
	goto L12
L23:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 240, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, v86)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L32
	}
L24:
	;
	v99 = F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m, l0, l1, v78, v17+int32(40), v17+int32(32), v77, v85, v82)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L1
	} else {
		goto L31
	}
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	if v86 == v89 {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v91 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v77))+144))
	if v91 != 0 {
		goto L24
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v77))+148)))
	if v92 != int32(1) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L24
L31:
	;
	v273 = v99
	goto L6
L32:
	;
	if v103 == int32(0) {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	v109 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v17+int32(24), l2)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	if v109 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v17))+24)) = int64(0)
	goto L37
L36:
	;
	goto L37
L37:
	;
	v115 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l1, v17+int32(16), l3)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L1
	} else {
		goto L39
	}
L38:
	;
	v126 = int32(0)
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v17))+12)) = uint16(v126)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v17))+4)) = v85
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v17))+8)) = v82 - v85
	v132 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v17))+24))
	if v132 == v126 {
		v273 = v126
		goto L6
	} else {
		goto L43
	}
L39:
	;
	if v115 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v119 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v17))+16))
	v125 = base.B2i32(v119 == int32(0))
	goto L38
L41:
	;
	goto L42
L42:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v17))+16)) = int64(0)
	v125 = int32(1)
	goto L38
L43:
	;
	if v125 != 0 {
		v273 = v126
		goto L6
	} else {
		goto L44
	}
L44:
	;
	v135 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v77))+24))
	v136 = int32(0)
	v144 = F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st(m, v135, l1, v136, v17+int32(24), v17+int32(16), v136, v17+int32(4))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v273 = v144
	goto L6
L46:
	;
	v268 = F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_(m, l0, l1, v17+int32(40), v17+int32(32))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L1
	} else {
		goto L85
	}
L47:
	;
	v156 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v17))+36))
	if v156 != int32(7) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v160 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v17))+32))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 4, 4)))
	v171 = m.T0[v170].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v160), base.I32_wrap_i64(int64(base.Ui64(v160)>>(uint(int64(32))%64))), int32(8762419), int32(7), int32(0))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	if v171 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v175 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4076))
	if v175 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v204 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v17))+32))
	v213 = *(*int32)(unsafe.Add(mBase, _consts[672]))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	v215 = m.T0[v214].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v204), base.I32_wrap_i64(int64(base.Ui64(v204)>>(uint(int64(32))%64))), int32(8762442), int32(7), int32(0))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L66
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v17)))) = v175
	v177 = int32(0)
	F_my_error(m, int32(1970), v177, v17)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L1
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L57
L56:
	;
	v273 = v177
	goto L6
L57:
	;
	v182 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v184 = F_alloc_root(m, v182, int32(20))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v184 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L1
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	v273 = int32(0)
	goto L6
L63:
	;
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 16, 4))) = int32(0)
	v197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v184))+8)) = v197
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v184)))) = int64(0)
	v201 = F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident(m, l0, l1, v184)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v273 = v201
	goto L6
L66:
	;
	if v215 != 0 {
		goto L46
	} else {
		goto L67
	}
L67:
	;
	v219 = m.G0
	v221 = v219 - int32(16)
	m.G0 = v221
	v223 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4076))
	if v223 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	m.G0 = v221 + int32(16)
	v273 = v257
	goto L6
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v223
	v225 = int32(0)
	F_my_error(m, int32(1970), v225, v221)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L1
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	goto L73
L72:
	;
	v257 = v225
	goto L68
L73:
	;
	v230 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v232 = F_alloc_root(m, v230, int32(20))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v232 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	m.ExcPending = 0
	m.G0 = v221
	F__ZSt9terminatev(m)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L1
	} else {
		goto L77
	}
L76:
	;
	goto L74
L77:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L78:
	;
	v257 = int32(0)
	goto L68
L79:
	;
	goto L80
L80:
	;
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(40))), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v232))+8)) = v243
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7192, 1))))
	if v247&int32(16) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v253 = int64(0)
	goto L83
L82:
	;
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	v253 = v252
	goto L83
L83:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v232)))) = v253
	v255 = F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident(m, l0, l1, v232)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v257 = v255
	goto L68
L85:
	;
	v273 = v268
	goto L6
}
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int64
	_ = v87
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int64
	_ = v122
	var v127 int32
	_ = v127
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v234 int64
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int64
	_ = v261
	var v263 int64
	_ = v263
	var v265 int64
	_ = v265
	var v268 int64
	_ = v268
	var v270 int64
	_ = v270
	var v272 int64
	_ = v272
	var v278 int64
	_ = v278
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7192, 8)))
	if v13&int64(16) != int64(0) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 8))) = int64(0)
		v22 = v9 + int32(-16)
	} else {
		v22 = l2
	}
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 8))) = v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+1881)))
	if v25&int32(2) == int32(0) {
		v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
		v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 41, 1))))
		if v137&int32(2) != 0 {
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v143 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[674])))
			switch v143 - int32(1) {
			case 0, 1:
				v167 = int32(8718569)
				v169 = v167
			case 2:
				v169 = int32(8781017)
			case 3, 4:
				v169 = int32(8719786)
			case 5:
				v169 = int32(8757800)
			case 6:
				v169 = int32(8730592)
			case 7:
				v169 = int32(8754997)
			case 8:
				v169 = int32(8775945)
			case 9:
				v169 = int32(8729636)
			case 10:
				v169 = int32(8748103)
			case 11:
				v169 = int32(8736707)
			case 12:
				v169 = int32(8774536)
			case 13:
				v169 = int32(8767967)
			case 14:
				v169 = int32(8777529)
			case 15:
				v169 = int32(8719717)
			case 16:
				v169 = int32(8767337)
			case 17:
				v169 = int32(8719777)
			case 18:
				v169 = int32(8775622)
			case 19:
				v169 = int32(8750901)
			case 20:
				v169 = int32(8749520)
			case 21:
				v169 = int32(8795219)
			case 22:
				v165 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[675])))
				v169 = v165
			default:
				v167 = int32(8749734)
				v169 = v167
			}
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+4)) = v169
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v11)))) = v140
			v172 = int32(0)
			F_my_error(m, int32(1250), v172, v11)
			mBase = m.M
			v176 = m.ExcPending
			if v176 != 0 {
				return int32(0)
			} else {
				v307 = v172
				m.G0 = v11 - int32(-64)
				return v307
			}
		} else {
			v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 560, 4)))
			if v177 == int32(11) {
				v180 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
				v182 = F_alloc_root(m, v180, int32(176))
				mBase = m.M
				v183 = m.ExcPending
				if v183 != 0 {
					m.ExcPending = 0
					m.G0 = v11
					F__ZSt9terminatev(m)
					mBase = m.M
					v189 = m.ExcPending
					if v189 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v182 == int32(0) {
						v307 = int32(0)
					} else {
						v197 = int32(0)
						v198 = int32(16786520)
						v201, v201__h = 0x0, 0x0
						v202 = int32(18521900)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4))) = v202
						*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+10)) = uint8(v197)
						*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+8)) = uint16(v197)
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4)) = v197
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16260496)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 28, 4))) = v202
						base.Simd_p_v128_store(m, v182, int32(32), v201, v201__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 48, 2))) = uint16(v197)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 68, 8))) = int64(-72057594037927932)
						v225 = int32(61)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 76, 1))) = uint8(v225)
						if v211&int32(4096) != 0 {
							v231 = int32(223)
						} else {
							v231 = int32(255)
						}
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+20)) = v231
						v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
						*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+60)) = v234
						*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+52)) = v234
						v237 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+16))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+24)) = v237
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+16)) = v182
						v240 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2320, 4)))
						if v241 == int32(0) {
						} else {
							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 560, 4)))
							v245 = int32(1)
							if base.Ui32(v245) < base.Ui32(v244-v245) {
							} else {
								v249 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v241))+512))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v241))+512)) = v249 + int32(1)
							}
						}
						v253 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 80, 4))) = v253
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16261360)
						v257 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+68)))
						v259 = v257 & int32(65531)
						*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+68)) = uint16(v259)
						v261 = *(*int64)(unsafe.Add(mBase, _consts[623]))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 84, 8))) = v261
						v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 92, 8))) = v263
						v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 108, 4))) = v197
						*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+100)) = v265
						v268 = *(*int64)(unsafe.Add(mBase, _consts[623]))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 8))) = v268
						v270 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l3))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 120, 8))) = v270
						v272 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 144, 4))) = int32(131071)
						*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+136)) = int64(0)
						*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+128)) = v272
						v278 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 172, 4))) = v253
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+148)) = int32(16266812)
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16265924)
						*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+52)) = v278
						base.Simd_p_v128_store(m, v182, int32(152), v201, v201__h)
						*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+168)) = uint8(v253)
						v290 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
						v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 2320, 4)))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+16)) = int32(2)
						if v291 == v253 {
						} else {
							v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 560, 4)))
							if v296 == int32(1) {
							} else {
								v299 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v291))+528))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v291))+528)) = v299 + int32(1)
							}
						}
						v303 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+70)))
						v305 = v303 | int32(4)
						*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+70)) = uint16(v305)
						v307 = v182
					}
					m.G0 = v11 - int32(-64)
					return v307
				}
			} else {
				v192 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, l1, v9+int32(-8), l3, l4)
				mBase = m.M
				v193 = m.ExcPending
				if v193 != 0 {
					return int32(0)
				} else {
					v307 = v192
					m.G0 = v11 - int32(-64)
					return v307
				}
			}
		}
	} else {
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
		if v30 != int32(7) {
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
			v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 41, 1))))
			if v137&int32(2) != 0 {
				v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v143 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[674])))
				switch v143 - int32(1) {
				case 0, 1:
					v167 = int32(8718569)
					v169 = v167
				case 2:
					v169 = int32(8781017)
				case 3, 4:
					v169 = int32(8719786)
				case 5:
					v169 = int32(8757800)
				case 6:
					v169 = int32(8730592)
				case 7:
					v169 = int32(8754997)
				case 8:
					v169 = int32(8775945)
				case 9:
					v169 = int32(8729636)
				case 10:
					v169 = int32(8748103)
				case 11:
					v169 = int32(8736707)
				case 12:
					v169 = int32(8774536)
				case 13:
					v169 = int32(8767967)
				case 14:
					v169 = int32(8777529)
				case 15:
					v169 = int32(8719717)
				case 16:
					v169 = int32(8767337)
				case 17:
					v169 = int32(8719777)
				case 18:
					v169 = int32(8775622)
				case 19:
					v169 = int32(8750901)
				case 20:
					v169 = int32(8749520)
				case 21:
					v169 = int32(8795219)
				case 22:
					v165 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[675])))
					v169 = v165
				default:
					v167 = int32(8749734)
					v169 = v167
				}
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+4)) = v169
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v11)))) = v140
				v172 = int32(0)
				F_my_error(m, int32(1250), v172, v11)
				mBase = m.M
				v176 = m.ExcPending
				if v176 != 0 {
					return int32(0)
				} else {
					v307 = v172
					m.G0 = v11 - int32(-64)
					return v307
				}
			} else {
				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 560, 4)))
				if v177 == int32(11) {
					v180 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
					v182 = F_alloc_root(m, v180, int32(176))
					mBase = m.M
					v183 = m.ExcPending
					if v183 != 0 {
						m.ExcPending = 0
						m.G0 = v11
						F__ZSt9terminatev(m)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v182 == int32(0) {
							v307 = int32(0)
						} else {
							v197 = int32(0)
							v198 = int32(16786520)
							v201, v201__h = 0x0, 0x0
							v202 = int32(18521900)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4))) = v202
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+10)) = uint8(v197)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+8)) = uint16(v197)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4)) = v197
							v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16260496)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4))) = int32(6)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 28, 4))) = v202
							base.Simd_p_v128_store(m, v182, int32(32), v201, v201__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 48, 2))) = uint16(v197)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 68, 8))) = int64(-72057594037927932)
							v225 = int32(61)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 76, 1))) = uint8(v225)
							if v211&int32(4096) != 0 {
								v231 = int32(223)
							} else {
								v231 = int32(255)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+20)) = v231
							v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+60)) = v234
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+52)) = v234
							v237 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+16))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+24)) = v237
							*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+16)) = v182
							v240 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
							v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2320, 4)))
							if v241 == int32(0) {
							} else {
								v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 560, 4)))
								v245 = int32(1)
								if base.Ui32(v245) < base.Ui32(v244-v245) {
								} else {
									v249 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v241))+512))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v241))+512)) = v249 + int32(1)
								}
							}
							v253 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 80, 4))) = v253
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16261360)
							v257 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+68)))
							v259 = v257 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+68)) = uint16(v259)
							v261 = *(*int64)(unsafe.Add(mBase, _consts[623]))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 84, 8))) = v261
							v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 92, 8))) = v263
							v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 108, 4))) = v197
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+100)) = v265
							v268 = *(*int64)(unsafe.Add(mBase, _consts[623]))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 8))) = v268
							v270 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l3))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 120, 8))) = v270
							v272 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 144, 4))) = int32(131071)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+136)) = int64(0)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+128)) = v272
							v278 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 172, 4))) = v253
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+148)) = int32(16266812)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16265924)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+52)) = v278
							base.Simd_p_v128_store(m, v182, int32(152), v201, v201__h)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+168)) = uint8(v253)
							v290 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
							v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 2320, 4)))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+16)) = int32(2)
							if v291 == v253 {
							} else {
								v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 560, 4)))
								if v296 == int32(1) {
								} else {
									v299 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v291))+528))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v291))+528)) = v299 + int32(1)
								}
							}
							v303 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+70)))
							v305 = v303 | int32(4)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+70)) = uint16(v305)
							v307 = v182
						}
						m.G0 = v11 - int32(-64)
						return v307
					}
				} else {
					v192 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, l1, v9+int32(-8), l3, l4)
					mBase = m.M
					v193 = m.ExcPending
					if v193 != 0 {
						return int32(0)
					} else {
						v307 = v192
						m.G0 = v11 - int32(-64)
						return v307
					}
				}
			}
		} else {
			v34 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
			v45 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v34), base.I32_wrap_i64(int64(base.Ui64(v34)>>(uint(int64(32))%64))), int32(8762419), int32(7), int32(0))
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				if v45 == int32(0) {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
					if v51 != 0 {
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+16)) = v51
						v53 = int32(0)
						F_my_error(m, int32(1970), v53, v9+int32(-48))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							v307 = v53
							m.G0 = v11 - int32(-64)
							return v307
						}
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
						v62 = F_alloc_root(m, v60, int32(20))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							m.ExcPending = 0
							m.G0 = v11
							F__ZSt9terminatev(m)
							mBase = m.M
							v69 = m.ExcPending
							if v69 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v62 == int32(0) {
								v307 = int32(0)
								m.G0 = v11 - int32(-64)
								return v307
							} else {
								v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 16, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, uint64(uint32(v62))+8)) = v73
								v78 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[929]))))
								if v78&int32(16) != 0 {
									v82 = int64(0)
								} else {
									v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
									v82 = v81
								}
								*(*int64)(unsafe.Add(mBase, uint64(uint32(v62)))) = v82
								v84 = F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident(m, l0, l1, v62)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									v307 = v84
									m.G0 = v11 - int32(-64)
									return v307
								}
							}
						}
					}
				} else {
					v87 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
					v96 = *(*int32)(unsafe.Add(mBase, _consts[672]))
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
					v98 = m.T0[v97].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v87), base.I32_wrap_i64(int64(base.Ui64(v87)>>(uint(int64(32))%64))), int32(8762442), int32(7), int32(0))
					mBase = m.M
					v99 = m.ExcPending
					if v99 != 0 {
						return int32(0)
					} else {
						if v98 != 0 {
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 4)))
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 41, 1))))
							if v137&int32(2) != 0 {
								v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v143 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[674])))
								switch v143 - int32(1) {
								case 0, 1:
									v167 = int32(8718569)
									v169 = v167
								case 2:
									v169 = int32(8781017)
								case 3, 4:
									v169 = int32(8719786)
								case 5:
									v169 = int32(8757800)
								case 6:
									v169 = int32(8730592)
								case 7:
									v169 = int32(8754997)
								case 8:
									v169 = int32(8775945)
								case 9:
									v169 = int32(8729636)
								case 10:
									v169 = int32(8748103)
								case 11:
									v169 = int32(8736707)
								case 12:
									v169 = int32(8774536)
								case 13:
									v169 = int32(8767967)
								case 14:
									v169 = int32(8777529)
								case 15:
									v169 = int32(8719717)
								case 16:
									v169 = int32(8767337)
								case 17:
									v169 = int32(8719777)
								case 18:
									v169 = int32(8775622)
								case 19:
									v169 = int32(8750901)
								case 20:
									v169 = int32(8749520)
								case 21:
									v169 = int32(8795219)
								case 22:
									v165 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[675])))
									v169 = v165
								default:
									v167 = int32(8749734)
									v169 = v167
								}
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+4)) = v169
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v11)))) = v140
								v172 = int32(0)
								F_my_error(m, int32(1250), v172, v11)
								mBase = m.M
								v176 = m.ExcPending
								if v176 != 0 {
									return int32(0)
								} else {
									v307 = v172
									m.G0 = v11 - int32(-64)
									return v307
								}
							} else {
								v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 560, 4)))
								if v177 == int32(11) {
									v180 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
									v182 = F_alloc_root(m, v180, int32(176))
									mBase = m.M
									v183 = m.ExcPending
									if v183 != 0 {
										m.ExcPending = 0
										m.G0 = v11
										F__ZSt9terminatev(m)
										mBase = m.M
										v189 = m.ExcPending
										if v189 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v182 == int32(0) {
											v307 = int32(0)
										} else {
											v197 = int32(0)
											v198 = int32(16786520)
											v201, v201__h = 0x0, 0x0
											v202 = int32(18521900)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4))) = v202
											*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+10)) = uint8(v197)
											*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+8)) = uint16(v197)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+4)) = v197
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16260496)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 4))) = int32(6)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 28, 4))) = v202
											base.Simd_p_v128_store(m, v182, int32(32), v201, v201__h)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 48, 2))) = uint16(v197)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 68, 8))) = int64(-72057594037927932)
											v225 = int32(61)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 76, 1))) = uint8(v225)
											if v211&int32(4096) != 0 {
												v231 = int32(223)
											} else {
												v231 = int32(255)
											}
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+20)) = v231
											v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+60)) = v234
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+52)) = v234
											v237 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+16))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+24)) = v237
											*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+16)) = v182
											v240 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 2320, 4)))
											if v241 == int32(0) {
											} else {
												v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 560, 4)))
												v245 = int32(1)
												if base.Ui32(v245) < base.Ui32(v244-v245) {
												} else {
													v249 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v241))+512))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(v241))+512)) = v249 + int32(1)
												}
											}
											v253 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 80, 4))) = v253
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16261360)
											v257 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+68)))
											v259 = v257 & int32(65531)
											*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+68)) = uint16(v259)
											v261 = *(*int64)(unsafe.Add(mBase, _consts[623]))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 84, 8))) = v261
											v263 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 92, 8))) = v263
											v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 108, 4))) = v197
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+100)) = v265
											v268 = *(*int64)(unsafe.Add(mBase, _consts[623]))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 112, 8))) = v268
											v270 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l3))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 120, 8))) = v270
											v272 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 144, 4))) = int32(131071)
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+136)) = int64(0)
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+128)) = v272
											v278 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l4))))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 172, 4))) = v253
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+148)) = int32(16266812)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182)))) = int32(16265924)
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v182))+52)) = v278
											base.Simd_p_v128_store(m, v182, int32(152), v201, v201__h)
											*(*uint8)(unsafe.Add(mBase, uint64(uint32(v182))+168)) = uint8(v253)
											v290 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+48))
											v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 2320, 4)))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+16)) = int32(2)
											if v291 == v253 {
											} else {
												v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 560, 4)))
												if v296 == int32(1) {
												} else {
													v299 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v291))+528))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(v291))+528)) = v299 + int32(1)
												}
											}
											v303 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+70)))
											v305 = v303 | int32(4)
											*(*uint16)(unsafe.Add(mBase, uint64(uint32(v182))+70)) = uint16(v305)
											v307 = v182
										}
										m.G0 = v11 - int32(-64)
										return v307
									}
								} else {
									v192 = F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m, l0, l1, v9+int32(-8), l3, l4)
									mBase = m.M
									v193 = m.ExcPending
									if v193 != 0 {
										return int32(0)
									} else {
										v307 = v192
										m.G0 = v11 - int32(-64)
										return v307
									}
								}
							}
						} else {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4076, 4)))
							if v100 != 0 {
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+32)) = v100
								v102 = int32(0)
								F_my_error(m, int32(1970), v102, v9+int32(-32))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									return int32(0)
								} else {
									v307 = v102
									m.G0 = v11 - int32(-64)
									return v307
								}
							} else {
								v109 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
								v111 = F_alloc_root(m, v109, int32(20))
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									m.ExcPending = 0
									m.G0 = v11
									F__ZSt9terminatev(m)
									mBase = m.M
									v118 = m.ExcPending
									if v118 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v111 == int32(0) {
										v307 = int32(0)
										m.G0 = v11 - int32(-64)
										return v307
									} else {
										v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, uint64(uint32(v111))+8)) = v122
										v127 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l1))+uint64(_consts[929]))))
										if v127&int32(16) != 0 {
											v131 = int64(0)
										} else {
											v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
											v131 = v130
										}
										*(*int64)(unsafe.Add(mBase, uint64(uint32(v111)))) = v131
										v133 = F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident(m, l0, l1, v111)
										mBase = m.M
										v134 = m.ExcPending
										if v134 != 0 {
											return int32(0)
										} else {
											v307 = v133
											m.G0 = v11 - int32(-64)
											return v307
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	v12 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(40), l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 8))) = int64(0)
		} else {
		}
		v18 = int32(0)
		v21 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, l0, v8+int32(32), l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v82 = v18
				m.G0 = v8 + int32(48)
				return v82
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
				if v23 == int32(0) {
					v82 = v18
					m.G0 = v8 + int32(48)
					return v82
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+32))
					if v26 == int32(0) {
						v82 = v18
						m.G0 = v8 + int32(48)
						return v82
					} else {
						if l3 == int32(0) {
							v56 = int32(0)
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
							F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v8+int32(16), l0+int32(12), v8+int32(40), base.B2i32(v64 == int32(1)))
							mBase = m.M
							v68 = m.ExcPending
							if v68 != 0 {
								return int32(0)
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+16))
								if v69 == int32(0) {
									v82 = v56
									m.G0 = v8 + int32(48)
									return v82
								} else {
									v74 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v8+int32(32))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 != 0 {
											v82 = v56
											m.G0 = v8 + int32(48)
											return v82
										} else {
											v76 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v8))+32))
											*(*int64)(unsafe.Add(mBase, uint64(uint32(v8)))) = v76
											v80 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v8+int32(16), v8, l3)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												return int32(0)
											} else {
												v82 = v80
												m.G0 = v8 + int32(48)
												return v82
											}
										}
									}
								}
							}
						} else {
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
							if v31 != int32(1) {
								v56 = int32(0)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
								F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v8+int32(16), l0+int32(12), v8+int32(40), base.B2i32(v64 == int32(1)))
								mBase = m.M
								v68 = m.ExcPending
								if v68 != 0 {
									return int32(0)
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+16))
									if v69 == int32(0) {
										v82 = v56
										m.G0 = v8 + int32(48)
										return v82
									} else {
										v74 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v8+int32(32))
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											if v74 != 0 {
												v82 = v56
												m.G0 = v8 + int32(48)
												return v82
											} else {
												v76 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v8))+32))
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v8)))) = v76
												v80 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v8+int32(16), v8, l3)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
													return int32(0)
												} else {
													v82 = v80
													m.G0 = v8 + int32(48)
													return v82
												}
											}
										}
									}
								}
							} else {
								v36 = F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m, v8+int32(40))
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									if v36 == int32(0) {
										v56 = int32(0)
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
										F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m, v8+int32(16), l0+int32(12), v8+int32(40), base.B2i32(v64 == int32(1)))
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+16))
											if v69 == int32(0) {
												v82 = v56
												m.G0 = v8 + int32(48)
												return v82
											} else {
												v74 = F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m, v8+int32(32))
												mBase = m.M
												v75 = m.ExcPending
												if v75 != 0 {
													return int32(0)
												} else {
													if v74 != 0 {
														v82 = v56
														m.G0 = v8 + int32(48)
														return v82
													} else {
														v76 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v8))+32))
														*(*int64)(unsafe.Add(mBase, uint64(uint32(v8)))) = v76
														v80 = F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m, l0, v8+int32(16), v8, l3)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
															return int32(0)
														} else {
															v82 = v80
															m.G0 = v8 + int32(48)
															return v82
														}
													}
												}
											}
										}
									} else {
										F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m, v8+int32(16), l0, l3)
										mBase = m.M
										v43 = m.ExcPending
										if v43 != 0 {
											return int32(0)
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+16))
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+8)) = int32(2)
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v8))+4)) = v45
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v8)))) = int32(0)
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
											v53 = m.T0[v52].(func(*base.Module, int32, int32, int32) int32)(m, v36, l0, v8)
											mBase = m.M
											v54 = m.ExcPending
											if v54 != 0 {
												return int32(0)
											} else {
												v82 = v53
												m.G0 = v8 + int32(48)
												return v82
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX19part_values_historyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2536, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 252, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
	if v12 == int32(3) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4280, 4)))
		if v15&int32(24594) != 0 {
			v28 = F__ZN14partition_info14vers_init_infoEP3THD(m, v10, l1)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				if v28 != 0 {
					v31 = int32(0)
					F_my_error(m, int32(1041), v31, v31)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v54 = int32(1)
						m.G0 = v8 + int32(16)
						return v54
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(-1)
					v38 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2536))
					v39 = v38
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 224, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 4)))
					if v41 != 0 {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4392, 4)))
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v43
						F_my_error(m, int32(4128), int32(0), v8)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							v54 = int32(1)
							m.G0 = v8 + int32(16)
							return v54
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = int32(2)
						v54 = int32(0)
						m.G0 = v8 + int32(16)
						return v54
					}
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
			if v18 == int32(4) {
				v39 = v10
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 224, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 4)))
				if v41 != 0 {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4392, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v43
					F_my_error(m, int32(4128), int32(0), v8)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v54 = int32(1)
						m.G0 = v8 + int32(16)
						return v54
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = int32(2)
					v54 = int32(0)
					m.G0 = v8 + int32(16)
					return v54
				}
			} else {
				F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m, l1, int32(0), int32(8777533), v10)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					v54 = int32(1)
					m.G0 = v8 + int32(16)
					return v54
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 316, 4)))
		if v18 == int32(4) {
			v39 = v10
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 224, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 76, 4)))
			if v41 != 0 {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4392, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v43
				F_my_error(m, int32(4128), int32(0), v8)
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v54 = int32(1)
					m.G0 = v8 + int32(16)
					return v54
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4))) = int32(2)
				v54 = int32(0)
				m.G0 = v8 + int32(16)
				return v54
			}
		} else {
			F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m, l1, int32(0), int32(8777533), v10)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v54 = int32(1)
				m.G0 = v8 + int32(16)
				return v54
			}
		}
	}
}
func F__ZN3LEX20add_signal_statementEP3THDPK18sp_condition_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v44, v44__h uint64
	_, _ = v44, v44__h
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(129)
	v10 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+20))
	v12 = F_alloc_root(m, v10, int32(68))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 != 0 {
			v22 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v22
			*(*uint8)(unsafe.Add(mBase, uint64(uint32(v12))+4)) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l2
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = int32(16818528)
			v29 = int32(16)
			v30 = v12 + v29
			v32 = v7 + int32(124)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = v33
			v35 = int32(32)
			base.Simd_p_fx38(m, v32, v30)
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = int32(16847064)
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4072, 4))) = v12
		return base.B2i32(v12 == int32(0))
	}
}
func F__ZN3LEX20parsed_derived_tableEP18st_select_lex_unitiP25st_mysql_const_lex_stringP4ListI13Lex_ident_sysE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v176 int32
	_ = v176
	v6 = int32(0)
	v10 = m.G0
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4161, 1))))
	v13 = v11 | int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1067]))) = uint8(v13)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = int32(5)
	v18 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060))
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v18<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
	v26 = v24
	goto L3
L2:
	;
	v26 = int32(0)
	goto L3
L3:
	;
	goto L4
L4:
	;
	v27 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v30 = F_alloc_root(m, v28, int32(20))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v30 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v30))+8)) = int32(18561992)
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v30))+4)) = v48
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v30)))) = int32(27473544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = l1
	v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
	v55 = int32(3)
	v59 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v26, v53, v30, l3, v48, v55, v55, v48, v48)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	if v59 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if l2 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v176 = v6
	goto L16
L16:
	;
	return v176
L17:
	;
	base.Simd_p_fx487(m, l0, v59)
	goto L19
L18:
	;
	goto L19
L19:
	;
	if l4 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v176 = v59
	goto L16
L21:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v75 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 188, 4))) = l4
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 20, 4)))
	v82 = F_alloc_root(m, v80, int32(12))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v82 != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L8
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v82))+4)) = v82
	goto L30
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 192, 4))) = v82
	v96 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l4))+8))
	if v96 == int32(0) {
		goto L20
	} else {
		goto L31
	}
L31:
	;
	v106 = v6
	goto L32
L32:
	;
	v108 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v59))+192))
	goto L34
L33:
	;
	goto L20
L34:
	;
	v109 = m.G1
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(372))), 0, 4)))
	goto L37
L35:
	;
	if v114 != 0 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L8
	} else {
		goto L39
	}
L37:
	;
	v114 = F_thd_alloc(m, v112, int32(8))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8))) = int64(0)
	goto L42
L41:
	;
	goto L42
L42:
	;
	goto L43
L43:
	;
	v124 = m.G1
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+int32(372))), 0, 4)))
	goto L46
L44:
	;
	if v129 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L8
	} else {
		goto L48
	}
L46:
	;
	v129 = F_thd_alloc(m, v127, int32(8))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	goto L44
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v155 = v106 + int32(1)
	v156 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l4))+8))
	if base.Ui32(v155) < base.Ui32(v156) {
		v106 = v155
		goto L32
	} else {
		goto L53
	}
L50:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(0)
	goto L49
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v114
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v129)))) = int32(18586424)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4))) = v129
	v147 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v108))+4))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v108))+4)) = v148
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v108))+8)) = v150 + int32(1)
	goto L49
L53:
	;
	goto L33
}
func F__ZN3LEX20sp_iterate_statementEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v11 = F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string(m, v10, l2)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
			if v15 == int32(2) {
				v27 = F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m, l0, l1, v11)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = v27
					m.G0 = v8 + int32(16)
					return v29
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v8)))) = int32(8774127)
				F_my_error(m, int32(1308), int32(0), v8)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					return int32(0)
				} else {
					v29 = int32(1)
					m.G0 = v8 + int32(16)
					return v29
				}
			}
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v18
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v8)))) = int32(8774127)
			F_my_error(m, int32(1308), int32(0), v8)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v29 = int32(1)
				m.G0 = v8 + int32(16)
				return v29
			}
		}
	}
}
func F__ZN3LEX22create_item_for_sp_varEPK16Lex_ident_cli_stP11sp_variable(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v116, v116__h uint64
	_, _ = v116, v116__h
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))))
	v15 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
	v16 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v20 = F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m, v17, v12+int32(8), l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		if v20 != 0 {
			v185 = v3
			m.G0 = v12 + int32(16)
			return v185
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			if v24 == int32(0) {
				v185 = v3
				m.G0 = v12 + int32(16)
				return v185
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				if v27 != 0 {
					v32 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v27, v12+int32(8), int32(0))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						if v32 != 0 {
							v67 = int32(18561504)
							v68 = v32
							v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 224, 4)))
							v71 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
							v74 = F_alloc_root(m, v72, int32(128))
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								m.ExcPending = 0
								m.G0 = v12
								F__ZSt9terminatev(m)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v74 == int32(0) {
									v185 = int32(0)
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
									v90 = int32(0)
									if v14 != 0 {
										v96 = int32(2)
									} else {
										v96 = v90
									}
									v99 = int32(0)
									v100 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v100
									*(*uint8)(unsafe.Add(mBase, uint64(uint32(v74))+10)) = uint8(v99)
									*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+8)) = uint16(v99)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+4)) = v99
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16260496)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = int32(6)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4))) = v100
									v116, v116__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v74, int32(32), v116, v116__h)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 48, 2))) = uint16(v99)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 68, 8))) = int64(-72057594037927932)
									v123 = int32(61)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 1))) = uint8(v123)
									if v109&int32(4096) != 0 {
										v129 = int32(223)
									} else {
										v129 = int32(255)
									}
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+20)) = v129
									v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
									*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+60)) = v132
									*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+52)) = v132
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+24)) = v135
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v85))+16)) = v74
									v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2320, 4)))
									if v139 == int32(0) {
									} else {
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 560, 4)))
										v143 = int32(1)
										if base.Ui32(v143) < base.Ui32(v142-v143) {
										} else {
											v147 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v139))+512))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v139))+512)) = v147 + int32(1)
										}
									}
									v151 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v151
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16262224)
									v155 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)))
									v157 = v155 & int32(-5)
									*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)) = uint16(v157)
									v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 8)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 112, 4))) = v89
									*(*uint8)(unsafe.Add(mBase, uint64(uint32(v74))+108)) = uint8(v151)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+104)) = v16 + v96
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+100)) = v15 - base.B2i32(v14 != v90) - v70
									*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+84)) = v159
									v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
									if v89 == v169 {
										v171 = int32(17)
									} else {
										v171 = int32(4)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 124, 4))) = v171
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+120)) = v88
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+116)) = v67
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+96)) = int32(16264000)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+92)) = int32(16263964)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16263088)
									v182 = v157 | int32(1)
									*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)) = uint16(v182)
									v185 = v74
								}
								m.G0 = v12 + int32(16)
								return v185
							}
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							if v34 == int32(0) {
								v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+8))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = v60
								v62 = int32(0)
								F_my_error(m, int32(1327), v62, v12)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									v185 = v62
									m.G0 = v12 + int32(16)
									return v185
								}
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4)))
								if v37 == int32(0) {
									v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+8))
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = v60
									v62 = int32(0)
									F_my_error(m, int32(1327), v62, v12)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										v185 = v62
										m.G0 = v12 + int32(16)
										return v185
									}
								} else {
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2328, 4)))
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 228, 4)))
									if v41 == int32(0) {
										v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+8))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = v60
										v62 = int32(0)
										F_my_error(m, int32(1327), v62, v12)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											v185 = v62
											m.G0 = v12 + int32(16)
											return v185
										}
									} else {
										v44 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v40))+224))
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
										if v45 == int32(0) {
											v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+8))
											*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = v60
											v62 = int32(0)
											F_my_error(m, int32(1327), v62, v12)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												return int32(0)
											} else {
												v185 = v62
												m.G0 = v12 + int32(16)
												return v185
											}
										} else {
											v53 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v45, v12+int32(8), int32(1))
											mBase = m.M
											v54 = m.ExcPending
											if v54 != 0 {
												return int32(0)
											} else {
												if v53 != 0 {
													v55 = int32(18561508)
												} else {
													v55 = int32(0)
												}
												v56 = v55
												v57 = v53
												if v57 != 0 {
													v67 = v56
													v68 = v57
													v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 224, 4)))
													v71 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
													v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
													v74 = F_alloc_root(m, v72, int32(128))
													mBase = m.M
													v75 = m.ExcPending
													if v75 != 0 {
														m.ExcPending = 0
														m.G0 = v12
														F__ZSt9terminatev(m)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v74 == int32(0) {
															v185 = int32(0)
														} else {
															v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
															v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
															v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
															v90 = int32(0)
															if v14 != 0 {
																v96 = int32(2)
															} else {
																v96 = v90
															}
															v99 = int32(0)
															v100 = int32(18521900)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v100
															*(*uint8)(unsafe.Add(mBase, uint64(uint32(v74))+10)) = uint8(v99)
															*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+8)) = uint16(v99)
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+4)) = v99
															v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16260496)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = int32(6)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4))) = v100
															v116, v116__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v74, int32(32), v116, v116__h)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 48, 2))) = uint16(v99)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 68, 8))) = int64(-72057594037927932)
															v123 = int32(61)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 1))) = uint8(v123)
															if v109&int32(4096) != 0 {
																v129 = int32(223)
															} else {
																v129 = int32(255)
															}
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+20)) = v129
															v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
															*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+60)) = v132
															*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+52)) = v132
															v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+24)) = v135
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v85))+16)) = v74
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
															v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2320, 4)))
															if v139 == int32(0) {
															} else {
																v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 560, 4)))
																v143 = int32(1)
																if base.Ui32(v143) < base.Ui32(v142-v143) {
																} else {
																	v147 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v139))+512))
																	*(*int32)(unsafe.Add(mBase, uint64(uint32(v139))+512)) = v147 + int32(1)
																}
															}
															v151 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v151
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16262224)
															v155 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)))
															v157 = v155 & int32(-5)
															*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)) = uint16(v157)
															v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 8)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 112, 4))) = v89
															*(*uint8)(unsafe.Add(mBase, uint64(uint32(v74))+108)) = uint8(v151)
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+104)) = v16 + v96
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+100)) = v15 - base.B2i32(v14 != v90) - v70
															*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+84)) = v159
															v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
															if v89 == v169 {
																v171 = int32(17)
															} else {
																v171 = int32(4)
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 124, 4))) = v171
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+120)) = v88
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+116)) = v67
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+96)) = int32(16264000)
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+92)) = int32(16263964)
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16263088)
															v182 = v157 | int32(1)
															*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)) = uint16(v182)
															v185 = v74
														}
														m.G0 = v12 + int32(16)
														return v185
													}
												} else {
													v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+8))
													*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = v60
													v62 = int32(0)
													F_my_error(m, int32(1327), v62, v12)
													mBase = m.M
													v66 = m.ExcPending
													if v66 != 0 {
														return int32(0)
													} else {
														v185 = v62
														m.G0 = v12 + int32(16)
														return v185
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v56 = l1
					v57 = v3
					if v57 != 0 {
						v67 = v56
						v68 = v57
						v69 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 224, 4)))
						v71 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
						v74 = F_alloc_root(m, v72, int32(128))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							m.ExcPending = 0
							m.G0 = v12
							F__ZSt9terminatev(m)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v74 == int32(0) {
								v185 = int32(0)
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2420))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 12, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 24, 4)))
								v90 = int32(0)
								if v14 != 0 {
									v96 = int32(2)
								} else {
									v96 = v90
								}
								v99 = int32(0)
								v100 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 4))) = v100
								*(*uint8)(unsafe.Add(mBase, uint64(uint32(v74))+10)) = uint8(v99)
								*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+8)) = uint16(v99)
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+4)) = v99
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16260496)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = int32(6)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 28, 4))) = v100
								v116, v116__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v74, int32(32), v116, v116__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 48, 2))) = uint16(v99)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 68, 8))) = int64(-72057594037927932)
								v123 = int32(61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 76, 1))) = uint8(v123)
								if v109&int32(4096) != 0 {
									v129 = int32(223)
								} else {
									v129 = int32(255)
								}
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+20)) = v129
								v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+60)) = v132
								*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+52)) = v132
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+24)) = v135
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v85))+16)) = v74
								v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 48, 4)))
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2320, 4)))
								if v139 == int32(0) {
								} else {
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 560, 4)))
									v143 = int32(1)
									if base.Ui32(v143) < base.Ui32(v142-v143) {
									} else {
										v147 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v139))+512))
										*(*int32)(unsafe.Add(mBase, uint64(uint32(v139))+512)) = v147 + int32(1)
									}
								}
								v151 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 80, 4))) = v151
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16262224)
								v155 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)))
								v157 = v155 & int32(-5)
								*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)) = uint16(v157)
								v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(8))), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 112, 4))) = v89
								*(*uint8)(unsafe.Add(mBase, uint64(uint32(v74))+108)) = uint8(v151)
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+104)) = v16 + v96
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+100)) = v15 - base.B2i32(v14 != v90) - v70
								*(*int64)(unsafe.Add(mBase, uint64(uint32(v74))+84)) = v159
								v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
								if v89 == v169 {
									v171 = int32(17)
								} else {
									v171 = int32(4)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 124, 4))) = v171
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+120)) = v88
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+116)) = v67
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+96)) = int32(16264000)
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74))+92)) = int32(16263964)
								*(*int32)(unsafe.Add(mBase, uint64(uint32(v74)))) = int32(16263088)
								v182 = v157 | int32(1)
								*(*uint16)(unsafe.Add(mBase, uint64(uint32(v74))+68)) = uint16(v182)
								v185 = v74
							}
							m.G0 = v12 + int32(16)
							return v185
						}
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+8))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = v60
						v62 = int32(0)
						F_my_error(m, int32(1327), v62, v12)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							v185 = v62
							m.G0 = v12 + int32(16)
							return v185
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX23resolve_optimizer_hintsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v247 int64
	_ = v247
	var v250 int64
	_ = v250
	var v255 int32
	_ = v255
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v319 int64
	_ = v319
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v332 int64
	_ = v332
	var v335 int64
	_ = v335
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v363 int64
	_ = v363
	var v366 int64
	_ = v366
	var v369 int32
	_ = v369
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v486 int64
	_ = v486
	var v489 int64
	_ = v489
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v505 int64
	_ = v505
	var v506 int64
	_ = v506
	var v514 int64
	_ = v514
	var v515 int64
	_ = v515
	var v517 int64
	_ = v517
	var v521 int64
	_ = v521
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int64
	_ = v533
	var v534 int64
	_ = v534
	var v542 int64
	_ = v542
	var v543 int64
	_ = v543
	var v545 int64
	_ = v545
	var v549 int64
	_ = v549
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v598 int32
	_ = v598
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v766 int32
	_ = v766
	var v781 int64
	_ = v781
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v810 int64
	_ = v810
	var v811 int64
	_ = v811
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v829 int32
	_ = v829
	var v831 int64
	_ = v831
	var v832 int64
	_ = v832
	var v834 int64
	_ = v834
	var v838 int64
	_ = v838
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v868 int32
	_ = v868
	var v874 int32
	_ = v874
	var v878 int64
	_ = v878
	var v881 int64
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v909 int32
	_ = v909
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v972, v972__h uint64
	_, _ = v972, v972__h
	var v983 int64
	_ = v983
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v996 int64
	_ = v996
	var v1003 int32
	_ = v1003
	var v1004 int64
	_ = v1004
	var v1011 int64
	_ = v1011
	var v1014 int64
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1033 int64
	_ = v1033
	var v1039 int64
	_ = v1039
	var v1045 int32
	_ = v1045
	var v1046 int64
	_ = v1046
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1083 int32
	_ = v1083
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1096 int32
	_ = v1096
	var v1102 int32
	_ = v1102
	var v1105 int32
	_ = v1105
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1132 int32
	_ = v1132
	var v1133, v1133__h uint64
	_, _ = v1133, v1133__h
	var v1136 int32
	_ = v1136
	var v1141 int32
	_ = v1141
	var v1149 int32
	_ = v1149
	var v1174 int32
	_ = v1174
	var v1177 int32
	_ = v1177
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1209 int64
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1216 int32
	_ = v1216
	var v1227 int32
	_ = v1227
	var v1251 int32
	_ = v1251
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1283 int64
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1289 int64
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1295 int64
	_ = v1295
	var v1297 int32
	_ = v1297
	var v1301 int64
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1308 int32
	_ = v1308
	var v1339 int32
	_ = v1339
	var v1348 int32
	_ = v1348
	var v1357 int32
	_ = v1357
	var v1376 int32
	_ = v1376
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1383 int32
	_ = v1383
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1397 int32
	_ = v1397
	var v1423 int32
	_ = v1423
	var v1424, v1424__h uint64
	_, _ = v1424, v1424__h
	var v1430 int32
	_ = v1430
	var v1438 int32
	_ = v1438
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1498 int64
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1505 int32
	_ = v1505
	var v1521 int32
	_ = v1521
	var v1543 int32
	_ = v1543
	var v1547 int32
	_ = v1547
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int64
	_ = v1572
	var v1574 int32
	_ = v1574
	var v1578 int64
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1584 int64
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1590 int64
	_ = v1590
	var v1595 int32
	_ = v1595
	var v1626 int32
	_ = v1626
	var v1629 int32
	_ = v1629
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1668 int32
	_ = v1668
	var v1690 int32
	_ = v1690
	var v1702 int32
	_ = v1702
	var v1704 int64
	_ = v1704
	var v1710 int32
	_ = v1710
	var v1716 int32
	_ = v1716
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1742 int64
	_ = v1742
	var v1747 int32
	_ = v1747
	var v1748 int64
	_ = v1748
	var v1755 int64
	_ = v1755
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1768 int32
	_ = v1768
	var v1770 int32
	_ = v1770
	var v1776 int32
	_ = v1776
	var v1800 int32
	_ = v1800
	var v1801 int32
	_ = v1801
	var v1802 int64
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1808 int64
	_ = v1808
	var v1815 int64
	_ = v1815
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1828 int32
	_ = v1828
	var v1871 int32
	_ = v1871
	var v1873 int32
	_ = v1873
	var v1875 int64
	_ = v1875
	var v1881 int64
	_ = v1881
	var v1882 int64
	_ = v1882
	var v1884 int64
	_ = v1884
	var v1888 int64
	_ = v1888
	var v1922 int32
	_ = v1922
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1940 int32
	_ = v1940
	var v1944 int32
	_ = v1944
	var v1947 int32
	_ = v1947
	var v1956 int32
	_ = v1956
	var v1959 int32
	_ = v1959
	var v1962 int32
	_ = v1962
	var v1965 int32
	_ = v1965
	var v1969 int32
	_ = v1969
	var v1971 int32
	_ = v1971
	var v1973 int32
	_ = v1973
	var v1974 int32
	_ = v1974
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1981 int32
	_ = v1981
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1993 int32
	_ = v1993
	var v1994 int32
	_ = v1994
	var v1996 int32
	_ = v1996
	var v2004 int32
	_ = v2004
	var v2005 int32
	_ = v2005
	var v2008 int32
	_ = v2008
	var v2011 int32
	_ = v2011
	var v2014 int32
	_ = v2014
	var v2015 int32
	_ = v2015
	var v2018 int32
	_ = v2018
	var v2024 int32
	_ = v2024
	var v2028 int32
	_ = v2028
	var v2029 int64
	_ = v2029
	var v2034 int32
	_ = v2034
	var v2037 int32
	_ = v2037
	var v2040 int32
	_ = v2040
	var v2043 int32
	_ = v2043
	var v2046 int32
	_ = v2046
	var v2047 int32
	_ = v2047
	var v2048 int32
	_ = v2048
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2057 int32
	_ = v2057
	var v2059 int32
	_ = v2059
	var v2072 int32
	_ = v2072
	var v2074 int32
	_ = v2074
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2085 int32
	_ = v2085
	var v2091 int32
	_ = v2091
	var v2093 int32
	_ = v2093
	var v2096 int32
	_ = v2096
	var v2106 int32
	_ = v2106
	var v2111 int32
	_ = v2111
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2116 int32
	_ = v2116
	var v2119 int32
	_ = v2119
	var v2125 int32
	_ = v2125
	var v2137 int32
	_ = v2137
	var v2139 int32
	_ = v2139
	var v2145 int32
	_ = v2145
	var v2150 int32
	_ = v2150
	var v2163 int32
	_ = v2163
	var v2169 int32
	_ = v2169
	var v2171 int32
	_ = v2171
	var v2173 int32
	_ = v2173
	var v2176 int32
	_ = v2176
	var v2183 int32
	_ = v2183
	var v2191 int32
	_ = v2191
	var v2198 int32
	_ = v2198
	var v2205 int32
	_ = v2205
	var v2210 int32
	_ = v2210
	var v2212 int32
	_ = v2212
	var v2213 int32
	_ = v2213
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2217 int32
	_ = v2217
	var v2218 int32
	_ = v2218
	var v2219 int32
	_ = v2219
	var v2220 int32
	_ = v2220
	var v2225 int32
	_ = v2225
	var v2231 int32
	_ = v2231
	var v2248 int32
	_ = v2248
	var v2259 int32
	_ = v2259
	var v2270 int32
	_ = v2270
	var v2274 int32
	_ = v2274
	var v2285 int32
	_ = v2285
	var v2287 int32
	_ = v2287
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2304 int32
	_ = v2304
	var v2308 int32
	_ = v2308
	var v2313 int32
	_ = v2313
	var v2315 int32
	_ = v2315
	var v2321 int32
	_ = v2321
	var v2322 int32
	_ = v2322
	var v2334 int32
	_ = v2334
	var v2336 int32
	_ = v2336
	var v2337 int32
	_ = v2337
	var v2342 int32
	_ = v2342
	var v2346 int32
	_ = v2346
	var v2354 int32
	_ = v2354
	var v2355 int32
	_ = v2355
	var v2359 int32
	_ = v2359
	var v2364 int32
	_ = v2364
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2372 int32
	_ = v2372
	var v2374 int32
	_ = v2374
	var v2381 int64
	_ = v2381
	var v2384 int64
	_ = v2384
	var v2390 int64
	_ = v2390
	var v2391 int32
	_ = v2391
	var v2393 int32
	_ = v2393
	var v2398 int32
	_ = v2398
	var v2400 int32
	_ = v2400
	var v2402 int32
	_ = v2402
	var v2404 int32
	_ = v2404
	var v2410 int32
	_ = v2410
	var v2413 int32
	_ = v2413
	var v2424 int32
	_ = v2424
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2466 int64
	_ = v2466
	var v2474 int64
	_ = v2474
	var v2480 int64
	_ = v2480
	var v2493 int64
	_ = v2493
	var v2502 int64
	_ = v2502
	var v2514 int64
	_ = v2514
	var v2516 int32
	_ = v2516
	var v2549 int64
	_ = v2549
	var v2550 int32
	_ = v2550
	var v2551 int32
	_ = v2551
	var v2552 int32
	_ = v2552
	var v2553 int32
	_ = v2553
	var v2560 int32
	_ = v2560
	var v2564 int32
	_ = v2564
	var v2568 int32
	_ = v2568
	var v2569 int32
	_ = v2569
	var v2570 int32
	_ = v2570
	var v2571 int32
	_ = v2571
	var v2574 int32
	_ = v2574
	var v2575 int32
	_ = v2575
	var v2577 int32
	_ = v2577
	var v2578 int32
	_ = v2578
	var v2584 int32
	_ = v2584
	var v2585 int32
	_ = v2585
	var v2586 int32
	_ = v2586
	var v2587 int32
	_ = v2587
	var v2589 int64
	_ = v2589
	var v2591, v2591__h uint64
	_, _ = v2591, v2591__h
	var v2609 int32
	_ = v2609
	var v2610 int64
	_ = v2610
	var v2615 int32
	_ = v2615
	var v2619 int32
	_ = v2619
	var v2623 int32
	_ = v2623
	var v2625 int64
	_ = v2625
	var v2628 int64
	_ = v2628
	var v2632 int32
	_ = v2632
	var v2642 int32
	_ = v2642
	var v2645 int32
	_ = v2645
	var v2648 int32
	_ = v2648
	var v2649 int32
	_ = v2649
	var v2650 int32
	_ = v2650
	var v2652 int32
	_ = v2652
	var v2659 int32
	_ = v2659
	var v2662 int32
	_ = v2662
	var v2665 int32
	_ = v2665
	var v2666 int32
	_ = v2666
	var v2668 int32
	_ = v2668
	var v2671 int32
	_ = v2671
	var v2672 int32
	_ = v2672
	var v2673 int32
	_ = v2673
	var v2676 int32
	_ = v2676
	var v2679 int32
	_ = v2679
	var v2682 int32
	_ = v2682
	var v2683 int32
	_ = v2683
	var v2684 int32
	_ = v2684
	var v2687 int32
	_ = v2687
	var v2697 int32
	_ = v2697
	var v2698 int32
	_ = v2698
	var v2699 int32
	_ = v2699
	var v2701 int32
	_ = v2701
	var v2709 int32
	_ = v2709
	var v2710 int32
	_ = v2710
	var v2717 int32
	_ = v2717
	var v2718 int32
	_ = v2718
	var v2725 int32
	_ = v2725
	var v2726 int32
	_ = v2726
	var v2731 int32
	_ = v2731
	var v2736 int32
	_ = v2736
	var v2739 int32
	_ = v2739
	var v2742 int32
	_ = v2742
	var v2743 int32
	_ = v2743
	var v2745 int32
	_ = v2745
	var v2749 int32
	_ = v2749
	var v2755 int32
	_ = v2755
	var v2758 int32
	_ = v2758
	var v2761 int32
	_ = v2761
	var v2762 int32
	_ = v2762
	var v2764 int32
	_ = v2764
	var v2767 int32
	_ = v2767
	var v2768 int32
	_ = v2768
	var v2771 int32
	_ = v2771
	var v2774 int32
	_ = v2774
	var v2777 int32
	_ = v2777
	var v2778 int32
	_ = v2778
	var v2779 int32
	_ = v2779
	var v2782 int32
	_ = v2782
	var v2792 int32
	_ = v2792
	var v2793 int32
	_ = v2793
	var v2794 int32
	_ = v2794
	var v2796 int32
	_ = v2796
	var v2804 int32
	_ = v2804
	var v2805 int32
	_ = v2805
	var v2808 int32
	_ = v2808
	var v2811 int32
	_ = v2811
	var v2812 int32
	_ = v2812
	var v2815 int32
	_ = v2815
	var v2818 int32
	_ = v2818
	var v2819 int32
	_ = v2819
	var v2824 int32
	_ = v2824
	var v2829 int32
	_ = v2829
	var v2832 int32
	_ = v2832
	var v2835 int32
	_ = v2835
	var v2836 int32
	_ = v2836
	var v2838 int32
	_ = v2838
	var v2842 int32
	_ = v2842
	var v2845 int32
	_ = v2845
	var v2849 int32
	_ = v2849
	var v2851 int32
	_ = v2851
	var v2855 int32
	_ = v2855
	var v2856 int32
	_ = v2856
	var v2862 int32
	_ = v2862
	var v2866 int32
	_ = v2866
	var v2869 int32
	_ = v2869
	var v2872 int32
	_ = v2872
	var v2873 int32
	_ = v2873
	var v2874 int32
	_ = v2874
	var v2877 int32
	_ = v2877
	var v2887 int32
	_ = v2887
	var v2888 int32
	_ = v2888
	var v2889 int32
	_ = v2889
	var v2891 int32
	_ = v2891
	var v2899 int32
	_ = v2899
	var v2900 int32
	_ = v2900
	var v2903 int64
	_ = v2903
	var v2907 int32
	_ = v2907
	var v2909 int32
	_ = v2909
	var v2910 int32
	_ = v2910
	var v2911 int32
	_ = v2911
	var v2918 int32
	_ = v2918
	var v2943 int32
	_ = v2943
	var v2944 int32
	_ = v2944
	var v2946 int32
	_ = v2946
	var v2947 int32
	_ = v2947
	var v2953 int32
	_ = v2953
	var v2954 int32
	_ = v2954
	var v2955 int32
	_ = v2955
	var v2959 int32
	_ = v2959
	var v2969 int32
	_ = v2969
	var v2970 int32
	_ = v2970
	var v2971 int32
	_ = v2971
	var v2972 int32
	_ = v2972
	var v2974 int32
	_ = v2974
	var v2982 int32
	_ = v2982
	var v2983 int32
	_ = v2983
	var v2986 int32
	_ = v2986
	var v2987 int32
	_ = v2987
	var v2988 int32
	_ = v2988
	var v2992 int32
	_ = v2992
	var v3002 int32
	_ = v3002
	var v3003 int32
	_ = v3003
	var v3004 int32
	_ = v3004
	var v3006 int32
	_ = v3006
	var v3014 int32
	_ = v3014
	var v3015 int32
	_ = v3015
	var v3018 int64
	_ = v3018
	var v3020 int64
	_ = v3020
	var v3022 int32
	_ = v3022
	var v3024 int32
	_ = v3024
	var v3025 int32
	_ = v3025
	var v3031 int32
	_ = v3031
	var v3035 int32
	_ = v3035
	var v3041 int32
	_ = v3041
	var v3043 int32
	_ = v3043
	var v3044 int32
	_ = v3044
	var v3046 int32
	_ = v3046
	var v3050 int32
	_ = v3050
	var v3058 int32
	_ = v3058
	var v3059 int32
	_ = v3059
	var v3060 int32
	_ = v3060
	var v3074 int32
	_ = v3074
	var v3092 int32
	_ = v3092
	var v3093 int32
	_ = v3093
	var v3095 int32
	_ = v3095
	var v3096 int32
	_ = v3096
	var v3102 int32
	_ = v3102
	var v3103 int32
	_ = v3103
	var v3104 int32
	_ = v3104
	var v3108 int32
	_ = v3108
	var v3118 int32
	_ = v3118
	var v3119 int32
	_ = v3119
	var v3120 int32
	_ = v3120
	var v3121 int32
	_ = v3121
	var v3123 int32
	_ = v3123
	var v3131 int32
	_ = v3131
	var v3132 int32
	_ = v3132
	var v3135 int32
	_ = v3135
	var v3136 int32
	_ = v3136
	var v3137 int32
	_ = v3137
	var v3141 int32
	_ = v3141
	var v3151 int32
	_ = v3151
	var v3152 int32
	_ = v3152
	var v3153 int32
	_ = v3153
	var v3155 int32
	_ = v3155
	var v3163 int32
	_ = v3163
	var v3164 int32
	_ = v3164
	var v3167 int64
	_ = v3167
	var v3169 int64
	_ = v3169
	var v3176 int32
	_ = v3176
	var v3178 int32
	_ = v3178
	var v3179 int32
	_ = v3179
	var v3185 int32
	_ = v3185
	var v3188 int32
	_ = v3188
	var v3194 int32
	_ = v3194
	var v3196 int32
	_ = v3196
	var v3197 int32
	_ = v3197
	var v3199 int32
	_ = v3199
	var v3203 int32
	_ = v3203
	var v3209 int32
	_ = v3209
	var v3235 int32
	_ = v3235
	var v3238 int32
	_ = v3238
	var v3239 int32
	_ = v3239
	var v3244 int64
	_ = v3244
	var v3245 int64
	_ = v3245
	var v3255 int32
	_ = v3255
	var v3259 int32
	_ = v3259
	var v3287 int32
	_ = v3287
	var v3288 int64
	_ = v3288
	var v3296 int32
	_ = v3296
	var v3324 int64
	_ = v3324
	var v3358 int32
	_ = v3358
	var v3360 int32
	_ = v3360
	var v3363 int32
	_ = v3363
	var v3366 int32
	_ = v3366
	var v3369 int32
	_ = v3369
	var v3374 int32
	_ = v3374
	var v3377 int32
	_ = v3377
	var v3380 int32
	_ = v3380
	var v3385 int32
	_ = v3385
	var v3388 int32
	_ = v3388
	var v3389 int32
	_ = v3389
	var v3392 int32
	_ = v3392
	var v3395 int32
	_ = v3395
	var v3401 int32
	_ = v3401
	var v3404 int32
	_ = v3404
	var v3406 int64
	_ = v3406
	var v3407 int64
	_ = v3407
	var v3415 int64
	_ = v3415
	var v3418 int64
	_ = v3418
	var v3422 int32
	_ = v3422
	var v3423 int64
	_ = v3423
	var v3429 int32
	_ = v3429
	var v3433 int32
	_ = v3433
	var v3436 int32
	_ = v3436
	var v3442 int32
	_ = v3442
	var v3445 int32
	_ = v3445
	var v3450 int32
	_ = v3450
	var v3451 int32
	_ = v3451
	var v3453 int64
	_ = v3453
	var v3458 int64
	_ = v3458
	var v3461 int64
	_ = v3461
	var v3465 int32
	_ = v3465
	var v3469 int32
	_ = v3469
	var v3472 int32
	_ = v3472
	var v3478 int32
	_ = v3478
	var v3481 int32
	_ = v3481
	var v3486 int32
	_ = v3486
	var v3487 int32
	_ = v3487
	var v3489 int64
	_ = v3489
	var v3494 int64
	_ = v3494
	var v3497 int64
	_ = v3497
	var v3502 int32
	_ = v3502
	var v3505 int32
	_ = v3505
	var v3511 int32
	_ = v3511
	var v3514 int32
	_ = v3514
	var v3519 int32
	_ = v3519
	var v3520 int32
	_ = v3520
	var v3521 int64
	_ = v3521
	var v3526 int64
	_ = v3526
	var v3529 int64
	_ = v3529
	var v3540 int32
	_ = v3540
	var v3565 int32
	_ = v3565
	var v3573 int32
	_ = v3573
	var v3583 int32
	_ = v3583
	var v3587 int32
	_ = v3587
	var v3590 int32
	_ = v3590
	var v3594 int32
	_ = v3594
	var v3597 int32
	_ = v3597
	var v3615 int32
	_ = v3615
	var v3619 int32
	_ = v3619
	var v3626 int32
	_ = v3626
	var v3644 int32
	_ = v3644
	var v3648 int32
	_ = v3648
	var v3673 int32
	_ = v3673
	var v3684 int32
	_ = v3684
	var v3685 int64
	_ = v3685
	var v3690 int32
	_ = v3690
	var v3691 int32
	_ = v3691
	var v3694 int32
	_ = v3694
	var v3697 int32
	_ = v3697
	var v3702 int32
	_ = v3702
	var v3703 int32
	_ = v3703
	var v3706 int32
	_ = v3706
	var v3707 int32
	_ = v3707
	var v3708 int32
	_ = v3708
	var v3710 int32
	_ = v3710
	var v3712 int32
	_ = v3712
	var v3714 int32
	_ = v3714
	var v3716 int32
	_ = v3716
	var v3718 int32
	_ = v3718
	var v3726 int32
	_ = v3726
	var v3744 int32
	_ = v3744
	var v3748 int32
	_ = v3748
	var v3755 int32
	_ = v3755
	var v3756 int32
	_ = v3756
	var v3757 int32
	_ = v3757
	var v3758 int32
	_ = v3758
	var v3766 int32
	_ = v3766
	var v3776 int32
	_ = v3776
	var v3794 int32
	_ = v3794
	var v3796 int32
	_ = v3796
	var v3797 int32
	_ = v3797
	var v3799 int32
	_ = v3799
	var v3801 int32
	_ = v3801
	var v3803 int32
	_ = v3803
	var v3805 int32
	_ = v3805
	var v3807 int32
	_ = v3807
	v2 = int32(0)
	v30 = m.G0
	v32 = v30 + int32(-64)
	m.G0 = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4))) = int32(16782440)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 4)))
	if v37 == int32(5) {
		v62 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 60, 4))) = v62
	v65 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v32))+36)) = uint8(v65)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+24)) = l0
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+32)) = v30 + int32(-24)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+28)) = v30 + int32(-4)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4780, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v75 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 9964, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	if v41 == int32(3) {
		v62 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v44 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+20))
	v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v40))+8))
	if v44 == v45 {
		v62 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v48 = v30 + int32(-24)
	v49 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+20))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+16))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+4)) = v51
	v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+24))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v53
	v55 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v40))+8))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+20)) = v55
	v57 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v40))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+16)) = v57
	v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v40))+12))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+24)) = v59
	goto L5
L5:
	;
	v61 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v36))+uint64(_consts[660])))
	v62 = v61
	goto L1
L6:
	;
	v76 = l0
	v77 = v75
	v94 = v32
	v98 = v74
	goto L9
L7:
	;
	v3758 = l0
	v3766 = v62
	v3776 = v32
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3758)), 4784, 4))) = v3758 + int32(4780)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3758))+uint64(_consts[1062]))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3758)), 4788, 4))) = int32(0)
	if v3766 != 0 {
		goto L772
	} else {
		goto L773
	}
L9:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 640, 4)))
	if v105 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v3757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3744)), 60, 4)))
	v3758 = v3726
	v3766 = v3757
	v3776 = v3744
	goto L8
L11:
	;
	goto L14
L12:
	;
	v3726 = v76
	v3744 = v94
	v3748 = v98
	goto L13
L13:
	;
	v3755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3748)), 0, 4)))
	v3756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3755)), 4, 4)))
	if v3756 != 0 {
		v76 = v3726
		v77 = v3756
		v94 = v3744
		v98 = v3755
		goto L9
	} else {
		goto L771
	}
L14:
	;
	v107 = v94 + int32(12)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2420, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4))) = v77
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v107))+4)) = v110
	v113 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v77))+640))
	v114 = F__Z12get_qb_hintsP13Parse_context(m, v107)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		v3673 = v94
		goto L16
	} else {
		goto L18
	}
L15:
	;
	v3726 = v3626
	v3744 = v3644
	v3748 = v3648
	goto L13
L16:
	;
	v3684 = int32(m.ExcTag)
	v3685 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3673
	v3690 = v3673 + int32(24)
	v3691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3690)), 12, 1))))
	if v3691 != int32(1) {
		goto L763
	} else {
		goto L764
	}
L17:
	;
	goto L15
L18:
	;
	if v114 == int32(0) {
		v3626 = v76
		v3644 = v94
		v3648 = v98
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if v118 != int32(18586424) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v121 = v76
	v129 = v107
	v139 = v94
	v143 = v98
	v146 = v118
	goto L23
L21:
	;
	v3597 = v76
	v3615 = v94
	v3619 = v98
	goto L22
L22:
	;
	v3626 = v3597
	v3644 = v3615
	v3648 = v3619
	goto L17
L23:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 88, 4)))
	if v151 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v3597 = v3565
	v3615 = v3583
	v3619 = v3587
	goto L22
L25:
	;
	v3594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3590)), 0, 4)))
	if v3594 != int32(18586424) {
		v121 = v3565
		v129 = v3573
		v139 = v3583
		v143 = v3587
		v146 = v3594
		goto L23
	} else {
		goto L762
	}
L26:
	;
	v626 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+12))
	if v626 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L27:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 100, 4)))
	if v154 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 140, 1))))
	v158 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+112))
	v159 = int32(0)
	v161 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+124))
	if (v157|(base.B2i32(v158 == v159)|base.B2i32(v161 == v159)))&int32(1) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 156, 1))))
	if v168&int32(1) != 0 {
		goto L26
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 168, 4)))
	if v171 == int32(0) {
		goto L26
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	v175 = m.G0
	v177 = v175 - int32(32)
	m.G0 = v177
	v179 = int32(1)
	v182 = v150 + int32(80)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 8, 4)))
	switch v183 - int32(256) {
	case 0:
		goto L44
	case 1:
		v197 = v179
		v198 = v179
		goto L35
	case 2:
		goto L43
	case 3:
		v195 = v179
		goto L36
	default:
		v598 = v179
		goto L34
	case 22:
		goto L42
	case 23:
		goto L41
	case 24:
		goto L40
	case 25:
		goto L39
	case 26:
		goto L38
	case 27:
		goto L37
	}
L34:
	;
	m.G0 = v177 + int32(32)
	if v598 == int32(0) {
		v3565 = v121
		v3573 = v129
		v3583 = v139
		v3587 = v143
		v3590 = v146
		goto L25
	} else {
		goto L145
	}
L35:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 32, 4)))
	if v199 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L36:
	;
	v197 = int32(0)
	v198 = v195
	goto L35
L37:
	;
	v195 = int32(15)
	goto L36
L38:
	;
	v197 = v179
	v198 = int32(15)
	goto L35
L39:
	;
	v195 = int32(14)
	goto L36
L40:
	;
	v197 = v179
	v198 = int32(14)
	goto L35
L41:
	;
	v195 = int32(13)
	goto L36
L42:
	;
	v197 = v179
	v198 = int32(13)
	goto L35
L43:
	;
	v187 = int32(0)
	v197 = v187
	v198 = v187
	goto L35
L44:
	;
	v197 = v179
	v198 = int32(0)
	goto L35
L45:
	;
	v598 = int32(0)
	goto L34
L46:
	;
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 24, 8)))
	v534 = base.I64_extend_i32_u(v198)
	if base.I32_wrap_i64(int64(base.Ui64(v533)>>(uint(v534)%64)))&int32(1) == int32(0) {
		goto L137
	} else {
		goto L138
	}
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 8))) = int64(0)
	v355 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, v129, v177+int32(20), v198, v197)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L87
	}
L48:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 44, 4)))
	if v202 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 60, 1))))
	if v205 != 0 {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+36))
	v208 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+40))
	if base.Ui32(v208) < base.Ui32(int32(2)) {
		v221 = v208
		v222 = v207
		v223 = int32(0)
		goto L51
	} else {
		goto L52
	}
L51:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 29, 1))) = uint8(v223)
	v225 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v177))+28)) = uint8(v225)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+24)) = v221
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+20)) = v222
	v233 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v177+int32(12), v206, v177+int32(20))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L56
	}
L52:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v211 == int32(96) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v221 = v208 - int32(2)
	v222 = v207 + int32(1)
	v223 = v211
	goto L51
L54:
	;
	if v211 == int32(34) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v221 = v208
	v222 = v207
	v223 = int32(0)
	goto L51
L56:
	;
	if v233 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v177))+12)) = int64(0)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v239 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, v129, v177+int32(12), v198, v197)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L60
	}
L60:
	;
	if v239 == int32(0) {
		goto L45
	} else {
		goto L61
	}
L61:
	;
	v243 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v182))+48))
	if v243 == int32(18586424) {
		goto L46
	} else {
		goto L62
	}
L62:
	;
	v247 = base.I64_extend_i32_u(v198)
	v250 = int64(1) << (uint(v247) % 64)
	v255 = v243
	goto L63
L63:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 4, 4)))
	if base.Ui32(v282) < base.Ui32(int32(2)) {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	goto L45
L65:
	;
	v299 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v177))+29)) = uint8(v298)
	v301 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v177))+28)) = uint8(v301)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+24)) = v297
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+20)) = v296
	v309 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v177+int32(4), v299, v177+int32(20))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L72
	}
L66:
	;
	v296 = v281
	v297 = v282
	v298 = int32(0)
	goto L65
L67:
	;
	goto L68
L68:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if v286 == int32(96) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v296 = v281 + int32(1)
	v297 = v282 - int32(2)
	v298 = v286
	goto L65
L70:
	;
	if v286 == int32(34) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v296 = v281
	v297 = v282
	v298 = int32(0)
	goto L65
L72:
	;
	if v309 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v177))+4)) = int64(0)
	goto L75
L74:
	;
	goto L75
L75:
	;
	v315 = F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb(m, v129, v177+int32(4), v239)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L76
	}
L76:
	;
	if v315 == int32(0) {
		goto L45
	} else {
		goto L77
	}
L77:
	;
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v319)>>(uint(v247)%64)))&int32(1) != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v348 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v255))))
	if v348 != int32(18586424) {
		v255 = v348
		goto L63
	} else {
		goto L86
	}
L79:
	;
	v337 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v343 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v337, int32(4219), v198, v197, v177+int32(12), v177+int32(4), v343, v343)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L85
	}
L80:
	;
	v324 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v315))+12))
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v325)>>(uint(v247)%64)))&int32(1) != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v315))+24)) = v319 | v250
	v332 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v315))+16))
	if v197 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v335 = v332 | v250
	goto L84
L83:
	;
	v335 = v332 & base.I64_rotl(int64(-2), v247)
	goto L84
L84:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v315))+16)) = v335
	goto L78
L85:
	;
	goto L78
L86:
	;
	goto L64
L87:
	;
	if v355 == int32(0) {
		goto L45
	} else {
		goto L88
	}
L88:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 64, 4)))
	if v359 != int32(18586424) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v363 = base.I64_extend_i32_u(v198)
	v366 = int64(1) << (uint(v363) % 64)
	v369 = v359
	goto L92
L90:
	;
	goto L91
L91:
	;
	v505 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 24, 8)))
	v506 = base.I64_extend_i32_u(v198)
	if base.I32_wrap_i64(int64(base.Ui64(v505)>>(uint(v506)%64)))&int32(1) == int32(0) {
		goto L129
	} else {
		goto L130
	}
L92:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 24, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 28, 4)))
	if base.Ui32(v398) < base.Ui32(int32(2)) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L45
L94:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 29, 1))) = uint8(v413)
	v417 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v177))+28)) = uint8(v417)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+24)) = v414
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+20)) = v412
	v425 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v177+int32(12), v415, v177+int32(20))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L101
	}
L95:
	;
	v412 = v397
	v413 = int32(0)
	v414 = v398
	goto L94
L96:
	;
	goto L97
L97:
	;
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	if v402 == int32(96) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v412 = v397 + int32(1)
	v413 = v402
	v414 = v398 - int32(2)
	goto L94
L99:
	;
	if v402 == int32(34) {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	v412 = v397
	v413 = int32(0)
	v414 = v398
	goto L94
L101:
	;
	if v425 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v177))+12)) = int64(0)
	goto L104
L103:
	;
	goto L104
L104:
	;
	v431 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, v129, v177+int32(12), v198, v197)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L105
	}
L105:
	;
	if v431 == int32(0) {
		goto L45
	} else {
		goto L106
	}
L106:
	;
	v435 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v396))))
	v436 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v396))+4))
	if base.Ui32(v436) < base.Ui32(int32(2)) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v453 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v177))+29)) = uint8(v452)
	v455 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v177))+28)) = uint8(v455)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+24)) = v450
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v177))+20)) = v451
	v463 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v177+int32(4), v453, v177+int32(20))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L114
	}
L108:
	;
	v450 = v436
	v451 = v435
	v452 = int32(0)
	goto L107
L109:
	;
	goto L110
L110:
	;
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))))
	if v440 == int32(96) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v450 = v436 - int32(2)
	v451 = v435 + int32(1)
	v452 = v440
	goto L107
L112:
	;
	if v440 == int32(34) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v450 = v436
	v451 = v435
	v452 = int32(0)
	goto L107
L114:
	;
	if v463 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v177))+4)) = int64(0)
	goto L117
L116:
	;
	goto L117
L117:
	;
	v469 = F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb(m, v129, v177+int32(4), v431)
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L118
	}
L118:
	;
	if v469 == int32(0) {
		goto L45
	} else {
		goto L119
	}
L119:
	;
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v473)>>(uint(v363)%64)))&int32(1) != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v502 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v369))))
	if v502 != int32(18586424) {
		v369 = v502
		goto L92
	} else {
		goto L128
	}
L121:
	;
	v491 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v497 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v491, int32(4219), v198, v197, v177+int32(12), v177+int32(4), v497, v497)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L127
	}
L122:
	;
	v478 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v469))+12))
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v479)>>(uint(v363)%64)))&int32(1) != 0 {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v469))+24)) = v473 | v366
	v486 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v469))+16))
	if v197 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v489 = v486 | v366
	goto L126
L125:
	;
	v489 = v486 & base.I64_rotl(int64(-2), v363)
	goto L126
L126:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v469))+16)) = v489
	goto L120
L127:
	;
	goto L120
L128:
	;
	goto L93
L129:
	;
	v514 = int64(1) << (uint(v506) % 64)
	if v197 != 0 {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	goto L131
L131:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v528 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v525, int32(4219), v198, v197, int32(17035252), v528, v528, v528)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L136
	}
L132:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v355))+16)) = v521
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v355))+24)) = v514 | v505
	goto L45
L133:
	;
	v515 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v355))+16))
	v521 = v515 | v514
	goto L132
L134:
	;
	goto L135
L135:
	;
	v517 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v355))+16))
	v521 = v517 & (v514 ^ int64(-1))
	goto L132
L136:
	;
	goto L45
L137:
	;
	v542 = int64(1) << (uint(v534) % 64)
	if v197 != 0 {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	goto L139
L139:
	;
	v553 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v557 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v553, int32(4219), v198, v197, v177+int32(12), v557, v557, v557)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L144
	}
L140:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v239))+16)) = v549
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v239))+24)) = v542 | v533
	goto L45
L141:
	;
	v543 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v239))+16))
	v549 = v543 | v542
	goto L140
L142:
	;
	goto L143
L143:
	;
	v545 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v239))+16))
	v549 = v545 & (v542 ^ int64(-1))
	goto L140
L144:
	;
	goto L45
L145:
	;
	v3626 = v121
	v3644 = v139
	v3648 = v143
	goto L17
L146:
	;
	v1956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 180, 4)))
	if v1956 == int32(0) {
		goto L389
	} else {
		goto L390
	}
L147:
	;
	v629 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+24))
	if v629 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v632 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+36))
	if v632 == int32(0) {
		goto L146
	} else {
		goto L149
	}
L149:
	;
	v635 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+48))
	if v635 == int32(0) {
		goto L146
	} else {
		goto L150
	}
L150:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v150))+64)))
	if v638&int32(1) != 0 {
		goto L146
	} else {
		goto L151
	}
L151:
	;
	v641 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+76))
	if v641 == int32(0) {
		goto L146
	} else {
		goto L152
	}
L152:
	;
	v644 = int32(0)
	v649 = m.G0
	v651 = v649 - int32(48)
	m.G0 = v651
	v655 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+12))
	switch v655 - int32(260) {
	case 0:
		v686 = int32(2)
		v687 = v644
		v688 = v644
		goto L154
	case 1:
		goto L170
	case 2:
		goto L169
	case 3:
		goto L171
	default:
		v1922 = v121
		v1930 = v129
		v1931 = int32(1)
		v1940 = v139
		v1944 = v143
		v1947 = v146
		goto L153
	case 24:
		goto L168
	case 25:
		goto L167
	case 26:
		goto L166
	case 27:
		goto L165
	case 28:
		goto L162
	case 29:
		goto L161
	case 30:
		goto L164
	case 31:
		goto L163
	case 32:
		goto L160
	case 33:
		goto L159
	case 34:
		goto L158
	case 35:
		goto L157
	}
L153:
	;
	m.G0 = v651 + int32(48)
	if v1931 == int32(0) {
		v3565 = v1922
		v3573 = v1930
		v3583 = v1940
		v3587 = v1944
		v3590 = v1947
		goto L25
	} else {
		goto L388
	}
L154:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v690 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+28))
	v691 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+32))
	if base.Ui32(v691) < base.Ui32(int32(2)) {
		v704 = v691
		v705 = v644
		v706 = v690
		goto L172
	} else {
		goto L173
	}
L155:
	;
	v686 = v684
	v687 = int32(1)
	v688 = v644
	goto L154
L156:
	;
	v686 = v682
	v687 = v644
	v688 = v683
	goto L154
L157:
	;
	v682 = int32(21)
	v683 = int32(1)
	goto L156
L158:
	;
	v678 = int32(1)
	v686 = int32(21)
	v687 = v678
	v688 = v678
	goto L154
L159:
	;
	v682 = int32(20)
	v683 = int32(0)
	goto L156
L160:
	;
	v684 = int32(20)
	goto L155
L161:
	;
	v682 = int32(18)
	v683 = int32(0)
	goto L156
L162:
	;
	v684 = int32(18)
	goto L155
L163:
	;
	v682 = int32(19)
	v683 = int32(0)
	goto L156
L164:
	;
	v684 = int32(19)
	goto L155
L165:
	;
	v682 = int32(17)
	v683 = int32(0)
	goto L156
L166:
	;
	v684 = int32(17)
	goto L155
L167:
	;
	v682 = int32(16)
	v683 = int32(0)
	goto L156
L168:
	;
	v684 = int32(16)
	goto L155
L169:
	;
	v684 = int32(4)
	goto L155
L170:
	;
	v682 = int32(3)
	v683 = int32(0)
	goto L156
L171:
	;
	v684 = int32(3)
	goto L155
L172:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 45, 1))) = uint8(v705)
	v708 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v651))+44)) = uint8(v708)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+40)) = v704
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+36)) = v706
	v716 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v651+int32(28), v689, v651+int32(36))
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L177
	}
L173:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 1))))
	if v694 == int32(96) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v704 = v691 - int32(2)
	v705 = v694
	v706 = v690 + int32(1)
	goto L172
L175:
	;
	if v694 == int32(34) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v704 = v691
	v705 = int32(0)
	v706 = v690
	goto L172
L177:
	;
	if v716 != 0 {
		goto L178
	} else {
		goto L179
	}
L178:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v651))+28)) = int64(0)
	goto L180
L179:
	;
	goto L180
L180:
	;
	v720 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v721 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+40))
	v722 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+44))
	if base.Ui32(v722) < base.Ui32(int32(2)) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v651))+45)) = uint8(v737)
	v740 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v651))+44)) = uint8(v740)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+40)) = v736
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+36)) = v738
	v748 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v651+int32(20), v720, v651+int32(36))
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L188
	}
L182:
	;
	v736 = v722
	v737 = int32(0)
	v738 = v721
	goto L181
L183:
	;
	goto L184
L184:
	;
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 1))))
	if v726 == int32(96) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v736 = v722 - int32(2)
	v737 = v726
	v738 = v721 + int32(1)
	goto L181
L186:
	;
	if v726 == int32(34) {
		goto L185
	} else {
		goto L187
	}
L187:
	;
	v736 = v722
	v737 = int32(0)
	v738 = v721
	goto L181
L188:
	;
	if v748 != 0 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v651))+20)) = int64(0)
	goto L191
L190:
	;
	goto L191
L191:
	;
	v754 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, v129, v651+int32(28), v686, v687)
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L193
	}
L192:
	;
	v1922 = v121
	v1930 = v129
	v1931 = int32(0)
	v1940 = v139
	v1944 = v143
	v1947 = v146
	goto L153
L193:
	;
	if v754 == int32(0) {
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v760 = F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb(m, v129, v651+int32(20), v754)
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L195
	}
L195:
	;
	if v760 == int32(0) {
		goto L192
	} else {
		goto L196
	}
L196:
	;
	v766 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+52))
	if (v688^int32(-1))&base.B2i32(v766 != int32(18586424)) == int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	goto L204
L198:
	;
	v874 = v766
	goto L199
L199:
	;
	v878 = base.I64_extend_i32_u(v686)
	v881 = int64(1) << (uint(v878) % 64)
	v882 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 20, 4)))
	v886 = int32(0)
	v889 = v644
	v892 = v644
	v909 = v874
	goto L233
L200:
	;
	v868 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+52))
	if v868 == int32(18586424) {
		goto L192
	} else {
		goto L232
	}
L201:
	;
	v831 = int64(1) << (uint(v811) % 64)
	if v687 != 0 {
		goto L220
	} else {
		goto L221
	}
L202:
	;
	v822 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v822, v821, v686, v687, v651+int32(28), v651+int32(20), int32(0), v150)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L218
	}
L203:
	;
	v810 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 24, 8)))
	v811 = base.I64_extend_i32_u(v686)
	if base.I32_wrap_i64(int64(base.Ui64(v810)>>(uint(v811)%64)))&int32(1) == int32(0) {
		goto L201
	} else {
		goto L217
	}
L204:
	;
	if base.B2i32(base.Ui32(v686-int32(16)) < base.Ui32(int32(5))) == int32(0) {
		goto L203
	} else {
		goto L205
	}
L205:
	;
	goto L208
L206:
	;
	if v806 == int32(0) {
		goto L203
	} else {
		goto L216
	}
L208:
	;
	goto L209
L209:
	;
	v781 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 24, 8)))
	switch v686 - int32(16) {
	case 0:
		goto L210
	default:
		goto L211
	case 4:
		goto L212
	}
L210:
	;
	if v781&int64(655360) == int64(0) {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	v806 = base.I32_wrap_i64(int64(base.Ui64(v781&int64(65536)) >> (uint(int64(16)) % 64)))
	goto L206
L212:
	;
	v806 = base.I32_wrap_i64(int64(base.Ui64(v781&int64(1048576)) >> (uint(int64(20)) % 64)))
	goto L206
L213:
	;
	v804 = base.I32_wrap_i64(int64(base.Ui64(v781&int64(262144)) >> (uint(int64(18)) % 64)))
	goto L215
L214:
	;
	v804 = int32(1)
	goto L215
L215:
	;
	v806 = v804
	goto L206
L216:
	;
	v821 = int32(4240)
	goto L202
L217:
	;
	v821 = int32(4238)
	goto L202
L218:
	;
	goto L200
L219:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+16)) = v838
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+24)) = v810 | v831
	goto L223
L220:
	;
	v832 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+16))
	v838 = v832 | v831
	goto L219
L221:
	;
	goto L222
L222:
	;
	v834 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+16))
	v838 = v834 & (v831 ^ int64(-1))
	goto L219
L223:
	;
	if base.B2i32(base.Ui32(v686-int32(16)) < base.Ui32(int32(5))) == int32(0) {
		goto L200
	} else {
		goto L224
	}
L224:
	;
	switch v686 - int32(16) {
	case 0:
		goto L231
	case 1:
		goto L230
	case 2:
		goto L229
	case 3:
		goto L228
	case 4:
		goto L227
	default:
		v861 = int32(0)
		goto L226
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 12, 4))) = v150
	goto L200
L226:
	;
	v863 = v861
	goto L225
L227:
	;
	v861 = v760 + int32(144)
	goto L226
L228:
	;
	v863 = v760 + int32(128)
	goto L225
L229:
	;
	v863 = v760 + int32(112)
	goto L225
L230:
	;
	v863 = v760 + int32(96)
	goto L225
L231:
	;
	v863 = v760 + int32(80)
	goto L225
L232:
	;
	v874 = v868
	goto L199
L233:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 4, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 0, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 4, 4)))
	if base.Ui32(v916) < base.Ui32(int32(2)) {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L349
L235:
	;
	v933 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v651))+45)) = uint8(v931)
	v935 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v651))+44)) = uint8(v935)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+40)) = v930
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+36)) = v932
	v943 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v651+int32(8), v933, v651+int32(36))
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L242
	}
L236:
	;
	v930 = v916
	v931 = int32(0)
	v932 = v915
	goto L235
L237:
	;
	goto L238
L238:
	;
	v920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 0, 1))))
	if v920 == int32(96) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v930 = v916 - int32(2)
	v931 = v920
	v932 = v915 + int32(1)
	goto L235
L240:
	;
	if v920 == int32(34) {
		goto L239
	} else {
		goto L241
	}
L241:
	;
	v930 = v916
	v931 = int32(0)
	v932 = v915
	goto L235
L242:
	;
	if v943 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v651))+8)) = int64(0)
	goto L245
L244:
	;
	goto L245
L245:
	;
	v949 = F__ZNK9Opt_hints12find_by_nameERK25st_mysql_const_lex_string(m, v760, v651+int32(8))
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L247
	}
L246:
	;
	goto L260
L247:
	;
	if v949 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v988 = v949
	v989 = int32(0)
	goto L246
L249:
	;
	goto L250
L250:
	;
	goto L251
L251:
	;
	v952 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 20, 4)))
	v955 = F_alloc_root(m, v953, int32(64))
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v963 = int32(1)
	if v955 == int32(0) {
		goto L256
	} else {
		goto L257
	}
L253:
	;
	m.ExcPending = 0
	m.G0 = v651
	F__ZSt9terminatev(m)
	mBase = m.M
	v962 = m.ExcPending
	if v962 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L255
	}
L254:
	;
	goto L252
L255:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L256:
	;
	v988 = int32(0)
	v989 = v963
	goto L246
L257:
	;
	goto L258
L258:
	;
	v967 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 0, 4))) = int32(17040716)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 12, 4))) = v760
	v972, v972__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v955, int32(16), v972, v972__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v955))+32)) = v968
	base.Simd_p_v128_store(m, v955, int32(44), v972, v972__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 60, 4))) = int32(0)
	v983 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v651))+8))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v955))+4)) = v983
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v955)))) = int32(17040592)
	v988 = v955
	v989 = v963
	goto L246
L259:
	;
	v1690 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v909))))
	if v1690 != int32(18586424) {
		v886 = v1662
		v889 = v1665
		v892 = v1668
		v909 = v1690
		goto L233
	} else {
		goto L348
	}
L260:
	;
	if base.B2i32(base.Ui32(v686-int32(16)) < base.Ui32(int32(5))) == int32(0) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v996 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v996)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L265
	} else {
		goto L266
	}
L262:
	;
	goto L263
L263:
	;
	v1033 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1033)>>(uint(v878)%64)))&int32(1) != 0 {
		v1075 = int32(4238)
		goto L278
	} else {
		goto L279
	}
L264:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+36)) = v988
	v1030 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v760+int32(32), v651+int32(36))
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L276
	}
L265:
	;
	v1016 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v1016, int32(4239), v686, v687, v651+int32(28), v651+int32(20), v651+int32(8), int32(0))
	mBase = m.M
	v1026 = m.ExcPending
	if v1026 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L275
	}
L266:
	;
	if v688 == int32(0) {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v1003 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v988))+12))
	v1004 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1003)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1004)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L265
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v988))+24)) = v996 | v881
	v1011 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v988))+16))
	if v687 != 0 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	goto L269
L271:
	;
	v1014 = v1011 | v881
	goto L273
L272:
	;
	v1014 = v1011 & base.I64_rotl(int64(-2), v878)
	goto L273
L273:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v988))+16)) = v1014
	if v989 != 0 {
		goto L264
	} else {
		goto L274
	}
L274:
	;
	v1662 = v886
	v1665 = v889
	v1668 = v892
	goto L259
L275:
	;
	v1662 = v886
	v1665 = v889
	v1668 = v892
	goto L259
L276:
	;
	v1662 = v886
	v1665 = v889
	v1668 = v892
	goto L259
L277:
	;
	if v889 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L278:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v1076, v1075, v686, v687, v651+int32(28), v651+int32(20), int32(0), v150)
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L292
	}
L279:
	;
	v1039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1039)>>(uint(v878)%64)))&int32(1) != 0 {
		v1075 = int32(4239)
		goto L278
	} else {
		goto L280
	}
L280:
	;
	if v988 != 0 {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	if v1071 == int32(0) {
		goto L277
	} else {
		goto L291
	}
L282:
	;
	v1045 = v988
	goto L284
L283:
	;
	v1045 = v760
	goto L284
L284:
	;
	v1046 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 24, 8)))
	switch v686 - int32(16) {
	case 0:
		goto L285
	default:
		goto L286
	case 4:
		goto L287
	}
L285:
	;
	if v1046&int64(655360) == int64(0) {
		goto L288
	} else {
		goto L289
	}
L286:
	;
	v1071 = base.I32_wrap_i64(int64(base.Ui64(v1046&int64(65536)) >> (uint(int64(16)) % 64)))
	goto L281
L287:
	;
	v1071 = base.I32_wrap_i64(int64(base.Ui64(v1046&int64(1048576)) >> (uint(int64(20)) % 64)))
	goto L281
L288:
	;
	v1069 = base.I32_wrap_i64(int64(base.Ui64(v1046&int64(262144)) >> (uint(int64(18)) % 64)))
	goto L290
L289:
	;
	v1069 = int32(1)
	goto L290
L290:
	;
	v1071 = v1069
	goto L281
L291:
	;
	v1075 = int32(4241)
	goto L278
L292:
	;
	goto L293
L293:
	;
	goto L192
L294:
	;
	v1656 = v1626 + v892<<(uint(int32(3))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1656)), 4, 1))) = uint8(v989)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1656)))) = v988
	v1662 = v1626
	v1665 = v1629
	v1668 = v892 + int32(1)
	goto L259
L295:
	;
	v1379 = F_alloc_root(m, v883, v1376<<(uint(int32(4))%32))
	mBase = m.M
	v1380 = m.ExcPending
	if v1380 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L328
	}
L296:
	;
	v1091 = F_alloc_root(m, v883, int32(160))
	mBase = m.M
	v1092 = m.ExcPending
	if v1092 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L299
	}
L297:
	;
	goto L298
L298:
	;
	if v889 != v892 {
		goto L322
	} else {
		goto L323
	}
L299:
	;
	if v1091 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v1662 = v886
	v1665 = int32(0)
	v1668 = v892
	goto L259
L301:
	;
	goto L302
L302:
	;
	v1096 = int32(0)
	switch v892 {
	case 0:
		v1626 = v1091
		v1629 = int32(20)
		goto L294
	case 1:
		v1149 = v1096
		goto L304
	default:
		goto L305
	}
L303:
	;
	v1339 = int32(20)
	if v892 == v1339 {
		v1348 = v1091
		v1357 = int32(40)
		v1376 = v1339
		goto L295
	} else {
		goto L321
	}
L304:
	;
	v1174 = (v892 - v1149) & int32(3)
	if v1174 != 0 {
		goto L311
	} else {
		goto L312
	}
L305:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v886-v1091) {
		v1149 = v1096
		goto L304
	} else {
		goto L306
	}
L306:
	;
	v1102 = v892 & int32(-2)
	v1105 = v1091
	v1107 = v1102
	v1108 = v886
	goto L307
L307:
	;
	v1132 = int32(0)
	base.Simd_p_fx0(m, v1108, v1105)
	v1136 = int32(16)
	v1141 = v1107 - int32(2)
	if v1141 != 0 {
		v1105 = v1105 + v1136
		v1107 = v1141
		v1108 = v1108 + v1136
		goto L307
	} else {
		goto L309
	}
L308:
	;
	if v1102 == v892 {
		goto L303
	} else {
		goto L310
	}
L309:
	;
	goto L308
L310:
	;
	v1149 = v1102
	goto L304
L311:
	;
	v1177 = v1149 << (uint(int32(3)) % 32)
	v1182 = v1091 + v1177
	v1184 = v1174
	v1185 = v886 + v1177
	goto L314
L312:
	;
	v1227 = v1149
	goto L313
L313:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1149-v892) {
		goto L303
	} else {
		goto L317
	}
L314:
	;
	v1209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1185)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 8))) = v1209
	v1211 = int32(8)
	v1216 = v1184 - int32(1)
	if v1216 != 0 {
		v1182 = v1182 + v1211
		v1184 = v1216
		v1185 = v1185 + v1211
		goto L314
	} else {
		goto L316
	}
L315:
	;
	v1227 = v1174 + v1149
	goto L313
L316:
	;
	goto L315
L317:
	;
	v1251 = v1227 << (uint(int32(3)) % 32)
	v1256 = v886 + v1251
	v1258 = v892 - v1227
	v1259 = v1091 + v1251
	goto L318
L318:
	;
	v1283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1259)), 0, 8))) = v1283
	v1285 = int32(8)
	v1289 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256+v1285)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1259+v1285)), 0, 8))) = v1289
	v1291 = int32(16)
	v1295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256+v1291)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1259+v1291)), 0, 8))) = v1295
	v1297 = int32(24)
	v1301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256+v1297)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1259+v1297)), 0, 8))) = v1301
	v1303 = int32(32)
	v1308 = v1258 - int32(4)
	if v1308 != 0 {
		v1256 = v1256 + v1303
		v1258 = v1308
		v1259 = v1259 + v1303
		goto L318
	} else {
		goto L320
	}
L319:
	;
	goto L303
L320:
	;
	goto L319
L321:
	;
	v1626 = v1091
	v1629 = v1339
	goto L294
L322:
	;
	v1626 = v886
	v1629 = v889
	goto L294
L323:
	;
	goto L324
L324:
	;
	if v892 <= int32(0) {
		goto L325
	} else {
		goto L326
	}
L325:
	;
	v1626 = v886
	v1629 = v892
	goto L294
L326:
	;
	goto L327
L327:
	;
	v1348 = v886
	v1357 = v892 << (uint(int32(1)) % 32)
	v1376 = v892
	goto L295
L328:
	;
	if v1379 == int32(0) {
		v1662 = v1348
		v1665 = v1376
		v1668 = v892
		goto L259
	} else {
		goto L329
	}
L329:
	;
	v1383 = int32(0)
	if base.Ui32(v892) < base.Ui32(int32(2)) {
		v1438 = v1383
		goto L331
	} else {
		goto L332
	}
L330:
	;
	v1626 = v1379
	v1629 = v1357
	goto L294
L331:
	;
	v1463 = (v892 - v1438) & int32(3)
	if v1463 != 0 {
		goto L338
	} else {
		goto L339
	}
L332:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1348-v1379) {
		v1438 = v1383
		goto L331
	} else {
		goto L333
	}
L333:
	;
	v1391 = v892 & int32(-2)
	v1394 = int32(0)
	v1397 = v1391
	goto L334
L334:
	;
	v1423 = int32(0)
	v1424, v1424__h = base.Simd_p_fx875(m, v1348, v1394)
	base.Simd_p_v128_store(m, v1394+v1379, v1423, v1424, v1424__h)
	v1430 = v1397 - int32(2)
	if v1430 != 0 {
		v1394 = v1394 + int32(16)
		v1397 = v1430
		goto L334
	} else {
		goto L336
	}
L335:
	;
	if v1391 == v892 {
		goto L330
	} else {
		goto L337
	}
L336:
	;
	goto L335
L337:
	;
	v1438 = v1391
	goto L331
L338:
	;
	v1466 = v1438 << (uint(int32(3)) % 32)
	v1471 = v1379 + v1466
	v1473 = v1463
	v1474 = v1348 + v1466
	goto L341
L339:
	;
	v1521 = v1438
	goto L340
L340:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1438-v892) {
		goto L330
	} else {
		goto L344
	}
L341:
	;
	v1498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1474)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 0, 8))) = v1498
	v1500 = int32(8)
	v1505 = v1473 - int32(1)
	if v1505 != 0 {
		v1471 = v1471 + v1500
		v1473 = v1505
		v1474 = v1474 + v1500
		goto L341
	} else {
		goto L343
	}
L342:
	;
	v1521 = v1463 + v1438
	goto L340
L343:
	;
	goto L342
L344:
	;
	v1543 = v1521 << (uint(int32(3)) % 32)
	v1547 = v892 - v1521
	goto L345
L345:
	;
	v1570 = v1543 + v1379
	v1571 = v1348 + v1543
	v1572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570)), 0, 8))) = v1572
	v1574 = int32(8)
	v1578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571+v1574)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570+v1574)), 0, 8))) = v1578
	v1580 = int32(16)
	v1584 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571+v1580)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570+v1580)), 0, 8))) = v1584
	v1586 = int32(24)
	v1590 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1571+v1586)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1570+v1586)), 0, 8))) = v1590
	v1595 = v1547 - int32(4)
	if v1595 != 0 {
		v1543 = v1543 + int32(32)
		v1547 = v1595
		goto L345
	} else {
		goto L347
	}
L346:
	;
	goto L330
L347:
	;
	goto L346
L348:
	;
	goto L234
L349:
	;
	if base.B2i32(base.Ui32(v686-int32(16)) < base.Ui32(int32(5))) == int32(0) {
		goto L192
	} else {
		goto L350
	}
L350:
	;
	if v1668 == int32(0) {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	switch v686 - int32(16) {
	case 0:
		goto L382
	case 1:
		goto L381
	case 2:
		goto L380
	case 3:
		goto L379
	case 4:
		goto L378
	default:
		v1871 = int32(0)
		goto L377
	}
L352:
	;
	v1702 = v760 + int32(32)
	v1704 = int64(1) << (uint(v878) % 64)
	if v687 == int32(0) {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	v1710 = v1662
	v1716 = v1668
	goto L356
L354:
	;
	goto L355
L355:
	;
	v1770 = v1662
	v1776 = v1668
	goto L366
L356:
	;
	v1740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+int32(4))), 0, 1))))
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 0, 4)))
	v1742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1742)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L358
	} else {
		goto L359
	}
L357:
	;
	goto L351
L358:
	;
	if v1740&int32(1) != 0 {
		goto L361
	} else {
		goto L362
	}
L359:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1741))+12))
	v1748 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1748)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L358
	} else {
		goto L360
	}
L360:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1741))+24)) = v1742 | v1704
	v1755 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1741))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1741))+16)) = v1755 & base.I64_rotl(int64(-2), v878)
	goto L358
L361:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+36)) = v1741
	v1763 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v1702, v651+int32(36))
	mBase = m.M
	v1764 = m.ExcPending
	if v1764 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L364
	}
L362:
	;
	goto L363
L363:
	;
	v1768 = v1716 - int32(1)
	if v1768 != 0 {
		v1710 = v1710 + int32(8)
		v1716 = v1768
		goto L356
	} else {
		goto L365
	}
L364:
	;
	goto L363
L365:
	;
	goto L357
L366:
	;
	v1800 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770+int32(4))), 0, 1))))
	v1801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 0, 4)))
	v1802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1801)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1802)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L368
	} else {
		goto L369
	}
L367:
	;
	goto L351
L368:
	;
	if v1800&int32(1) != 0 {
		goto L371
	} else {
		goto L372
	}
L369:
	;
	v1807 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1801))+12))
	v1808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1808)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L368
	} else {
		goto L370
	}
L370:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1801))+24)) = v1802 | v1704
	v1815 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1801))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1801))+16)) = v1815 | v1704
	goto L368
L371:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v651))+36)) = v1801
	v1823 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v1702, v651+int32(36))
	mBase = m.M
	v1824 = m.ExcPending
	if v1824 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L374
	}
L372:
	;
	goto L373
L373:
	;
	v1828 = v1776 - int32(1)
	if v1828 != 0 {
		v1770 = v1770 + int32(8)
		v1776 = v1828
		goto L366
	} else {
		goto L375
	}
L374:
	;
	goto L373
L375:
	;
	goto L367
L376:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1873)), 12, 4))) = v150
	v1875 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1875)>>(uint(v878)%64)))&int32(1) != 0 {
		goto L192
	} else {
		goto L383
	}
L377:
	;
	v1873 = v1871
	goto L376
L378:
	;
	v1871 = v760 + int32(144)
	goto L377
L379:
	;
	v1873 = v760 + int32(128)
	goto L376
L380:
	;
	v1873 = v760 + int32(112)
	goto L376
L381:
	;
	v1873 = v760 + int32(96)
	goto L376
L382:
	;
	v1873 = v760 + int32(80)
	goto L376
L383:
	;
	v1881 = int64(1) << (uint(v878) % 64)
	if v687 != 0 {
		goto L385
	} else {
		goto L386
	}
L384:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+16)) = v1888
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+24)) = v1881 | v1875
	goto L192
L385:
	;
	v1882 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+16))
	v1888 = v1882 | v1881
	goto L384
L386:
	;
	goto L387
L387:
	;
	v1884 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v760))+16))
	v1888 = v1884 & (v1881 ^ int64(-1))
	goto L384
L388:
	;
	v3626 = v1922
	v3644 = v1940
	v3648 = v1944
	goto L17
L389:
	;
	v2034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 232, 4)))
	if v2034 == int32(0) {
		goto L411
	} else {
		goto L412
	}
L390:
	;
	v1959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 192, 4)))
	if v1959 == int32(0) {
		goto L389
	} else {
		goto L391
	}
L391:
	;
	v1962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 204, 4)))
	if v1962 == int32(0) {
		goto L389
	} else {
		goto L392
	}
L392:
	;
	v1965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 216, 4)))
	if v1965 == int32(0) {
		goto L389
	} else {
		goto L393
	}
L393:
	;
	v1969 = m.G0
	v1971 = v1969 - int32(32)
	m.G0 = v1971
	v1973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v1974 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v1976 = v150 + int32(172)
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 24, 4)))
	v1978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1976)), 28, 4)))
	if base.Ui32(v1978) < base.Ui32(int32(2)) {
		v1991 = v1978
		v1992 = int32(0)
		v1993 = v1977
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v1994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1973)), 644, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1971)), 29, 1))) = uint8(v1992)
	v1996 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v1971))+28)) = uint8(v1996)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1971))+24)) = v1991
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1971))+20)) = v1993
	v2004 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v1971+int32(8), v1974, v1971+int32(20))
	mBase = m.M
	v2005 = m.ExcPending
	if v2005 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L399
	}
L395:
	;
	v1981 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1977)), 0, 1))))
	if v1981 == int32(96) {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1991 = v1978 - int32(2)
	v1992 = v1981
	v1993 = v1977 + int32(1)
	goto L394
L397:
	;
	if v1981 == int32(34) {
		goto L396
	} else {
		goto L398
	}
L398:
	;
	v1991 = v1978
	v1992 = int32(0)
	v1993 = v1977
	goto L394
L399:
	;
	if v2004 != 0 {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1971))+8)) = int64(0)
	goto L402
L401:
	;
	goto L402
L402:
	;
	v2008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 4, 4)))
	if v2008 == int32(0) {
		goto L405
	} else {
		goto L406
	}
L403:
	;
	m.G0 = v1971 + int32(32)
	v3565 = v121
	v3573 = v129
	v3583 = v139
	v3587 = v143
	v3590 = v146
	goto L25
L404:
	;
	v2029 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1971))+8))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1994))+4)) = v2029
	goto L403
L405:
	;
	v2011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1994)), 12, 4)))
	v2014 = F__ZNK9Opt_hints12find_by_nameERK25st_mysql_const_lex_string(m, v2011, v1971+int32(8))
	mBase = m.M
	v2015 = m.ExcPending
	if v2015 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L408
	}
L406:
	;
	goto L407
L407:
	;
	v2018 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v2024 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v2018, int32(4219), int32(5), int32(1), v1971+int32(8), v2024, v2024, v2024)
	mBase = m.M
	v2028 = m.ExcPending
	if v2028 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L410
	}
L408:
	;
	if v2014 == int32(0) {
		goto L404
	} else {
		goto L409
	}
L409:
	;
	goto L407
L410:
	;
	goto L403
L411:
	;
	v2642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 284, 4)))
	if v2642 == int32(0) {
		goto L536
	} else {
		goto L537
	}
L412:
	;
	v2037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 244, 4)))
	if v2037 == int32(0) {
		goto L411
	} else {
		goto L413
	}
L413:
	;
	v2040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 256, 4)))
	if v2040 == int32(0) {
		goto L411
	} else {
		goto L414
	}
L414:
	;
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 268, 4)))
	if v2043 == int32(0) {
		goto L411
	} else {
		goto L415
	}
L415:
	;
	v2046 = m.G0
	v2047 = int32(16)
	v2048 = v2046 - v2047
	m.G0 = v2048
	v2051 = v150 + int32(220)
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 28, 4)))
	v2053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 8, 4))) = v2052 + v2053
	v2057 = v2048 + int32(8)
	v2059 = v2048 + int32(12)
	v2072 = m.G0
	v2074 = v2072 - v2047
	if v2057 == int32(0) {
		goto L420
	} else {
		goto L421
	}
L416:
	;
	v2550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2048)), 12, 4)))
	if v2550 != 0 {
		goto L516
	} else {
		goto L517
	}
L417:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2059)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2516)), 0, 4))) = v2052
	v2549 = int64(0)
	goto L416
L418:
	;
	if v2176&int32(255) == int32(45) {
		goto L437
	} else {
		goto L438
	}
L419:
	;
	v2169 = v2074 + int32(12)
	v2171 = v2091
	v2173 = v2093
	v2176 = v2096
	v2183 = v2091 + int32(65535)
	goto L418
L420:
	;
	v2078 = v2074 + int32(12)
	v2079 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052)), 0, 1))))
	if v2079 == int32(0) {
		v2516 = v2078
		goto L417
	} else {
		goto L423
	}
L421:
	;
	goto L422
L422:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 0, 4)))
	if base.Ui32(v2116) <= base.Ui32(v2052) {
		v2150 = v2052
		goto L428
	} else {
		goto L429
	}
L423:
	;
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v2091 = v2052
	v2093 = v2052 + int32(65535)
	v2096 = v2079
	goto L424
L424:
	;
	v2106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2085+int32(1)+v2096&int32(255))), 0, 1))))
	if v2106&int32(8) == int32(0) {
		goto L419
	} else {
		goto L426
	}
L425:
	;
	v2516 = v2078
	goto L417
L426:
	;
	v2111 = int32(1)
	v2114 = v2091 + v2111
	v2115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 0, 1))))
	if v2115 != 0 {
		v2091 = v2114
		v2093 = v2093 + v2111
		v2096 = v2115
		goto L424
	} else {
		goto L427
	}
L427:
	;
	goto L425
L428:
	;
	if v2150 == v2116 {
		v2516 = v2057
		goto L417
	} else {
		goto L434
	}
L429:
	;
	v2119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v2125 = v2052
	goto L430
L430:
	;
	v2137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2125)), 0, 1))))
	v2139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2119+int32(1)+v2137)), 0, 1))))
	if v2139&int32(8) == int32(0) {
		v2150 = v2125
		goto L428
	} else {
		goto L432
	}
L431:
	;
	v2150 = v2116
	goto L428
L432:
	;
	v2145 = v2125 + int32(1)
	if v2145 != v2116 {
		v2125 = v2145
		goto L430
	} else {
		goto L433
	}
L433:
	;
	goto L431
L434:
	;
	v2163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2150)), 0, 1))))
	v2169 = v2057
	v2171 = v2150
	v2173 = v2116
	v2176 = v2163
	v2183 = v2116
	goto L418
L435:
	;
	if v2217&int32(255) == int32(48) {
		goto L450
	} else {
		goto L451
	}
L436:
	;
	v2215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2210)), 0, 1))))
	v2216 = v2210
	v2217 = v2215
	v2218 = v2212
	v2219 = v2214
	v2220 = v2213
	goto L435
L437:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2059)), 0, 4))) = int32(-1)
	v2191 = v2171 + int32(1)
	if v2191 == v2183 {
		v2516 = v2169
		goto L417
	} else {
		goto L440
	}
L438:
	;
	goto L439
L439:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2059)), 0, 4))) = int32(0)
	v2198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2171)), 0, 1))))
	if v2198 != int32(43) {
		goto L441
	} else {
		goto L442
	}
L440:
	;
	v2210 = v2191
	v2212 = int32(368547758)
	v2213 = int32(8)
	v2214 = int32(92233720)
	goto L436
L441:
	;
	v2216 = v2171
	v2217 = v2198
	v2218 = int32(737095516)
	v2219 = int32(184467440)
	v2220 = int32(15)
	goto L435
L442:
	;
	goto L443
L443:
	;
	v2205 = v2171 + int32(1)
	if v2205 == v2183 {
		v2516 = v2169
		goto L417
	} else {
		goto L444
	}
L444:
	;
	v2210 = v2205
	v2212 = int32(737095516)
	v2213 = int32(15)
	v2214 = int32(184467440)
	goto L436
L445:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2059)))) = int32(34)
	if v2176&int32(255) == int32(45) {
		goto L511
	} else {
		goto L512
	}
L446:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 0, 4))) = v2400
	v2493 = base.I64_extend_i32_u(v2364)*int64(10) + base.I64_extend_i32_u(v2321)*int64(10000000000) + base.I64_extend_i32_u(v2393)&int64(255)
	if v2176&int32(255) == int32(45) {
		goto L507
	} else {
		goto L508
	}
L447:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 0, 4))) = v2367
	v2474 = base.I64_extend_i32_u(v2364) + base.I64_extend_i32_u(v2321)*int64(1000000000)
	if v2176&int32(255) == int32(45) {
		goto L504
	} else {
		goto L505
	}
L448:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 0, 4))) = v2447
	if v2176&int32(255) == int32(45) {
		goto L501
	} else {
		goto L502
	}
L449:
	;
	if base.Ui32(v2183) < base.Ui32(v2270) {
		goto L461
	} else {
		goto L462
	}
L450:
	;
	v2225 = int32(0)
	if v2216+int32(1) == v2183 {
		v2446 = v2225
		v2447 = v2173
		goto L448
	} else {
		goto L453
	}
L451:
	;
	goto L452
L452:
	;
	v2259 = v2217 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v2259&int32(255)) {
		v2516 = v2169
		goto L417
	} else {
		goto L460
	}
L453:
	;
	v2231 = v2216 + int32(10)
	goto L454
L454:
	;
	v2248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2231-int32(9))), 0, 1))))
	if v2248 == int32(48) {
		goto L456
	} else {
		goto L457
	}
L455:
	;
	v2270 = v2231
	v2274 = v2225
	v2285 = v2231 - int32(9)
	goto L449
L456:
	;
	if v2231-int32(8) != v2183 {
		v2231 = v2231 + int32(1)
		goto L454
	} else {
		goto L459
	}
L457:
	;
	goto L458
L458:
	;
	goto L455
L459:
	;
	v2446 = v2225
	v2447 = v2173
	goto L448
L460:
	;
	v2270 = v2216 + int32(9)
	v2274 = v2259 & int32(255)
	v2285 = v2216 + int32(1)
	goto L449
L461:
	;
	v2287 = v2183
	goto L463
L462:
	;
	v2287 = v2270
	goto L463
L463:
	;
	if v2285 != v2287 {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	v2293 = v2274
	v2294 = v2285
	goto L467
L465:
	;
	v2321 = v2274
	v2322 = v2285
	goto L466
L466:
	;
	if v2322 == v2183 {
		v2446 = v2321
		v2447 = v2322
		goto L448
	} else {
		goto L471
	}
L467:
	;
	v2304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 0, 1))))
	v2308 = (v2304 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v2308) {
		v2446 = v2293
		v2447 = v2294
		goto L448
	} else {
		goto L469
	}
L468:
	;
	v2321 = v2313
	v2322 = v2315
	goto L466
L469:
	;
	v2313 = v2293*int32(10) + v2308
	v2315 = v2294 + int32(1)
	if v2315 != v2287 {
		v2293 = v2313
		v2294 = v2315
		goto L467
	} else {
		goto L470
	}
L470:
	;
	goto L468
L471:
	;
	v2334 = v2322 + int32(9)
	if base.Ui32(v2183) < base.Ui32(v2334) {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	v2336 = v2183
	goto L474
L473:
	;
	v2336 = v2334
	goto L474
L474:
	;
	v2337 = int32(0)
	v2342 = v2337
	v2346 = v2337
	goto L477
L475:
	;
	v2391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2367)), 0, 1))))
	v2393 = v2391 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v2393&int32(255)) {
		goto L447
	} else {
		goto L486
	}
L476:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 0, 4))) = v2372
	v2381 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v2372-v2322)<<(uint(int32(2))%32))), 8966064, 4))))
	v2384 = base.I64_extend_i32_u(v2374) + v2381*base.I64_extend_i32_u(v2321)
	if v2176&int32(255) == int32(45) {
		goto L483
	} else {
		goto L484
	}
L477:
	;
	v2354 = v2342 + v2322
	v2355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2354)), 0, 1))))
	v2359 = (v2355 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v2359) {
		v2372 = v2354
		v2374 = v2346
		goto L476
	} else {
		goto L479
	}
L478:
	;
	if v2183 != v2336 {
		goto L475
	} else {
		goto L481
	}
L479:
	;
	v2364 = v2346*int32(10) + v2359
	v2366 = v2342 + int32(1)
	v2367 = v2322 + v2366
	if v2367 != v2336 {
		v2342 = v2366
		v2346 = v2364
		goto L477
	} else {
		goto L480
	}
L480:
	;
	goto L478
L481:
	;
	if v2366 == int32(9) {
		goto L447
	} else {
		goto L482
	}
L482:
	;
	v2372 = v2367
	v2374 = v2364
	goto L476
L483:
	;
	v2390 = int64(0) - v2384
	goto L485
L484:
	;
	v2390 = v2384
	goto L485
L485:
	;
	v2549 = v2390
	goto L416
L486:
	;
	v2398 = v2366 + v2322
	v2400 = v2398 + int32(1)
	if v2400 == v2183 {
		goto L446
	} else {
		goto L487
	}
L487:
	;
	v2402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400)), 0, 1))))
	v2404 = v2402 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v2404&int32(255)) {
		goto L446
	} else {
		goto L488
	}
L488:
	;
	v2410 = v2398 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2169)), 0, 4))) = v2410
	if v2410 != v2183 {
		goto L490
	} else {
		goto L491
	}
L489:
	;
	v2424 = v2404 + v2393*int32(10)
	if v2321 != v2219 {
		goto L496
	} else {
		goto L497
	}
L490:
	;
	v2413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2410)), 0, 1))))
	if base.Ui32((v2413-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L445
	} else {
		goto L493
	}
L491:
	;
	goto L492
L492:
	;
	if base.Ui32(v2219) < base.Ui32(v2321) {
		goto L445
	} else {
		goto L495
	}
L493:
	;
	if base.Ui32(v2321) <= base.Ui32(v2219) {
		goto L489
	} else {
		goto L494
	}
L494:
	;
	goto L445
L495:
	;
	goto L489
L496:
	;
	v2549 = base.I64_extend_i32_u(v2364)*int64(100) + base.I64_extend_i32_u(v2321)*int64(100000000000) + base.I64_extend_i32_u(v2424)&int64(255)
	goto L416
L497:
	;
	if base.Ui32(v2218) < base.Ui32(v2364) {
		goto L445
	} else {
		goto L498
	}
L498:
	;
	if v2364 != v2218 {
		goto L496
	} else {
		goto L499
	}
L499:
	;
	if base.Ui32(v2220) < base.Ui32(v2424&int32(255)) {
		goto L445
	} else {
		goto L500
	}
L500:
	;
	goto L496
L501:
	;
	v2466 = base.I64_extend_i32_s(int32(0) - v2446)
	goto L503
L502:
	;
	v2466 = base.I64_extend_i32_u(v2446)
	goto L503
L503:
	;
	v2549 = v2466
	goto L416
L504:
	;
	v2480 = int64(0) - v2474
	goto L506
L505:
	;
	v2480 = v2474
	goto L506
L506:
	;
	v2549 = v2480
	goto L416
L507:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v2493) {
		goto L445
	} else {
		goto L510
	}
L508:
	;
	v2502 = v2493
	goto L509
L509:
	;
	v2549 = v2502
	goto L416
L510:
	;
	v2502 = int64(0) - v2493
	goto L509
L511:
	;
	v2514 = int64(-9223372036854775807 - 1)
	goto L513
L512:
	;
	v2514 = int64(-1)
	goto L513
L513:
	;
	v2549 = v2514
	goto L416
L514:
	;
	m.G0 = v2048 + int32(16)
	v3565 = v121
	v3573 = v129
	v3583 = v139
	v3587 = v143
	v3590 = v146
	goto L25
L515:
	;
	v2569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v2570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2569)), 48, 4)))
	v2571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2570)), 2424, 4)))
	if v2571 == int32(0) {
		goto L521
	} else {
		goto L522
	}
L516:
	;
	v2560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v2564 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v2560, int32(1912), int32(6), int32(1), v2564, v2564, v2564, v2051)
	mBase = m.M
	v2568 = m.ExcPending
	if v2568 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L520
	}
L517:
	;
	v2551 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2048))+8))
	v2552 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2051))+28))
	v2553 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2051))+32))
	if v2551 != v2552+v2553 {
		goto L516
	} else {
		goto L518
	}
L518:
	;
	if base.Ui64(int64(-2147483648)) < base.Ui64(v2549-int64(2147483648)) {
		goto L515
	} else {
		goto L519
	}
L519:
	;
	goto L516
L520:
	;
	goto L514
L521:
	;
	v2574 = m.G0
	goto L524
L522:
	;
	v2609 = v2571
	goto L523
L523:
	;
	v2610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 24, 8)))
	if v2610&int64(64) != int64(0) {
		goto L532
	} else {
		goto L533
	}
L524:
	;
	v2575 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2569))+20))
	v2577 = F_alloc_root(m, v2575, int32(72))
	mBase = m.M
	v2578 = m.ExcPending
	if v2578 != 0 {
		goto L526
	} else {
		goto L527
	}
L525:
	;
	if v2577 != 0 {
		goto L529
	} else {
		goto L530
	}
L526:
	;
	m.ExcPending = 0
	m.G0 = v2574
	F__ZSt9terminatev(m)
	mBase = m.M
	v2584 = m.ExcPending
	if v2584 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L528
	}
L527:
	;
	goto L525
L528:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L529:
	;
	v2585 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v2586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2585)), 20, 4)))
	v2587 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2577)), 28, 4))) = v2587
	v2589 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2577))+20)) = v2589
	v2591, v2591__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2577, int32(4), v2591, v2591__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2577)), 36, 8))) = v2589
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2577))+32)) = v2586
	base.Simd_p_v128_store(m, v2577, int32(44), v2591, v2591__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2577)), 60, 4))) = v2587
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2577)), 64, 8))) = v2589
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2577)))) = int32(17040888)
	goto L531
L530:
	;
	goto L531
L531:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2570))+2424)) = v2577
	v2609 = v2577
	goto L523
L532:
	;
	v2615 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v2619 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v2615, int32(4219), int32(6), int32(1), v2619, v2619, v2619, v2051)
	mBase = m.M
	v2623 = m.ExcPending
	if v2623 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L535
	}
L533:
	;
	goto L534
L534:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 64, 4))) = v2051
	v2625 = int64(64)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2609))+24)) = v2610 | v2625
	v2628 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v2609))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2609))+16)) = v2628 | v2625
	v2632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2609)), 68, 4))) = v2632
	goto L514
L535:
	;
	goto L514
L536:
	;
	v2736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 380, 4)))
	if v2736 == int32(0) {
		goto L563
	} else {
		goto L564
	}
L537:
	;
	v2645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 296, 4)))
	if v2645 == int32(0) {
		goto L536
	} else {
		goto L538
	}
L538:
	;
	v2648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 336, 1))))
	v2649 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+308))
	v2650 = int32(0)
	v2652 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v150))+320))
	if (v2648|(base.B2i32(v2649 == v2650)|base.B2i32(v2652 == v2650)))&int32(1) != 0 {
		goto L539
	} else {
		goto L540
	}
L539:
	;
	v2659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 352, 1))))
	if v2659&int32(1) != 0 {
		goto L536
	} else {
		goto L542
	}
L540:
	;
	goto L541
L541:
	;
	v2662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 364, 4)))
	if v2662 == int32(0) {
		goto L536
	} else {
		goto L543
	}
L542:
	;
	goto L541
L543:
	;
	v2665 = int32(0)
	v2666 = m.G0
	v2668 = v2666 - int32(32)
	m.G0 = v2668
	v2671 = v150 + int32(272)
	v2672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2671)), 12, 4)))
	v2673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2671)), 36, 4)))
	if v2673 == v2665 {
		goto L545
	} else {
		goto L546
	}
L544:
	;
	if v2731 != 0 {
		goto L560
	} else {
		goto L561
	}
L545:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2668)), 20, 8))) = int64(0)
	v2725 = F__ZNK21Optimizer_hint_parser13Semijoin_hint19resolve_for_qb_nameEP13Parse_contextbPK13Lex_ident_sys(m, v2671, v129, base.B2i32(v2672 == int32(266)), v2668+int32(20))
	mBase = m.M
	v2726 = m.ExcPending
	if v2726 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L559
	}
L546:
	;
	v2676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2671)), 48, 4)))
	if v2676 == int32(0) {
		goto L545
	} else {
		goto L547
	}
L547:
	;
	v2679 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2671)), 64, 1))))
	if v2679&int32(1) != 0 {
		goto L545
	} else {
		goto L548
	}
L548:
	;
	v2682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v2683 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2671))+40))
	v2684 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2671))+44))
	if base.Ui32(v2684) < base.Ui32(int32(2)) {
		v2697 = v2665
		v2698 = v2683
		v2699 = v2684
		goto L549
	} else {
		goto L550
	}
L549:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2668)), 29, 1))) = uint8(v2697)
	v2701 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2668))+28)) = uint8(v2701)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2668))+24)) = v2699
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2668))+20)) = v2698
	v2709 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2668+int32(12), v2682, v2668+int32(20))
	mBase = m.M
	v2710 = m.ExcPending
	if v2710 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L554
	}
L550:
	;
	v2687 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2683)), 0, 1))))
	if v2687 == int32(96) {
		goto L551
	} else {
		goto L552
	}
L551:
	;
	v2697 = v2687
	v2698 = v2683 + int32(1)
	v2699 = v2684 - int32(2)
	goto L549
L552:
	;
	if v2687 == int32(34) {
		goto L551
	} else {
		goto L553
	}
L553:
	;
	v2697 = int32(0)
	v2698 = v2683
	v2699 = v2684
	goto L549
L554:
	;
	if v2709 != 0 {
		goto L555
	} else {
		goto L556
	}
L555:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2668))+12)) = int64(0)
	goto L557
L556:
	;
	goto L557
L557:
	;
	v2717 = F__ZNK21Optimizer_hint_parser13Semijoin_hint19resolve_for_qb_nameEP13Parse_contextbPK13Lex_ident_sys(m, v2671, v129, base.B2i32(v2672 == int32(266)), v2668+int32(12))
	mBase = m.M
	v2718 = m.ExcPending
	if v2718 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L558
	}
L558:
	;
	v2731 = v2717
	goto L544
L559:
	;
	v2731 = v2725
	goto L544
L560:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2731)), 136, 4))) = v2671
	goto L562
L561:
	;
	goto L562
L562:
	;
	m.G0 = v2668 + int32(32)
	v3565 = v121
	v3573 = v129
	v3583 = v139
	v3587 = v143
	v3590 = v146
	goto L25
L563:
	;
	v2829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 468, 4)))
	if v2829 == int32(0) {
		v3565 = v121
		v3573 = v129
		v3583 = v139
		v3587 = v143
		v3590 = v146
		goto L25
	} else {
		goto L590
	}
L564:
	;
	v2739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 392, 4)))
	if v2739 == int32(0) {
		goto L563
	} else {
		goto L565
	}
L565:
	;
	v2742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 404, 4)))
	v2743 = int32(0)
	v2745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 416, 4)))
	v2749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 428, 4)))
	if base.B2i32(v2742 != v2743)&base.B2i32(v2745 != v2743)&base.B2i32(v2749 != v2743) == v2743 {
		goto L566
	} else {
		goto L567
	}
L566:
	;
	v2755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 440, 4)))
	if v2755 == int32(0) {
		goto L563
	} else {
		goto L569
	}
L567:
	;
	goto L568
L568:
	;
	v2758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 452, 4)))
	if v2758 == int32(0) {
		goto L563
	} else {
		goto L570
	}
L569:
	;
	goto L568
L570:
	;
	v2761 = int32(0)
	v2762 = m.G0
	v2764 = v2762 - int32(32)
	m.G0 = v2764
	v2767 = v150 + int32(368)
	v2768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2767)), 36, 4)))
	if v2768 == v2761 {
		goto L572
	} else {
		goto L573
	}
L571:
	;
	if v2824 != 0 {
		goto L587
	} else {
		goto L588
	}
L572:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2764)), 20, 8))) = int64(0)
	v2815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2767)), 72, 4)))
	v2818 = F__ZNK21Optimizer_hint_parser13Subquery_hint19resolve_for_qb_nameEP13Parse_contextN24Optimizer_hint_tokenizer7TokenIDEPK13Lex_ident_sys(m, v2767, v129, v2815, v2764+int32(20))
	mBase = m.M
	v2819 = m.ExcPending
	if v2819 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L586
	}
L573:
	;
	v2771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2767)), 48, 4)))
	if v2771 == int32(0) {
		goto L572
	} else {
		goto L574
	}
L574:
	;
	v2774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2767)), 60, 4)))
	if v2774 == int32(0) {
		goto L572
	} else {
		goto L575
	}
L575:
	;
	v2777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v2778 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2767))+40))
	v2779 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2767))+44))
	if base.Ui32(v2779) < base.Ui32(int32(2)) {
		v2792 = v2761
		v2793 = v2778
		v2794 = v2779
		goto L576
	} else {
		goto L577
	}
L576:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2764)), 29, 1))) = uint8(v2792)
	v2796 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2764))+28)) = uint8(v2796)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2764))+24)) = v2794
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2764))+20)) = v2793
	v2804 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2764+int32(12), v2777, v2764+int32(20))
	mBase = m.M
	v2805 = m.ExcPending
	if v2805 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L581
	}
L577:
	;
	v2782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2778)), 0, 1))))
	if v2782 == int32(96) {
		goto L578
	} else {
		goto L579
	}
L578:
	;
	v2792 = v2782
	v2793 = v2778 + int32(1)
	v2794 = v2779 - int32(2)
	goto L576
L579:
	;
	if v2782 == int32(34) {
		goto L578
	} else {
		goto L580
	}
L580:
	;
	v2792 = int32(0)
	v2793 = v2778
	v2794 = v2779
	goto L576
L581:
	;
	if v2804 != 0 {
		goto L582
	} else {
		goto L583
	}
L582:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2764))+12)) = int64(0)
	goto L584
L583:
	;
	goto L584
L584:
	;
	v2808 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2767))+60))
	v2811 = F__ZNK21Optimizer_hint_parser13Subquery_hint19resolve_for_qb_nameEP13Parse_contextN24Optimizer_hint_tokenizer7TokenIDEPK13Lex_ident_sys(m, v2767, v129, v2808, v2764+int32(12))
	mBase = m.M
	v2812 = m.ExcPending
	if v2812 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L585
	}
L585:
	;
	v2824 = v2811
	goto L571
L586:
	;
	v2824 = v2818
	goto L571
L587:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2824)), 144, 4))) = v2767
	goto L589
L588:
	;
	goto L589
L589:
	;
	m.G0 = v2764 + int32(32)
	v3565 = v121
	v3573 = v129
	v3583 = v139
	v3587 = v143
	v3590 = v146
	goto L25
L590:
	;
	v2832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 480, 4)))
	if v2832 == int32(0) {
		v3565 = v121
		v3573 = v129
		v3583 = v139
		v3587 = v143
		v3590 = v146
		goto L25
	} else {
		goto L591
	}
L591:
	;
	v2835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 492, 4)))
	v2836 = int32(0)
	v2838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 504, 4)))
	if base.B2i32(v2835 == v2836)|base.B2i32(v2838 == v2836) != 0 {
		goto L592
	} else {
		goto L593
	}
L592:
	;
	v2842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 520, 1))))
	if v2842&int32(1) != 0 {
		v3565 = v121
		v3573 = v129
		v3583 = v139
		v3587 = v143
		v3590 = v146
		goto L25
	} else {
		goto L595
	}
L593:
	;
	goto L594
L594:
	;
	v2845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 532, 4)))
	if v2845 == int32(0) {
		v3565 = v121
		v3573 = v129
		v3583 = v139
		v3587 = v143
		v3590 = v146
		goto L25
	} else {
		goto L596
	}
L595:
	;
	goto L594
L596:
	;
	v2849 = m.G0
	v2851 = v2849 - int32(48)
	m.G0 = v2851
	v2855 = v150 + int32(456)
	v2856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 12, 4)))
	if base.Ui32(int32(3)) < base.Ui32(v2856-int32(274)) {
		v3540 = int32(1)
		goto L597
	} else {
		goto L598
	}
L597:
	;
	m.G0 = v2851 + int32(48)
	if v3540 != 0 {
		v3626 = v121
		v3644 = v139
		v3648 = v143
		goto L17
	} else {
		goto L761
	}
L598:
	;
	v2862 = v2856 - int32(265)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 80, 4))) = v2862
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 24, 8))) = int64(0)
	v2866 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+36))
	if v2866 == int32(0) {
		goto L600
	} else {
		goto L601
	}
L599:
	;
	v3235 = int32(0)
	if v3209 == v3235 {
		v3540 = v3235
		goto L597
	} else {
		goto L701
	}
L600:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 36, 8))) = int64(0)
	v3058 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, v129, v2851+int32(36), v2862, int32(1))
	mBase = m.M
	v3059 = m.ExcPending
	if v3059 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L657
	}
L601:
	;
	v2869 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+48))
	if v2869 == int32(0) {
		goto L600
	} else {
		goto L602
	}
L602:
	;
	v2872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v2873 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+40))
	v2874 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+44))
	if base.Ui32(v2874) < base.Ui32(int32(2)) {
		v2887 = v2874
		v2888 = v2873
		v2889 = int32(0)
		goto L603
	} else {
		goto L604
	}
L603:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 45, 1))) = uint8(v2889)
	v2891 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+44)) = uint8(v2891)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+40)) = v2887
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v2888
	v2899 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2851+int32(16), v2872, v2851+int32(36))
	mBase = m.M
	v2900 = m.ExcPending
	if v2900 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L608
	}
L604:
	;
	v2877 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2873)), 0, 1))))
	if v2877 == int32(96) {
		goto L605
	} else {
		goto L606
	}
L605:
	;
	v2887 = v2874 - int32(2)
	v2888 = v2873 + int32(1)
	v2889 = v2877
	goto L603
L606:
	;
	if v2877 == int32(34) {
		goto L605
	} else {
		goto L607
	}
L607:
	;
	v2887 = v2874
	v2888 = v2873
	v2889 = int32(0)
	goto L603
L608:
	;
	if v2899 != 0 {
		goto L609
	} else {
		goto L610
	}
L609:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+16)) = int64(0)
	goto L611
L610:
	;
	goto L611
L611:
	;
	v2903 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+24)) = v2903
	v2907 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+80))
	v2909 = F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m, v129, v2851+int32(24), v2907, int32(1))
	mBase = m.M
	v2910 = m.ExcPending
	if v2910 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L612
	}
L612:
	;
	v2911 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+52))
	if v2911 == int32(18586424) {
		v3209 = v2909
		goto L599
	} else {
		goto L613
	}
L613:
	;
	v2918 = v2911
	goto L614
L614:
	;
	v2943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2918)), 4, 4)))
	goto L616
L615:
	;
	v3209 = v2909
	goto L599
L616:
	;
	v2944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v2946 = F_alloc_root(m, v2944, int32(20))
	mBase = m.M
	v2947 = m.ExcPending
	if v2947 != 0 {
		goto L618
	} else {
		goto L619
	}
L617:
	;
	if v2946 != 0 {
		goto L622
	} else {
		goto L623
	}
L618:
	;
	m.ExcPending = 0
	m.G0 = v2851
	F__ZSt9terminatev(m)
	mBase = m.M
	v2953 = m.ExcPending
	if v2953 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L620
	}
L619:
	;
	goto L617
L620:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L621:
	;
	if v3024 == int32(0) {
		goto L653
	} else {
		goto L654
	}
L622:
	;
	v2954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 0, 4)))
	v2955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 4, 4)))
	if base.Ui32(v2955) < base.Ui32(int32(2)) {
		goto L626
	} else {
		goto L627
	}
L623:
	;
	goto L624
L624:
	;
	v3540 = int32(1)
	goto L597
L625:
	;
	v2972 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+45)) = uint8(v2969)
	v2974 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+44)) = uint8(v2974)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+40)) = v2971
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v2970
	v2982 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2851+int32(16), v2972, v2851+int32(36))
	mBase = m.M
	v2983 = m.ExcPending
	if v2983 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L632
	}
L626:
	;
	v2969 = int32(0)
	v2970 = v2954
	v2971 = v2955
	goto L625
L627:
	;
	goto L628
L628:
	;
	v2959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2954)), 0, 1))))
	if v2959 == int32(96) {
		goto L629
	} else {
		goto L630
	}
L629:
	;
	v2969 = v2959
	v2970 = v2954 + int32(1)
	v2971 = v2955 - int32(2)
	goto L625
L630:
	;
	if v2959 == int32(34) {
		goto L629
	} else {
		goto L631
	}
L631:
	;
	v2969 = int32(0)
	v2970 = v2954
	v2971 = v2955
	goto L625
L632:
	;
	if v2982 != 0 {
		goto L633
	} else {
		goto L634
	}
L633:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+16)) = int64(0)
	goto L635
L634:
	;
	goto L635
L635:
	;
	v2986 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v2987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 24, 4)))
	v2988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2943)), 28, 4)))
	if base.Ui32(v2988) < base.Ui32(int32(2)) {
		goto L637
	} else {
		goto L638
	}
L636:
	;
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+45)) = uint8(v3004)
	v3006 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+44)) = uint8(v3006)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+40)) = v3002
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v3003
	v3014 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2851+int32(8), v2986, v2851+int32(36))
	mBase = m.M
	v3015 = m.ExcPending
	if v3015 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L643
	}
L637:
	;
	v3002 = v2988
	v3003 = v2987
	v3004 = int32(0)
	goto L636
L638:
	;
	goto L639
L639:
	;
	v2992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2987)), 0, 1))))
	if v2992 == int32(96) {
		goto L640
	} else {
		goto L641
	}
L640:
	;
	v3002 = v2988 - int32(2)
	v3003 = v2987 + int32(1)
	v3004 = v2992
	goto L636
L641:
	;
	if v2992 == int32(34) {
		goto L640
	} else {
		goto L642
	}
L642:
	;
	v3002 = v2988
	v3003 = v2987
	v3004 = int32(0)
	goto L636
L643:
	;
	if v3014 != 0 {
		goto L644
	} else {
		goto L645
	}
L644:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+8)) = int64(0)
	goto L646
L645:
	;
	goto L646
L646:
	;
	v3018 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+16))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2946)), 4, 8))) = v3018
	v3020 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+8))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2946)), 12, 8))) = v3020
	goto L647
L647:
	;
	v3022 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))+4))
	v3024 = F_alloc_root(m, v3022, int32(8))
	mBase = m.M
	v3025 = m.ExcPending
	if v3025 != 0 {
		goto L649
	} else {
		goto L650
	}
L649:
	;
	m.ExcPending = 0
	m.G0 = v2851
	F__ZSt9terminatev(m)
	mBase = m.M
	v3031 = m.ExcPending
	if v3031 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L651
	}
L650:
	;
	goto L621
L651:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L652:
	;
	v3050 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2918))))
	if v3050 != int32(18586424) {
		v2918 = v3050
		goto L614
	} else {
		goto L656
	}
L653:
	;
	v3035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3035)), 0, 4))) = int32(0)
	goto L652
L654:
	;
	goto L655
L655:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3024)), 4, 4))) = v2946
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3024)))) = int32(18586424)
	v3041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3041)), 0, 4))) = v3024
	v3043 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+88))
	v3044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3043)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+88)) = v3044
	v3046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+92)) = v3046 + int32(1)
	goto L652
L656:
	;
	goto L615
L657:
	;
	v3060 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+52))
	if v3060 == int32(18586424) {
		v3209 = v3058
		goto L599
	} else {
		goto L658
	}
L658:
	;
	v3074 = v3060
	goto L659
L659:
	;
	v3092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3074)), 4, 4)))
	goto L661
L660:
	;
	v3209 = v3058
	goto L599
L661:
	;
	v3093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v3095 = F_alloc_root(m, v3093, int32(20))
	mBase = m.M
	v3096 = m.ExcPending
	if v3096 != 0 {
		goto L663
	} else {
		goto L664
	}
L662:
	;
	if v3095 != 0 {
		goto L666
	} else {
		goto L667
	}
L663:
	;
	m.ExcPending = 0
	m.G0 = v2851
	F__ZSt9terminatev(m)
	mBase = m.M
	v3102 = m.ExcPending
	if v3102 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L665
	}
L664:
	;
	goto L662
L665:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L666:
	;
	v3103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3092)), 0, 4)))
	v3104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3092)), 4, 4)))
	if base.Ui32(v3104) < base.Ui32(int32(2)) {
		goto L670
	} else {
		goto L671
	}
L667:
	;
	goto L668
L668:
	;
	goto L691
L669:
	;
	v3121 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2851)), 45, 1))) = uint8(v3119)
	v3123 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+44)) = uint8(v3123)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+40)) = v3120
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v3118
	v3131 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2851+int32(16), v3121, v2851+int32(36))
	mBase = m.M
	v3132 = m.ExcPending
	if v3132 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L676
	}
L670:
	;
	v3118 = v3103
	v3119 = int32(0)
	v3120 = v3104
	goto L669
L671:
	;
	goto L672
L672:
	;
	v3108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3103)), 0, 1))))
	if v3108 == int32(96) {
		goto L673
	} else {
		goto L674
	}
L673:
	;
	v3118 = v3103 + int32(1)
	v3119 = v3108
	v3120 = v3104 - int32(2)
	goto L669
L674:
	;
	if v3108 == int32(34) {
		goto L673
	} else {
		goto L675
	}
L675:
	;
	v3118 = v3103
	v3119 = int32(0)
	v3120 = v3104
	goto L669
L676:
	;
	if v3131 != 0 {
		goto L677
	} else {
		goto L678
	}
L677:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+16)) = int64(0)
	goto L679
L678:
	;
	goto L679
L679:
	;
	v3135 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))))
	v3136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3092)), 24, 4)))
	v3137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3092)), 28, 4)))
	if base.Ui32(v3137) < base.Ui32(int32(2)) {
		goto L681
	} else {
		goto L682
	}
L680:
	;
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+45)) = uint8(v3153)
	v3155 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v2851))+44)) = uint8(v3155)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+40)) = v3151
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v3152
	v3163 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v2851+int32(8), v3135, v2851+int32(36))
	mBase = m.M
	v3164 = m.ExcPending
	if v3164 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L687
	}
L681:
	;
	v3151 = v3137
	v3152 = v3136
	v3153 = int32(0)
	goto L680
L682:
	;
	goto L683
L683:
	;
	v3141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3136)), 0, 1))))
	if v3141 == int32(96) {
		goto L684
	} else {
		goto L685
	}
L684:
	;
	v3151 = v3137 - int32(2)
	v3152 = v3136 + int32(1)
	v3153 = v3141
	goto L680
L685:
	;
	if v3141 == int32(34) {
		goto L684
	} else {
		goto L686
	}
L686:
	;
	v3151 = v3137
	v3152 = v3136
	v3153 = int32(0)
	goto L680
L687:
	;
	if v3163 != 0 {
		goto L688
	} else {
		goto L689
	}
L688:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+8)) = int64(0)
	goto L690
L689:
	;
	goto L690
L690:
	;
	v3167 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+16))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3095)), 4, 8))) = v3167
	v3169 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v2851))+8))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3095)), 12, 8))) = v3169
	goto L668
L691:
	;
	v3176 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v129))+4))
	v3178 = F_alloc_root(m, v3176, int32(8))
	mBase = m.M
	v3179 = m.ExcPending
	if v3179 != 0 {
		goto L693
	} else {
		goto L694
	}
L692:
	;
	if v3178 == int32(0) {
		goto L697
	} else {
		goto L698
	}
L693:
	;
	m.ExcPending = 0
	m.G0 = v2851
	F__ZSt9terminatev(m)
	mBase = m.M
	v3185 = m.ExcPending
	if v3185 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L695
	}
L694:
	;
	goto L692
L695:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L696:
	;
	v3203 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3074))))
	if v3203 != int32(18586424) {
		v3074 = v3203
		goto L659
	} else {
		goto L700
	}
L697:
	;
	v3188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3188)), 0, 4))) = int32(0)
	goto L696
L698:
	;
	goto L699
L699:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3178)), 4, 4))) = v3095
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3178)))) = int32(18586424)
	v3194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3194)), 0, 4))) = v3178
	v3196 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+88))
	v3197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3196)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+88)) = v3197
	v3199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+92)) = v3199 + int32(1)
	goto L696
L700:
	;
	goto L660
L701:
	;
	v3238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2855)), 84, 4)))
	v3239 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+80))
	if v3239 != int32(12) {
		goto L705
	} else {
		goto L706
	}
L702:
	;
	switch v3360 - int32(9) {
	case 0:
		goto L738
	case 1:
		goto L737
	case 2:
		goto L736
	default:
		v3540 = v3235
		goto L597
	}
L703:
	;
	v3389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3209)), 116, 4)))
	if v3389 == int32(0) {
		goto L728
	} else {
		goto L729
	}
L704:
	;
	v3380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v3385 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v3380, int32(4224), v3239, int32(1), v2851+int32(24), v3385, v3385, v2855)
	mBase = m.M
	v3388 = m.ExcPending
	if v3388 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L726
	}
L705:
	;
	if v3238 == int32(18586424) {
		goto L704
	} else {
		goto L708
	}
L706:
	;
	goto L707
L707:
	;
	if v3238 == int32(18586424) {
		goto L703
	} else {
		goto L725
	}
L708:
	;
	v3244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3209)), 24, 8)))
	v3245 = base.I64_extend_i32_u(v3239)
	if base.I32_wrap_i64(int64(base.Ui64(v3244)>>(uint(v3245)%64)))&int32(1) == int32(0) {
		goto L710
	} else {
		goto L711
	}
L709:
	;
	v3360 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v2855))+80))
	if v3360 != int32(11) {
		goto L717
	} else {
		goto L718
	}
L710:
	;
	v3255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3239*int32(12))), 27752360, 1))))
	if v3255 != int32(1) {
		v3358 = int32(0)
		goto L709
	} else {
		goto L713
	}
L711:
	;
	v3296 = v3209
	goto L712
L712:
	;
	v3324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3296)), 16, 8)))
	v3358 = base.I32_wrap_i64(int64(base.Ui64(v3324)>>(uint(v3245)%64))) & int32(1)
	goto L709
L713:
	;
	v3259 = v3209
	goto L714
L714:
	;
	v3287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3259)), 12, 4)))
	v3288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3287)), 24, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v3288)>>(uint(v3245)%64)))&int32(1) == int32(0) {
		v3259 = v3287
		goto L714
	} else {
		goto L716
	}
L715:
	;
	v3296 = v3287
	goto L712
L716:
	;
	goto L715
L717:
	;
	v3363 = v3358
	goto L719
L718:
	;
	v3363 = int32(0)
	goto L719
L719:
	;
	if v3363 == int32(0) {
		goto L720
	} else {
		goto L721
	}
L720:
	;
	v3366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3209)), 160, 4)))
	if v3366 == int32(0) {
		goto L702
	} else {
		goto L723
	}
L721:
	;
	goto L722
L722:
	;
	v3369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v3374 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v3369, int32(4219), v3360, int32(1), v2851+int32(24), v3374, v3374, v2855)
	mBase = m.M
	v3377 = m.ExcPending
	if v3377 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L724
	}
L723:
	;
	goto L722
L724:
	;
	v3540 = v3235
	goto L597
L725:
	;
	goto L704
L726:
	;
	v3540 = v3235
	goto L597
L727:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+160)) = v2855
	v3406 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24))
	v3407 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v2855))+80)))
	if base.I32_wrap_i64(int64(base.Ui64(v3406)>>(uint(v3407)%64)))&int32(1) == int32(0) {
		goto L733
	} else {
		goto L734
	}
L728:
	;
	v3392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3209)), 160, 4)))
	if v3392 == int32(0) {
		goto L727
	} else {
		goto L731
	}
L729:
	;
	goto L730
L730:
	;
	v3395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v3401 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v3395, int32(4219), int32(12), int32(1), v2851+int32(24), v3401, v3401, v2855)
	mBase = m.M
	v3404 = m.ExcPending
	if v3404 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L732
	}
L731:
	;
	goto L730
L732:
	;
	v3540 = v3235
	goto L597
L733:
	;
	v3415 = int64(1) << (uint(v3407) % 64)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24)) = v3415 | v3406
	v3418 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16)) = v3418 | v3415
	goto L735
L734:
	;
	goto L735
L735:
	;
	v3422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	v3423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3422)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3422))+32)) = v3423 | int64(2)
	v3540 = v3235
	goto L597
L736:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v2855
	v3502 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+116))
	if base.Ui32(int32(64)) <= base.Ui32(v3502) {
		goto L755
	} else {
		goto L756
	}
L737:
	;
	v3465 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+156))
	if v3465 == int32(0) {
		goto L748
	} else {
		goto L749
	}
L738:
	;
	v3429 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+152))
	if v3429 == int32(0) {
		goto L740
	} else {
		goto L741
	}
L739:
	;
	v3450 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v3209+int32(108), v2851+int32(36))
	mBase = m.M
	v3451 = m.ExcPending
	if v3451 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L745
	}
L740:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v2855
	v3433 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+116))
	if base.Ui32(v3433) < base.Ui32(int32(64)) {
		goto L739
	} else {
		goto L743
	}
L741:
	;
	goto L742
L742:
	;
	v3436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v3442 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v3436, int32(4219), int32(9), int32(1), v2851+int32(24), v3442, v3442, v2855)
	mBase = m.M
	v3445 = m.ExcPending
	if v3445 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L744
	}
L743:
	;
	goto L742
L744:
	;
	v3540 = v3235
	goto L597
L745:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+152)) = v2855
	v3453 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24))
	if v3453&int64(512) != int64(0) {
		v3540 = v3235
		goto L597
	} else {
		goto L746
	}
L746:
	;
	v3458 = int64(512)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24)) = v3453 | v3458
	v3461 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16)) = v3461 | v3458
	v3540 = v3235
	goto L597
L747:
	;
	v3486 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v3209+int32(108), v2851+int32(36))
	mBase = m.M
	v3487 = m.ExcPending
	if v3487 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L753
	}
L748:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v2851))+36)) = v2855
	v3469 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+116))
	if base.Ui32(v3469) < base.Ui32(int32(64)) {
		goto L747
	} else {
		goto L751
	}
L749:
	;
	goto L750
L750:
	;
	v3472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v3478 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v3472, int32(4219), int32(10), int32(1), v2851+int32(24), v3478, v3478, v2855)
	mBase = m.M
	v3481 = m.ExcPending
	if v3481 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L752
	}
L751:
	;
	goto L750
L752:
	;
	v3540 = v3235
	goto L597
L753:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3209))+156)) = v2855
	v3489 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24))
	if v3489&int64(1024) != int64(0) {
		v3540 = v3235
		goto L597
	} else {
		goto L754
	}
L754:
	;
	v3494 = int64(1024)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24)) = v3489 | v3494
	v3497 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16)) = v3497 | v3494
	v3540 = v3235
	goto L597
L755:
	;
	v3505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v3511 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v3505, int32(4219), int32(11), int32(1), v2851+int32(24), v3511, v3511, v2855)
	mBase = m.M
	v3514 = m.ExcPending
	if v3514 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L758
	}
L756:
	;
	goto L757
L757:
	;
	v3519 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, v3209+int32(108), v2851+int32(36))
	mBase = m.M
	v3520 = m.ExcPending
	if v3520 != 0 {
		v3673 = v139
		goto L16
	} else {
		goto L759
	}
L758:
	;
	v3540 = v3235
	goto L597
L759:
	;
	v3521 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24))
	if v3521&int64(2048) != int64(0) {
		v3540 = v3235
		goto L597
	} else {
		goto L760
	}
L760:
	;
	v3526 = int64(2048)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+24)) = v3521 | v3526
	v3529 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v3209))+16)) = v3529 | v3526
	v3540 = v3235
	goto L597
L761:
	;
	v3565 = v121
	v3573 = v129
	v3583 = v139
	v3587 = v143
	v3590 = v146
	goto L25
L762:
	;
	goto L24
L763:
	;
	{
		m.ExcTag = uint32(v3684)
		m.ExcVals[0] = uint64(v3685)
		m.ExcPending = 1
	}
	goto L770
L764:
	;
	v3694 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3690))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3694)), 4780, 4))) = int32(18586424)
	v3697 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3694)), 4788, 4))) = v3697
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3694))+uint64(_consts[1061]))) = v3694 + int32(4780)
	v3702 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3690))+4))
	v3703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3702)), 0, 4)))
	if v3703 == v3697 {
		goto L763
	} else {
		goto L765
	}
L765:
	;
	goto L766
L766:
	;
	v3706 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3694))+2420))
	v3707 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3690))+8))
	v3708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3706)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3703)), 8, 4))) = v3708
	v3710 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3706))+16))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3703))+4)) = v3710
	v3712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3706)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3703)), 12, 4))) = v3712
	v3714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3707)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3706))+20)) = v3714
	v3716 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3707))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3706))+16)) = v3716
	v3718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3707)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3706))+24)) = v3718
	goto L769
L767:
	;
	goto L763
L769:
	;
	goto L767
L770:
	;
	return
L771:
	;
	goto L10
L772:
	;
	goto L775
L773:
	;
	goto L774
L774:
	;
	m.G0 = v3776 - int32(-64)
	return
L775:
	;
	v3794 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3758))+2420))
	v3796 = v3776 + int32(40)
	v3797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3794)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3766)), 8, 4))) = v3797
	v3799 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3794))+16))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3766))+4)) = v3799
	v3801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3794)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3766)), 12, 4))) = v3801
	v3803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3796)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3794))+20)) = v3803
	v3805 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v3796))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3794))+16)) = v3805
	v3807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3796)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v3794))+24)) = v3807
	goto L778
L776:
	;
	goto L774
L778:
	;
	goto L776
}
func F__ZN3LEX24sp_add_for_loop_variableEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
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
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v115, v115__h uint64
	_, _ = v115, v115__h
	var v127 int32
	_ = v127
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v12 = F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string(m, v11, l1, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(18769752)
		v21 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v12))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 8))) = v21
		v24 = v12 + int32(24)
		v26 = F__ZNK17Column_definition17pack_flag_numericEv(m, v24)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = v26 | int32(64)
		if l3 == int32(0) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v36 = F_alloc_root(m, v34, int32(84))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v36 == int32(0) {
					return int32(0)
				} else {
					v48 = F__ZN4ItemC2EP3THD(m, v36, l1)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = int32(16281048)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v48)))) = int32(16280172)
					v53 = int32(1)
					*(*uint8)(unsafe.Add(mBase, uint64(uint32(v48))+74)) = uint8(v53)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+56)) = int32(4)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+52)) = int32(8761110)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+4)) = int32(0)
					*(*int64)(unsafe.Add(mBase, uint64(uint32(v48))+16)) = int64(8)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+12)) = int32(18521900)
					v65 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v48))+68)))
					v67 = v65 | v53
					*(*uint16)(unsafe.Add(mBase, uint64(uint32(v48))+68)) = uint16(v67)
					v69 = v48
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+16)) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v73 = F_alloc_root(m, v71, int32(120))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v73 == int32(0) {
							return int32(0)
						} else {
							v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+12))
							v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2352, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
							v89 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 32, 4))) = v89
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+28)) = v88
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+24)) = v87
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+20)) = v89
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v73))+16)) = uint16(v89)
							v98 = int32(1)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+12)) = v98
							v100 = int64(0)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v73))+4)) = v100
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 52, 1))) = uint8(v98)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v73))+44)) = v100
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v73))+40)) = uint8(v98)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+36)) = l0
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73)))) = int32(17031480)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+4057)) = uint8(v98)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4))) = int32(18521900)
							v115, v115__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v73, int32(60), v115, v115__h)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 76, 2))) = uint16(v89)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4))) = v89
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+88)) = v73 + int32(84)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v73))+80)) = v100
							v127 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 104, 4))) = v85
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+100)) = int32(18561504)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+96)) = v127
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 108, 4))) = v69
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v73)))) = int32(17031684)
							v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 112, 8))) = v135
							v137 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							v138 = F__ZN7sp_head9add_instrEP8sp_instr(m, v137, v73)
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								return int32(0)
							} else {
								if v138 != 0 {
									v143 = v89
								} else {
									v140 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 52, 4))) = int32(0)
									v143 = v12
								}
								return v143
							}
						}
					}
				}
			}
		} else {
			v69 = l3
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+16)) = v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v73 = F_alloc_root(m, v71, int32(120))
			mBase = m.M
			v74 = m.ExcPending
			if v74 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v80 = m.ExcPending
				if v80 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v73 == int32(0) {
					return int32(0)
				} else {
					v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+12))
					v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2352, 4)))
					v88 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
					v89 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 32, 4))) = v89
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+28)) = v88
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+24)) = v87
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+20)) = v89
					*(*uint16)(unsafe.Add(mBase, uint64(uint32(v73))+16)) = uint16(v89)
					v98 = int32(1)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+12)) = v98
					v100 = int64(0)
					*(*int64)(unsafe.Add(mBase, uint64(uint32(v73))+4)) = v100
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 52, 1))) = uint8(v98)
					*(*int64)(unsafe.Add(mBase, uint64(uint32(v73))+44)) = v100
					*(*uint8)(unsafe.Add(mBase, uint64(uint32(v73))+40)) = uint8(v98)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+36)) = l0
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73)))) = int32(17031480)
					*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+4057)) = uint8(v98)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 56, 4))) = int32(18521900)
					v115, v115__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v73, int32(60), v115, v115__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 76, 2))) = uint16(v89)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 92, 4))) = v89
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+88)) = v73 + int32(84)
					*(*int64)(unsafe.Add(mBase, uint64(uint32(v73))+80)) = v100
					v127 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 104, 4))) = v85
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+100)) = int32(18561504)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73))+96)) = v127
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 108, 4))) = v69
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v73)))) = int32(17031684)
					v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 112, 8))) = v135
					v137 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
					v138 = F__ZN7sp_head9add_instrEP8sp_instr(m, v137, v73)
					mBase = m.M
					v139 = m.ExcPending
					if v139 != 0 {
						return int32(0)
					} else {
						if v138 != 0 {
							v143 = v89
						} else {
							v140 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 52, 4))) = int32(0)
							v143 = v12
						}
						return v143
					}
				}
			}
		}
	}
}
func F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v66 int32
	_ = v66
	var v75 int64
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	v8, v8__h = 0x0, 0x0
	v9 = m.G0
	goto L1
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(132))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v12 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2352, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v29
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+28)) = v28
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+24)) = v27
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+20)) = v29
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(v12))+16)) = uint16(v29)
	v37 = int32(1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+12)) = v37
	v39 = int64(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v12))+4)) = v39
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v37)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v12))+44)) = v39
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v12))+40)) = uint8(v37)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+36)) = l0
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = int32(17031480)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+4057)) = uint8(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))) = int32(18521900)
	v54, v54__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(60), v54, v54__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 92, 4))) = v29
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+88)) = v12 + int32(84)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v12))+80)) = v39
	v66 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v66
	base.Simd_p_v128_store(m, v12, int32(104), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 4))) = l2
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+100)) = int32(17032996)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v12)))) = int32(17032904)
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 8))) = v75
	v79 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
	v80 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	v84 = v79
	goto L10
L10:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 200, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 4, 4)))
	if v90 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v95 = int32(1)
	v96 = F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m, v80, l1, v12, v90)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L17
	}
L12:
	;
	v93 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v84))+36))
	if v93 != 0 {
		v84 = v93
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	goto L14
L16:
	;
	return v106
L17:
	;
	if v96 != 0 {
		v106 = v95
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v98 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	v99 = F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta(m, v98, v12+int32(100))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if v99 != 0 {
		v106 = v95
		goto L16
	} else {
		goto L20
	}
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	v102 = F__ZN7sp_head9add_instrEP8sp_instr(m, v101, v12)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v106 = base.B2i32(v102 != int32(0))
	goto L16
}
func F__ZN3LEX27make_item_plsql_cursor_attrEP3THDPK25st_mysql_const_lex_string19plsql_cursor_attr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v255 int64
	_ = v255
	var v257 int64
	_ = v257
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v313 int64
	_ = v313
	var v315 int32
	_ = v315
	var v321 int64
	_ = v321
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(32)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v14 == v6 {
		v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
		v83 = int32(0)
		F_my_error(m, int32(1324), v83, v12)
		mBase = m.M
		v87 = m.ExcPending
		if v87 != 0 {
			return int32(0)
		} else {
			v330 = v83
			m.G0 = v12 + int32(32)
			return v330
		}
	} else {
		v20 = F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m, v14, l2, v12+int32(28), int32(0))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
				v91 = int32(18561504)
				v92 = v25
				v93 = v6
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				v96 = int32(0)
				switch l3 {
				case 0:
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v99 = F_alloc_root(m, v97, int32(160))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v106 = m.ExcPending
						if v106 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v99 == int32(0) {
							v330 = v96
						} else {
							v109 = F__ZN4ItemC2EP3THD(m, v99, l1)
							mBase = m.M
							v110 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 8))) = v110
							v112 = int32(0)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+70)) = uint16(v112)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+16)) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+12)) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109)))) = int32(16363304)
							v120 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+68)))
							v122 = v120 & int32(65531)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+68)) = uint16(v122)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 120, 8))) = v110
							v126 = int32(1)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v109))+112)) = uint8(v126)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+104)) = v110
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+96)) = v112
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 152, 4))) = v112
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+144)) = v95
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+140)) = v93
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+136)) = v92
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+132)) = v91
							v140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
							v142 = v140 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v142)>>(uint(int64(32))%64))) != 0 {
								v147 = int32(-1)
							} else {
								v147 = base.I32_wrap_i64(v142)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+4)) = v147
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109)))) = int32(16433332)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+128)) = int32(16434232)
							v330 = v109
						}
						m.G0 = v12 + int32(32)
						return v330
					}
				case 1:
					v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v155 = F_alloc_root(m, v153, int32(160))
					mBase = m.M
					v156 = m.ExcPending
					if v156 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v162 = m.ExcPending
						if v162 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v155 == int32(0) {
							v330 = v96
						} else {
							v165 = F__ZN4ItemC2EP3THD(m, v155, l1)
							mBase = m.M
							v166 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 80, 8))) = v166
							v168 = int32(0)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+70)) = uint16(v168)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+16)) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+12)) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(16363304)
							v176 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)))
							v178 = v176 & int32(-5)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)) = uint16(v178)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 120, 8))) = v166
							v182 = int32(1)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v165))+112)) = uint8(v182)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+104)) = v166
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+96)) = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 152, 4))) = v168
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+144)) = v95
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+140)) = v93
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+136)) = v92
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+132)) = v91
							v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
							v198 = v196 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(32))%64))) != 0 {
								v203 = int32(-1)
							} else {
								v203 = base.I32_wrap_i64(v198)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+4)) = v203
							v206 = v178 | int32(1)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)) = uint16(v206)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(16434356)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+128)) = int32(16435256)
							v330 = v165
						}
						m.G0 = v12 + int32(32)
						return v330
					}
				case 2:
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v214 = F_alloc_root(m, v212, int32(160))
					mBase = m.M
					v215 = m.ExcPending
					if v215 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v221 = m.ExcPending
						if v221 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v214 == int32(0) {
							v330 = v96
						} else {
							v224 = F__ZN4ItemC2EP3THD(m, v214, l1)
							mBase = m.M
							v225 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 80, 8))) = v225
							v227 = int32(0)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+70)) = uint16(v227)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+16)) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+12)) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224)))) = int32(16363304)
							v235 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)))
							v237 = v235 & int32(-5)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)) = uint16(v237)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 120, 8))) = v225
							v241 = int32(1)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v224))+112)) = uint8(v241)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+104)) = v225
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+96)) = v227
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 152, 4))) = v227
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+144)) = v95
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+140)) = v93
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+136)) = v92
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+132)) = v91
							v255 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
							v257 = v255 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v257)>>(uint(int64(32))%64))) != 0 {
								v262 = int32(-1)
							} else {
								v262 = base.I32_wrap_i64(v257)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+4)) = v262
							v265 = v237 | int32(1)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)) = uint16(v265)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224)))) = int32(16435316)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+128)) = int32(16436216)
							v330 = v224
						}
						m.G0 = v12 + int32(32)
						return v330
					}
				case 3:
					v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					v273 = F_alloc_root(m, v271, int32(152))
					mBase = m.M
					v274 = m.ExcPending
					if v274 != 0 {
						m.ExcPending = 0
						m.G0 = v12
						F__ZSt9terminatev(m)
						mBase = m.M
						v280 = m.ExcPending
						if v280 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v273 == int32(0) {
							v330 = v96
						} else {
							v283 = F__ZN4ItemC2EP3THD(m, v273, l1)
							mBase = m.M
							v284 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 80, 8))) = v284
							v286 = int32(0)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+70)) = uint16(v286)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+16)) = int64(957777707015)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+12)) = int32(18522012)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283)))) = int32(16363304)
							v294 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)))
							v296 = v294 & int32(-5)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)) = uint16(v296)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 120, 8))) = v284
							v300 = int32(1)
							*(*uint8)(unsafe.Add(mBase, uint64(uint32(v283))+112)) = uint8(v300)
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+104)) = v284
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+96)) = v286
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 148, 4))) = v286
							*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+140)) = v95
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+136)) = v93
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+132)) = v92
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+128)) = v91
							v313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
							v315 = v296 | v300
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)) = uint16(v315)
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283)))) = int32(16366072)
							v321 = v313 * int64(21)
							if base.I32_wrap_i64(int64(base.Ui64(v321)>>(uint(int64(32))%64))) != 0 {
								v326 = int32(-1)
							} else {
								v326 = base.I32_wrap_i64(v321)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+4)) = v326
							v330 = v283
						}
						m.G0 = v12 + int32(32)
						return v330
					}
				default:
					v330 = v96
					m.G0 = v12 + int32(32)
					return v330
				}
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1037])))
				if v26 == int32(0) {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
					v83 = int32(0)
					F_my_error(m, int32(1324), v83, v12)
					mBase = m.M
					v87 = m.ExcPending
					if v87 != 0 {
						return int32(0)
					} else {
						v330 = v83
						m.G0 = v12 + int32(32)
						return v330
					}
				} else {
					v30 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v26, l2, int32(0))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						if v30 != 0 {
							v54 = v30
							v55 = int32(18561504)
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
							v65 = m.T0[v64].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v58, v59, int32(8519893), int32(13))
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return int32(0)
							} else {
								if v65 == int32(0) {
									v88 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+12))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v88
									v91 = v55
									v92 = v88
									v93 = int32(18561512)
									v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
									v96 = int32(0)
									switch l3 {
									case 0:
										v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v99 = F_alloc_root(m, v97, int32(160))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v106 = m.ExcPending
											if v106 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v99 == int32(0) {
												v330 = v96
											} else {
												v109 = F__ZN4ItemC2EP3THD(m, v99, l1)
												mBase = m.M
												v110 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 8))) = v110
												v112 = int32(0)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+70)) = uint16(v112)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+16)) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+12)) = int32(18522012)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109)))) = int32(16363304)
												v120 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+68)))
												v122 = v120 & int32(65531)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+68)) = uint16(v122)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 120, 8))) = v110
												v126 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(v109))+112)) = uint8(v126)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+104)) = v110
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+96)) = v112
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 152, 4))) = v112
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+144)) = v95
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+140)) = v93
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+136)) = v92
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+132)) = v91
												v140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
												v142 = v140 * int64(21)
												if base.I32_wrap_i64(int64(base.Ui64(v142)>>(uint(int64(32))%64))) != 0 {
													v147 = int32(-1)
												} else {
													v147 = base.I32_wrap_i64(v142)
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+4)) = v147
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109)))) = int32(16433332)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+128)) = int32(16434232)
												v330 = v109
											}
											m.G0 = v12 + int32(32)
											return v330
										}
									case 1:
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v155 = F_alloc_root(m, v153, int32(160))
										mBase = m.M
										v156 = m.ExcPending
										if v156 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v155 == int32(0) {
												v330 = v96
											} else {
												v165 = F__ZN4ItemC2EP3THD(m, v155, l1)
												mBase = m.M
												v166 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 80, 8))) = v166
												v168 = int32(0)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+70)) = uint16(v168)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+16)) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+12)) = int32(18522012)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(16363304)
												v176 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)))
												v178 = v176 & int32(-5)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)) = uint16(v178)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 120, 8))) = v166
												v182 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(v165))+112)) = uint8(v182)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+104)) = v166
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+96)) = v168
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 152, 4))) = v168
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+144)) = v95
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+140)) = v93
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+136)) = v92
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+132)) = v91
												v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
												v198 = v196 * int64(21)
												if base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(32))%64))) != 0 {
													v203 = int32(-1)
												} else {
													v203 = base.I32_wrap_i64(v198)
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+4)) = v203
												v206 = v178 | int32(1)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)) = uint16(v206)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(16434356)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+128)) = int32(16435256)
												v330 = v165
											}
											m.G0 = v12 + int32(32)
											return v330
										}
									case 2:
										v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v214 = F_alloc_root(m, v212, int32(160))
										mBase = m.M
										v215 = m.ExcPending
										if v215 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v221 = m.ExcPending
											if v221 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v214 == int32(0) {
												v330 = v96
											} else {
												v224 = F__ZN4ItemC2EP3THD(m, v214, l1)
												mBase = m.M
												v225 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 80, 8))) = v225
												v227 = int32(0)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+70)) = uint16(v227)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+16)) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+12)) = int32(18522012)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224)))) = int32(16363304)
												v235 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)))
												v237 = v235 & int32(-5)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)) = uint16(v237)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 120, 8))) = v225
												v241 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(v224))+112)) = uint8(v241)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+104)) = v225
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+96)) = v227
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 152, 4))) = v227
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+144)) = v95
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+140)) = v93
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+136)) = v92
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+132)) = v91
												v255 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
												v257 = v255 * int64(21)
												if base.I32_wrap_i64(int64(base.Ui64(v257)>>(uint(int64(32))%64))) != 0 {
													v262 = int32(-1)
												} else {
													v262 = base.I32_wrap_i64(v257)
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+4)) = v262
												v265 = v237 | int32(1)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)) = uint16(v265)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224)))) = int32(16435316)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+128)) = int32(16436216)
												v330 = v224
											}
											m.G0 = v12 + int32(32)
											return v330
										}
									case 3:
										v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v273 = F_alloc_root(m, v271, int32(152))
										mBase = m.M
										v274 = m.ExcPending
										if v274 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v280 = m.ExcPending
											if v280 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v273 == int32(0) {
												v330 = v96
											} else {
												v283 = F__ZN4ItemC2EP3THD(m, v273, l1)
												mBase = m.M
												v284 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 80, 8))) = v284
												v286 = int32(0)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+70)) = uint16(v286)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+16)) = int64(957777707015)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+12)) = int32(18522012)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283)))) = int32(16363304)
												v294 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)))
												v296 = v294 & int32(-5)
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)) = uint16(v296)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 120, 8))) = v284
												v300 = int32(1)
												*(*uint8)(unsafe.Add(mBase, uint64(uint32(v283))+112)) = uint8(v300)
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+104)) = v284
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+96)) = v286
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 148, 4))) = v286
												*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+140)) = v95
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+136)) = v93
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+132)) = v92
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+128)) = v91
												v313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
												v315 = v296 | v300
												*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)) = uint16(v315)
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283)))) = int32(16366072)
												v321 = v313 * int64(21)
												if base.I32_wrap_i64(int64(base.Ui64(v321)>>(uint(int64(32))%64))) != 0 {
													v326 = int32(-1)
												} else {
													v326 = base.I32_wrap_i64(v321)
												}
												*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+4)) = v326
												v330 = v283
											}
											m.G0 = v12 + int32(32)
											return v330
										}
									default:
										v330 = v96
										m.G0 = v12 + int32(32)
										return v330
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8519326)
									*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+16)) = v58
									v72 = int32(0)
									F_my_error(m, int32(4079), v72, v12+int32(16))
									mBase = m.M
									v78 = m.ExcPending
									if v78 != 0 {
										return int32(0)
									} else {
										v330 = v72
										m.G0 = v12 + int32(32)
										return v330
									}
								}
							}
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
							if v33 == int32(0) {
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
								v83 = int32(0)
								F_my_error(m, int32(1324), v83, v12)
								mBase = m.M
								v87 = m.ExcPending
								if v87 != 0 {
									return int32(0)
								} else {
									v330 = v83
									m.G0 = v12 + int32(32)
									return v330
								}
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 72, 4)))
								if v36 == int32(0) {
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
									v83 = int32(0)
									F_my_error(m, int32(1324), v83, v12)
									mBase = m.M
									v87 = m.ExcPending
									if v87 != 0 {
										return int32(0)
									} else {
										v330 = v83
										m.G0 = v12 + int32(32)
										return v330
									}
								} else {
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2328, 4)))
									v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 228, 4)))
									if v40 == int32(0) {
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
										v83 = int32(0)
										F_my_error(m, int32(1324), v83, v12)
										mBase = m.M
										v87 = m.ExcPending
										if v87 != 0 {
											return int32(0)
										} else {
											v330 = v83
											m.G0 = v12 + int32(32)
											return v330
										}
									} else {
										v43 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v39))+224))
										v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
										if v44 == int32(0) {
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
											v83 = int32(0)
											F_my_error(m, int32(1324), v83, v12)
											mBase = m.M
											v87 = m.ExcPending
											if v87 != 0 {
												return int32(0)
											} else {
												v330 = v83
												m.G0 = v12 + int32(32)
												return v330
											}
										} else {
											v48 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v44, l2, int32(1))
											mBase = m.M
											v49 = m.ExcPending
											if v49 != 0 {
												return int32(0)
											} else {
												if v48 == int32(0) {
													v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v81
													v83 = int32(0)
													F_my_error(m, int32(1324), v83, v12)
													mBase = m.M
													v87 = m.ExcPending
													if v87 != 0 {
														return int32(0)
													} else {
														v330 = v83
														m.G0 = v12 + int32(32)
														return v330
													}
												} else {
													v54 = v48
													v55 = int32(18561508)
													v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
													v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
													v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4)))
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522120, 0, 4)))
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 8, 4)))
													v65 = m.T0[v64].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18522012), v58, v59, int32(8519893), int32(13))
													mBase = m.M
													v66 = m.ExcPending
													if v66 != 0 {
														return int32(0)
													} else {
														if v65 == int32(0) {
															v88 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+12))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v88
															v91 = v55
															v92 = v88
															v93 = int32(18561512)
															v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
															v96 = int32(0)
															switch l3 {
															case 0:
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v99 = F_alloc_root(m, v97, int32(160))
																mBase = m.M
																v100 = m.ExcPending
																if v100 != 0 {
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v106 = m.ExcPending
																	if v106 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v99 == int32(0) {
																		v330 = v96
																	} else {
																		v109 = F__ZN4ItemC2EP3THD(m, v99, l1)
																		mBase = m.M
																		v110 = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 80, 8))) = v110
																		v112 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+70)) = uint16(v112)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+16)) = int64(957777707015)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+12)) = int32(18522012)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109)))) = int32(16363304)
																		v120 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+68)))
																		v122 = v120 & int32(65531)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v109))+68)) = uint16(v122)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 120, 8))) = v110
																		v126 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, uint64(uint32(v109))+112)) = uint8(v126)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+104)) = v110
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+96)) = v112
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 152, 4))) = v112
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v109))+144)) = v95
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+140)) = v93
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+136)) = v92
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+132)) = v91
																		v140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
																		v142 = v140 * int64(21)
																		if base.I32_wrap_i64(int64(base.Ui64(v142)>>(uint(int64(32))%64))) != 0 {
																			v147 = int32(-1)
																		} else {
																			v147 = base.I32_wrap_i64(v142)
																		}
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+4)) = v147
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109)))) = int32(16433332)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v109))+128)) = int32(16434232)
																		v330 = v109
																	}
																	m.G0 = v12 + int32(32)
																	return v330
																}
															case 1:
																v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v155 = F_alloc_root(m, v153, int32(160))
																mBase = m.M
																v156 = m.ExcPending
																if v156 != 0 {
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v162 = m.ExcPending
																	if v162 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v155 == int32(0) {
																		v330 = v96
																	} else {
																		v165 = F__ZN4ItemC2EP3THD(m, v155, l1)
																		mBase = m.M
																		v166 = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 80, 8))) = v166
																		v168 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+70)) = uint16(v168)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+16)) = int64(957777707015)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+12)) = int32(18522012)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(16363304)
																		v176 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)))
																		v178 = v176 & int32(-5)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)) = uint16(v178)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 120, 8))) = v166
																		v182 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, uint64(uint32(v165))+112)) = uint8(v182)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+104)) = v166
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+96)) = v168
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 152, 4))) = v168
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v165))+144)) = v95
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+140)) = v93
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+136)) = v92
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+132)) = v91
																		v196 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
																		v198 = v196 * int64(21)
																		if base.I32_wrap_i64(int64(base.Ui64(v198)>>(uint(int64(32))%64))) != 0 {
																			v203 = int32(-1)
																		} else {
																			v203 = base.I32_wrap_i64(v198)
																		}
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+4)) = v203
																		v206 = v178 | int32(1)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v165))+68)) = uint16(v206)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165)))) = int32(16434356)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v165))+128)) = int32(16435256)
																		v330 = v165
																	}
																	m.G0 = v12 + int32(32)
																	return v330
																}
															case 2:
																v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v214 = F_alloc_root(m, v212, int32(160))
																mBase = m.M
																v215 = m.ExcPending
																if v215 != 0 {
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v221 = m.ExcPending
																	if v221 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v214 == int32(0) {
																		v330 = v96
																	} else {
																		v224 = F__ZN4ItemC2EP3THD(m, v214, l1)
																		mBase = m.M
																		v225 = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 80, 8))) = v225
																		v227 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+70)) = uint16(v227)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+16)) = int64(957777707015)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+12)) = int32(18522012)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224)))) = int32(16363304)
																		v235 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)))
																		v237 = v235 & int32(-5)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)) = uint16(v237)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 120, 8))) = v225
																		v241 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, uint64(uint32(v224))+112)) = uint8(v241)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+104)) = v225
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+96)) = v227
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 152, 4))) = v227
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v224))+144)) = v95
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+140)) = v93
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+136)) = v92
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+132)) = v91
																		v255 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
																		v257 = v255 * int64(21)
																		if base.I32_wrap_i64(int64(base.Ui64(v257)>>(uint(int64(32))%64))) != 0 {
																			v262 = int32(-1)
																		} else {
																			v262 = base.I32_wrap_i64(v257)
																		}
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+4)) = v262
																		v265 = v237 | int32(1)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v224))+68)) = uint16(v265)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224)))) = int32(16435316)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v224))+128)) = int32(16436216)
																		v330 = v224
																	}
																	m.G0 = v12 + int32(32)
																	return v330
																}
															case 3:
																v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v273 = F_alloc_root(m, v271, int32(152))
																mBase = m.M
																v274 = m.ExcPending
																if v274 != 0 {
																	m.ExcPending = 0
																	m.G0 = v12
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v280 = m.ExcPending
																	if v280 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v273 == int32(0) {
																		v330 = v96
																	} else {
																		v283 = F__ZN4ItemC2EP3THD(m, v273, l1)
																		mBase = m.M
																		v284 = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 80, 8))) = v284
																		v286 = int32(0)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+70)) = uint16(v286)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+16)) = int64(957777707015)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+12)) = int32(18522012)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283)))) = int32(16363304)
																		v294 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)))
																		v296 = v294 & int32(-5)
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)) = uint16(v296)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 120, 8))) = v284
																		v300 = int32(1)
																		*(*uint8)(unsafe.Add(mBase, uint64(uint32(v283))+112)) = uint8(v300)
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+104)) = v284
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+96)) = v286
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 148, 4))) = v286
																		*(*int64)(unsafe.Add(mBase, uint64(uint32(v283))+140)) = v95
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+136)) = v93
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+132)) = v92
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+128)) = v91
																		v313 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
																		v315 = v296 | v300
																		*(*uint16)(unsafe.Add(mBase, uint64(uint32(v283))+68)) = uint16(v315)
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283)))) = int32(16366072)
																		v321 = v313 * int64(21)
																		if base.I32_wrap_i64(int64(base.Ui64(v321)>>(uint(int64(32))%64))) != 0 {
																			v326 = int32(-1)
																		} else {
																			v326 = base.I32_wrap_i64(v321)
																		}
																		*(*int32)(unsafe.Add(mBase, uint64(uint32(v283))+4)) = v326
																		v330 = v283
																	}
																	m.G0 = v12 + int32(32)
																	return v330
																}
															default:
																v330 = v96
																m.G0 = v12 + int32(32)
																return v330
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8519326)
															*(*int32)(unsafe.Add(mBase, uint64(uint32(v12))+16)) = v58
															v72 = int32(0)
															F_my_error(m, int32(4079), v72, v12+int32(16))
															mBase = m.M
															v78 = m.ExcPending
															if v78 != 0 {
																return int32(0)
															} else {
																v330 = v72
																m.G0 = v12 + int32(32)
																return v330
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX29create_outvar_lvalue_functionEP3THDRK16Lex_ident_sys_stP4ItemRK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v12 == int32(0) {
		v24 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
		if v24 == int32(0) {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
			v63 = int32(0)
			F_my_error(m, int32(1327), v63, v10)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return int32(0)
			} else {
				v68 = v63
				m.G0 = v10 + int32(16)
				return v68
			}
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4)))
			if v27 == int32(0) {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
				v63 = int32(0)
				F_my_error(m, int32(1327), v63, v10)
				mBase = m.M
				v67 = m.ExcPending
				if v67 != 0 {
					return int32(0)
				} else {
					v68 = v63
					m.G0 = v10 + int32(16)
					return v68
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2328, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 228, 4)))
				if v31 == int32(0) {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
					v63 = int32(0)
					F_my_error(m, int32(1327), v63, v10)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v68 = v63
						m.G0 = v10 + int32(16)
						return v68
					}
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v30))+224))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					if v35 == int32(0) {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
						v63 = int32(0)
						F_my_error(m, int32(1327), v63, v10)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v68 = v63
							m.G0 = v10 + int32(16)
							return v68
						}
					} else {
						v39 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v35, l2, int32(1))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							if v39 == int32(0) {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
								v63 = int32(0)
								F_my_error(m, int32(1327), v63, v10)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = v63
									m.G0 = v10 + int32(16)
									return v68
								}
							} else {
								v44 = v39
								v45 = int32(18561508)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v45
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v47
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
								v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 400, 4)))
								v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v49, l1, l2, l3, l4, v50, v10+int32(8), base.B2i32(v53 == int32(0)))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									v68 = v58
									m.G0 = v10 + int32(16)
									return v68
								}
							}
						}
					}
				}
			}
		}
	} else {
		v16 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v12, l2, int32(0))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			if v16 == int32(0) {
				v24 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
				if v24 == int32(0) {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
					v63 = int32(0)
					F_my_error(m, int32(1327), v63, v10)
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v68 = v63
						m.G0 = v10 + int32(16)
						return v68
					}
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 72, 4)))
					if v27 == int32(0) {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
						v63 = int32(0)
						F_my_error(m, int32(1327), v63, v10)
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v68 = v63
							m.G0 = v10 + int32(16)
							return v68
						}
					} else {
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2328, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 228, 4)))
						if v31 == int32(0) {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
							v63 = int32(0)
							F_my_error(m, int32(1327), v63, v10)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = v63
								m.G0 = v10 + int32(16)
								return v68
							}
						} else {
							v34 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v30))+224))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							if v35 == int32(0) {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
								v63 = int32(0)
								F_my_error(m, int32(1327), v63, v10)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = v63
									m.G0 = v10 + int32(16)
									return v68
								}
							} else {
								v39 = F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m, v35, l2, int32(1))
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
									return int32(0)
								} else {
									if v39 == int32(0) {
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
										v63 = int32(0)
										F_my_error(m, int32(1327), v63, v10)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											return int32(0)
										} else {
											v68 = v63
											m.G0 = v10 + int32(16)
											return v68
										}
									} else {
										v44 = v39
										v45 = int32(18561508)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v45
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v47
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
										v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
										v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 400, 4)))
										v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v49, l1, l2, l3, l4, v50, v10+int32(8), base.B2i32(v53 == int32(0)))
										mBase = m.M
										v59 = m.ExcPending
										if v59 != 0 {
											return int32(0)
										} else {
											v68 = v58
											m.G0 = v10 + int32(16)
											return v68
										}
									}
								}
							}
						}
					}
				}
			} else {
				v44 = v16
				v45 = int32(18561504)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v47
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
				v53 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2392))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 400, 4)))
				v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v49, l1, l2, l3, l4, v50, v10+int32(8), base.B2i32(v53 == int32(0)))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return int32(0)
				} else {
					v68 = v58
					m.G0 = v10 + int32(16)
					return v68
				}
			}
		}
	}
}
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v8+int32(8), l1, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = int64(0)
		} else {
		}
		v18 = int32(0)
		v19 = F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m, v8, l1, l3)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v19 != 0 {
				v31 = v18
				m.G0 = v8 + int32(16)
				return v31
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
				if v21 == int32(0) {
					v31 = v18
					m.G0 = v8 + int32(16)
					return v31
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v8))))
					if v24 == int32(0) {
						v31 = v18
						m.G0 = v8 + int32(16)
						return v31
					} else {
						v29 = F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_(m, l0, l1, v8+int32(8), v8)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							v31 = v29
							m.G0 = v8 + int32(16)
							return v31
						}
					}
				}
			}
		}
	}
}
func F__ZN3LEX32reset_n_backup_query_tables_listEP17Query_tables_list(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	base.MemoryCopy(m, l1, l0+int32(4), int32(80))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v8 != 0 {
		v15 = v12
	} else {
		v15 = l1 + int32(84)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4))) = v15
	base.Simd_p_fx575(m, l0, l1)
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 109, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 105, 8))) = v21
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+12)) = l0 + int32(8)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = int64(162)
	v30 = int32(0)
	base.MemoryFill(m, l0+int32(16), v30, int32(76))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+108)) = int64(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v30
	v38 = l0 + int32(88)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+96)) = v38
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+92)) = v38
	return
}
func F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int64
	_ = v25
	F_my_hash_free(m, l0+int32(20))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		base.MemoryCopy(m, l0+int32(4), l1, int32(80))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v12
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v14
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
		if v12 != 0 {
			v19 = v16
		} else {
			v19 = l0 + int32(88)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v19
		v22, v22__h = base.Simd_p_v128_load(m, l1, int32(92))
		base.Simd_p_v128_store(m, l0, int32(96), v22, v22__h)
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 105, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 109, 8))) = v25
		return
	}
}
func F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1376, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 100, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 4)))
	if v10 == v9 {
		return int32(0)
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v9))+41)))
		v15 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+24))
		if v10 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(0)
		} else {
		}
		v18 = F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m, l0, v9)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 == int32(0) {
				return int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+100)) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = v15
				v31 = v14 & int32(1)
				if v31 != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
					if v32 == int32(0) {
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1440, 4)))
						if v35 == v18 {
						} else {
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+1440)) = v18
						}
					}
					v39 = int32(0)
				} else {
					v39 = int32(2048)
				}
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 41, 1))))
				v43 = v40&int32(254) | v31
				*(*uint8)(unsafe.Add(mBase, uint64(uint32(v18))+41)) = uint8(v43)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 496, 4)))
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+496)) = v45&int32(-2049) | v39
				if v10 == int32(0) {
					v61 = v18
					v63 = int32(100)
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
					if v9 == v53 {
						v55 = v18
					} else {
						v55 = v53
					}
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+100)) = v55
					v57 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v10))+8))
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8)) = v57
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v10)))) = v18
					v61 = v10
					v63 = int32(4)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v18)), 0, 4))) = v61
				v66 = int32(0)
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1440, 4)))
				if v67 == v66 {
				} else {
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4)))
					if l1 == v70 {
					} else {
						v72 = int32(0)
						*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+1440)) = v72
						v74 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+12))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
						if v75 == v72 {
						} else {
							v80 = v75
							for {
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 41, 1))))
								if v84&int32(1) != 0 {
									*(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+1440)) = v80
								} else {
								}
								v88 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v80))))
								if v88 != 0 {
									v80 = v88
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				return v66
			}
		}
	}
}
func F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int64
	_ = v67
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v166 int64
	_ = v166
	var v167 int64
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v199 int32
	_ = v199
	var v206 int64
	_ = v206
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v246 int64
	_ = v246
	var v247 int64
	_ = v247
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int64
	_ = v372
	var v381 int32
	_ = v381
	var v385 int64
	_ = v385
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v421 int64
	_ = v421
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v470 int32
	_ = v470
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v491 int32
	_ = v491
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2332, 4)))
	if v10 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v500 != 0 {
		goto L132
	} else {
		goto L133
	}
L2:
	;
	v18 = v10
	goto L5
L3:
	;
	v481 = l0
	goto L4
L4:
	;
	v491 = v481
	v500 = int32(0)
	goto L1
L5:
	;
	v21 = F__ZN11With_clause18check_dependenciesEv(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v481 = l0
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v21 != 0 {
		v491 = l0
		v500 = int32(1)
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v25 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(16)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v30 == v25 {
		v299 = v25
		goto L10
	} else {
		goto L11
	}
L10:
	;
	m.G0 = v28 + int32(16)
	if v299 != 0 {
		v491 = l0
		v500 = int32(1)
		goto L1
	} else {
		goto L79
	}
L11:
	;
	v34 = v30
	goto L12
L12:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 1))))
	if v42 != int32(1) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v139 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	if v139 == int32(0) {
		v299 = v25
		goto L10
	} else {
		goto L37
	}
L14:
	;
	v138 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v34))+4))
	if v138 != 0 {
		v34 = v138
		goto L12
	} else {
		goto L36
	}
L15:
	;
	v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v34))+76))
	if v45 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v107 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v34))+124))
	v112 = v107 + int32(12)
	goto L32
L17:
	;
	v47 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v34))+8)))
	v49 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v34))+32))
	v52 = v34
	v53 = v34
	goto L18
L18:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 128, 1))))
	if v59 != int32(1) {
		v81 = v53
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v83 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v34))+76))
	if v83 == v34 {
		goto L16
	} else {
		goto L28
	}
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v52))+4))
	if v82 != 0 {
		v52 = v82
		v53 = v81
		goto L18
	} else {
		goto L27
	}
L21:
	;
	if v34 != v52 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v63 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v52))+32))
	if v63&(int64(1)<<(uint(v47)%64)) == int64(0) {
		v81 = v53
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v52))+76)) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 76, 4))) = v52
	v75 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v34))+56))
	v77 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v52))+8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v34))+56)) = v75 | int64(1)<<(uint(v77)%64)
	v81 = v52
	goto L20
L25:
	;
	v67 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v52))+8)))
	if int64(base.Ui64(v49)>>(uint(v67)%64))&int64(1) == int64(0) {
		v81 = v53
		goto L20
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L19
L28:
	;
	v85 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v34))+56))
	v88 = v83
	goto L29
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 8))) = v85
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 76, 4)))
	if v96 != v34 {
		v88 = v96
		goto L29
	} else {
		goto L31
	}
L30:
	;
	goto L16
L31:
	;
	goto L30
L32:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	if v119 == int32(0) {
		goto L14
	} else {
		goto L34
	}
L33:
	;
	v127 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 136, 1))) = uint8(v127)
	goto L14
L34:
	;
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 664, 8)))
	v123 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v34))+56))
	if v122&v123 != int64(0) {
		v112 = v119
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	goto L13
L37:
	;
	v143 = v139
	goto L38
L38:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 128, 1))))
	if v151 != int32(1) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v288 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v143))+104))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v289
	F_my_error(m, v281, int32(0), v28)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L7
	} else {
		goto L78
	}
L40:
	;
	goto L39
L41:
	;
	v278 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v143))+4))
	if v278 != 0 {
		v143 = v278
		goto L38
	} else {
		goto L77
	}
L42:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 136, 1))))
	if v154 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v155 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v143))+76))
	if v143 != v155 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v256 = v143
	goto L71
L46:
	;
	v160 = v155
	goto L49
L47:
	;
	v176 = v155
	goto L48
L48:
	;
	if v143 != v176 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 56, 8)))
	v167 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v160))+24))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v160))+48)) = v166 & v167
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 76, 4)))
	if v170 != v143 {
		v160 = v170
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v172 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v143))+76))
	v176 = v172
	goto L48
L51:
	;
	goto L50
L52:
	;
	v186 = v176
	goto L55
L53:
	;
	goto L54
L54:
	;
	v237 = v143
	goto L67
L55:
	;
	v192 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v143))+76))
	if v143 != v192 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4))))
	v199 = v192
	goto L60
L58:
	;
	goto L59
L59:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 76, 4)))
	if v224 != v143 {
		v186 = v224
		goto L55
	} else {
		goto L66
	}
L60:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 48, 8)))
	if v206&(int64(1)<<(uint(v195)%64)) != int64(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v199))+48)) = v210 | v206
	goto L64
L63:
	;
	goto L64
L64:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 76, 4)))
	if v213 != v143 {
		v199 = v213
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	goto L56
L67:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 76, 4)))
	if v244 == v143 {
		goto L41
	} else {
		goto L69
	}
L68:
	;
	v281 = int32(4006)
	goto L40
L69:
	;
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 48, 8)))
	v247 = int64(*(*uint32)(unsafe.Add(mBase, uint64(uint32(v244))+8)))
	if int64(base.Ui64(v246)>>(uint(v247)%64))&int64(1) == int64(0) {
		v237 = v244
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 76, 4)))
	if v143 == v263 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L41
L73:
	;
	v281 = int32(4005)
	goto L40
L74:
	;
	goto L75
L75:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 136, 1))))
	if v266 == int32(0) {
		v256 = v263
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v299 = v25
	goto L10
L78:
	;
	v299 = int32(1)
	goto L10
L79:
	;
	v308 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v18))+8))
	if v308 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v313 = v308
	goto L83
L81:
	;
	goto L82
L82:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	if v480 != 0 {
		v18 = v480
		goto L5
	} else {
		goto L131
	}
L83:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 128, 1))))
	if v318 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	v321 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v313))+124))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 24, 4))) = int32(1)
	v327 = v322
	v328 = v322
	goto L88
L86:
	;
	goto L87
L87:
	;
	v470 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v313))+4))
	if v470 != 0 {
		v313 = v470
		goto L83
	} else {
		goto L130
	}
L88:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v335 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v313))+56))
	v336 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 664, 8)))
	if v335&v336 == int64(0) {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 140, 4))) = v455
	v457 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v313))+124))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 24, 4))) = int32(5)
	goto L87
L90:
	;
	if v334 != 0 {
		v327 = v455
		v328 = v334
		goto L88
	} else {
		goto L129
	}
L91:
	;
	if v328 != v327 {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	v371 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v313))+72))
	if v371 != 0 {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v341 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+4))
	if v334 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v350 = v334
	goto L96
L96:
	;
	v351 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v313))+124))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 12, 4)))
	if v327 != v352 {
		v455 = v350
		goto L90
	} else {
		goto L100
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4))) = v341
	v343 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))))
	v345 = v343
	goto L99
L98:
	;
	v345 = int32(0)
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4))) = v328
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v328)))) = v327
	v350 = v327
	goto L96
L100:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 24, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+24))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v327))+24)) = v355
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+24)) = v354
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 496, 4)))
	v359 = int32(-2049)
	v361 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+496))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v327))+496)) = v358&v359 | v361&int32(2048)
	v366 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+496))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+496)) = v366 & v359
	v370 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))))
	v455 = v370
	goto L90
L101:
	;
	v455 = v327
	goto L90
L102:
	;
	v372 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v313))+64))
	if v372&v335 != int64(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v381 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v328))+12))
	if v381 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v313))+72)) = v453
	goto L101
L105:
	;
	v453 = int32(0)
	goto L104
L106:
	;
	goto L107
L107:
	;
	v385 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v313))+56))
	v386 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v313))))
	v390 = v381
	goto L108
L108:
	;
	v398 = v390 + int32(12)
	goto L111
L109:
	;
	v453 = int32(0)
	goto L104
L110:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	if v444 != 0 {
		v390 = v444
		goto L108
	} else {
		goto L128
	}
L111:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	if v403 == int32(0) {
		goto L110
	} else {
		goto L113
	}
L112:
	;
	v453 = v438
	goto L104
L113:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 324, 4)))
	if v406 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L112
L115:
	;
	v408 = v406
	goto L118
L116:
	;
	goto L117
L117:
	;
	v434 = F__ZN12With_element31find_first_sq_rec_ref_in_selectEP13st_select_lex(m, v313, v403)
	mBase = m.M
	if v434 == int32(0) {
		v398 = v403
		goto L111
	} else {
		goto L127
	}
L118:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 180, 4)))
	if v414 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	goto L117
L120:
	;
	v426 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v408))))
	if v426 != 0 {
		v408 = v426
		goto L118
	} else {
		goto L126
	}
L121:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 600, 4)))
	if v415 != 0 {
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v416 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v408))+184))
	if v416 == int32(0) {
		goto L120
	} else {
		goto L123
	}
L123:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 4)))
	if v419 != v386 {
		goto L120
	} else {
		goto L124
	}
L124:
	;
	v421 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v408))+200))
	if v385&v421 != int64(0) {
		v438 = v408
		goto L114
	} else {
		goto L125
	}
L125:
	;
	goto L120
L126:
	;
	goto L119
L127:
	;
	v438 = v434
	goto L114
L128:
	;
	goto L109
L129:
	;
	goto L89
L130:
	;
	goto L84
L131:
	;
	goto L6
L132:
	;
	return int32(1)
L133:
	;
	goto L134
L134:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 4058, 1))))
	if v503&int32(32) == int32(0) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	return int32(0)
L136:
	;
	goto L137
L137:
	;
	v510 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v491))+8))
	v511 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v491))+12))
	v513 = F__ZN3LEX25resolve_references_to_cteEP10TABLE_LISTPS1_P18st_select_lex_unit(m, v491, v510, v511, int32(0))
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L7
	} else {
		goto L138
	}
L138:
	;
	return v513
}
func F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v146 int32
	_ = v146
	v15 = m.G0
	goto L1
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v18 = F_alloc_root(m, v16, int32(20))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v28 = int32(1)
	if v18 == int32(0) {
		v146 = v28
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return v146
L8:
	;
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v18))+8)) = v31
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7192, 1))))
	if v36&int32(16) != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v40 = int64(0)
	goto L11
L10:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v40 = v39
	goto L11
L11:
	;
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v18)))) = v40
	if l2 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
	v51 = int32(0) - l2<<(uint(int32(2))%32)
	v59 = l2
	goto L15
L13:
	;
	goto L14
L14:
	;
	v106 = F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m, l0, l1, l2, l5, l6)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L23
	}
L15:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 60, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v64<<(uint(int32(2))%32)+v51)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 144, 4))) = v18
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v69))+24)) = v47
	v72 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	v73 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v69))))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v69))+64)) = v73
	v76 = v69 + int32(24)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 324, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32) int32)(m, v47, v76)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v91 = v59 - int32(1)
	if v91 != 0 {
		v51 = v51 + int32(4)
		v59 = v91
		goto L15
	} else {
		goto L22
	}
L18:
	;
	if v79 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	v82 = F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m, v76, l1, v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if v82 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v84 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v69))+52))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v69))+52)) = v84 | int32(32768)
	goto L17
L22:
	;
	goto L16
L23:
	;
	if v106 != 0 {
		v146 = v28
		goto L7
	} else {
		goto L24
	}
L24:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v108))+80)) = v109 | int32(8192)
	v113 = int32(0)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 52, 4))) = v113
	v117 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[924])))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2336, 4)))
	if v118 == int32(18586424) {
		v146 = v113
		goto L7
	} else {
		goto L25
	}
L25:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v117))+2336)) = v121
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2344, 4)))
	v125 = v123 - int32(1)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v117))+2344)) = v125
	if v125 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v117))+2340)) = v117 + int32(2336)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	if v132 == int32(0) {
		v146 = v113
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v135 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v132)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	v146 = v135
	goto L7
}
func F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v6 = F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name(m, v5, l1)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			v12 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060))
			if v12 == int32(0) {
				v19 = int32(0)
			} else {
				v17 = v12 - int32(1)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+3060)) = v17
				v19 = v17
			}
			v20 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792))
			if v20 == int32(18586424) {
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2792)) = v23
				v25 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2800))
				v27 = v25 - int32(1)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2800)) = v27
				if v27 != 0 {
				} else {
					*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2796)) = l0 + int32(2792)
				}
			}
			if v19 == int32(0) {
				v35 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2104))
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2104)) = v35 & int32(-16777217)
				v47 = l0 + int32(1608)
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19<<(uint(int32(2))%32)+int32(2800))), 0, 4)))
				v47 = v46
			}
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320)) = v47
		} else {
		}
		return v6
	}
}
func F__ZN3THD11change_userEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v46 int32
	_ = v46
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v53 int32
	_ = v53
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v161 int64
	_ = v161
	var v162 int64
	_ = v162
	var v165 int64
	_ = v165
	var v166 int64
	_ = v166
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v197 int64
	_ = v197
	var v198 int64
	_ = v198
	var v201 int64
	_ = v201
	var v202 int64
	_ = v202
	var v205 int64
	_ = v205
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v223 int64
	_ = v223
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	v2 = int32(0)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7544, 1))))
	if v7 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = F___pthread_mutex_lock(m, int32(27406220))
	mBase = m.M
	v12 = int32(27404824)
	v14 = l0 + int32(2784)
	v15 = int32(0)
	v29 = base.B2i32(base.Ui32(l0+int32(3784)) <= base.Ui32(v12)) | base.B2i32(base.Ui32(int32(27405824)) <= base.Ui32(v14))
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10454, 1))))
	if v239 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L4:
	;
	v233 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[959]))) = uint8(v233)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+3928)) = int64(0)
	v238 = F___pthread_mutex_unlock(m, int32(27406220))
	mBase = m.M
	goto L3
L5:
	;
	v35 = v15
	goto L8
L6:
	;
	v72 = v15
	v74 = v14
	goto L7
L7:
	;
	v77 = v12 + v72
	v81 = v15
	goto L11
L8:
	;
	v43 = v12 + v35
	v44 = int32(0)
	v46 = v14 + v35
	base.Simd_p_fx314(m, v43, v14, v35, v46)
	v64 = v35 + int32(32)
	if v64 != int32(992) {
		v35 = v64
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v72 = int32(992)
	v74 = l0 + int32(3776)
	goto L7
L10:
	;
	goto L9
L11:
	;
	v88 = v81 + v77
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v74)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v88)))) = v89 + v91
	v95 = v81 + int32(4)
	if v95 != int32(8) {
		v81 = v95
		goto L11
	} else {
		goto L13
	}
L12:
	;
	if v29 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v107 = v95 - int32(1000)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v161 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1000, 8)))
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1000, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[961])) = v161 + v162
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1008, 8)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1008, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[962])) = v165 + v166
	v169 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1016, 8)))
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1016, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[963])) = v169 + v170
	v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1024, 8)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1024, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[964])) = v173 + v174
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1032, 8)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1032, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[965])) = v177 + v178
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1040, 8)))
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1040, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[966])) = v181 + v182
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1072, 8)))
	v186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1072, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[967])) = v185 + v186
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1080, 8)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1080, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[968])) = v189 + v190
	v193 = *(*int64)(unsafe.Add(mBase, _consts[969]))
	v194 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+1048))
	*(*int64)(unsafe.Add(mBase, _consts[969])) = v193 + v194
	v197 = *(*int64)(unsafe.Add(mBase, _consts[970]))
	v198 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+1056))
	*(*int64)(unsafe.Add(mBase, _consts[970])) = v197 + v198
	v201 = *(*int64)(unsafe.Add(mBase, _consts[971]))
	v202 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v14))+1064))
	*(*int64)(unsafe.Add(mBase, _consts[971])) = v201 + v202
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27404824, 1088, 8)))
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1088, 8)))
	*(*int64)(unsafe.Add(mBase, _consts[972])) = v205 + v206
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1144, 8)))
	goto L20
L17:
	;
	v114 = v107 + v77
	v115 = int32(1000)
	v116 = v114 + v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4)))
	v118 = v107 + v74
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v115)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v116)))) = v117 + v121
	v124 = int32(1004)
	v125 = v114 + v124
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v124)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v125)))) = v126 + v129
	v132 = int32(1008)
	v133 = v114 + v132
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v132)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v133)))) = v134 + v137
	v140 = int32(1012)
	v141 = v114 + v140
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v140)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v141)))) = v142 + v145
	v149 = v107 + int32(16)
	if int32(0)-v72 != v149 {
		v107 = v149
		goto L17
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	goto L18
L20:
	;
	v212 = m.G0
	v214 = v212 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4))) = int32(27405968)
	v217 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v214))+12))
	v218 = int32(0)
	v219 = base.AtomicRmwAdd64(m, v217, v218, v209)
	v223 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27398048), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27405952, 0, 8))) = v223
	goto L4
L23:
	;
	F__ZN3THD7cleanupEv(m, l0)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v244 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[960]))) = uint8(v244)
	v246 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639])))
	if v246 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	return
L27:
	;
	goto L25
L28:
	;
	v248 = l0 + int32(5244)
	v249 = F___pthread_mutex_lock(m, v248)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639]))) = int32(0)
	v252 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[638])))
	if v252 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v260 = m.G1
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(368))), 0, 4)))
	goto L35
L31:
	;
	F_my_free(m, v252)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L26
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v257 = F___pthread_mutex_unlock(m, v248)
	mBase = m.M
	goto L30
L34:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[638]))) = int32(0)
	goto L33
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4))) = int32(0)
	v266 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	if v266 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 136, 4))) = int32(0)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 688, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 44, 4)))
	if v271 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	F__ZN12Warning_info5clearEy(m, v270, int64(0))
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L26
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	F__ZN3THD4initEv(m, l0)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L26
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	v279 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[975])))
	if v279 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v280 = int32(27406696)
	v281 = F___pthread_mutex_lock(m, v280)
	mBase = m.M
	v282 = int32(27398352)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398352, 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[975])))
	*(*int32)(unsafe.Add(mBase, _consts[976])) = v284 - v285
	v289 = F___pthread_mutex_unlock(m, v280)
	mBase = m.M
	goto L46
L45:
	;
	goto L46
L46:
	;
	F_my_hash_reset(m, l0+int32(5336))
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L26
	} else {
		goto L47
	}
L47:
	;
	F_my_hash_reset(m, l0+int32(5272))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L26
	} else {
		goto L48
	}
L48:
	;
	v296 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[977]))) = v296
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414896, 0, 4)))
	v311 = F_my_hash_init2(m, v300, l0+int32(1664), v296, int32(18485312), int32(16), v296, v296, int32(10636), int32(10637), int32(2))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L26
	} else {
		goto L49
	}
L49:
	;
	v314 = *(*int32)(unsafe.Add(mBase, _consts[978]))
	v317 = int32(0)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v326 = F_my_hash_init2(m, v314, l0+int32(7332), v317, v319, int32(16), v317, v317, int32(10638), int32(10639), int32(2))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L26
	} else {
		goto L50
	}
L50:
	;
	F__ZN9Sp_caches15sp_caches_clearEv(m, l0+int32(244))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L26
	} else {
		goto L51
	}
L51:
	;
	v333 = l0 + int32(268)
	v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+272))
	if v334 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	F_delete_dynamic(m, v333)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L26
	} else {
		goto L69
	}
L53:
	;
	v338 = v296
	v339 = v334
	v341 = v2
	goto L54
L54:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v338)), 0, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 72, 4)))
	if v346 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v350 == int32(0) {
		goto L52
	} else {
		goto L61
	}
L56:
	;
	v347 = F__ZN9sp_cursor5closeEP3THD(m, v345, l0)
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L26
	} else {
		goto L59
	}
L57:
	;
	v350 = v339
	goto L58
L58:
	;
	v354 = v341 + int32(1)
	if base.Ui32(v354) < base.Ui32(v350) {
		v338 = v338 + int32(4)
		v339 = v350
		v341 = v354
		goto L54
	} else {
		goto L60
	}
L59:
	;
	v349 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+272))
	v350 = v349
	goto L58
L60:
	;
	goto L55
L61:
	;
	v358 = int32(0)
	v361 = v358
	v362 = v350
	v363 = v358
	goto L62
L62:
	;
	v366 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v333))))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366+v361)), 0, 4)))
	if v368 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L52
L64:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	m.T0[v370].(func(*base.Module, int32))(m, v368)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L26
	} else {
		goto L67
	}
L65:
	;
	v374 = v362
	goto L66
L66:
	;
	v378 = v363 + int32(1)
	if base.Ui32(v378) < base.Ui32(v374) {
		v361 = v361 + int32(4)
		v362 = v374
		v363 = v378
		goto L62
	} else {
		goto L68
	}
L67:
	;
	v373 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+272))
	v374 = v373
	goto L66
L68:
	;
	goto L63
L69:
	;
	v388 = int32(0)
	*(*uint16)(unsafe.Add(mBase, uint64(uint32(l0))+28)) = uint16(v388)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+264)) = v388
	F__ZN17Opt_trace_context13delete_tracesEv(m, l0+int32(10272))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L26
	} else {
		goto L70
	}
L70:
	;
	v397 = F_thd_get_ha_data(m, l0, int32(27471048))
	mBase = m.M
	goto L71
L71:
	;
	if v397 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v399 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	return
L75:
	;
	goto L74
L76:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 132, 4)))
	if v400 != int32(-1) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	F_truncate_io_cache(m, v397+int32(8))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L26
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 396, 4)))
	if v407 == int32(-1) {
		goto L75
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	F_truncate_io_cache(m, v397+int32(272))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L26
	} else {
		goto L82
	}
L82:
	;
	goto L75
}
func F__ZN3THD11parse_errorEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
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
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	v9 = m.G0
	v11 = v9 - int32(544)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 596, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v19 < int32(0) {
		v22 = int32(16)
	} else {
		v22 = int32(28)
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v22)), 0, 4)))
	if v24 != 0 {
		v26 = v24
	} else {
		v26 = int32(8953159)
	}
	v27 = F_strlen(m, v26)
	mBase = m.M
	v28 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2484))
	v30 = v11 + int32(20)
	v32 = int32(512)
	base.MemoryFill(m, v30, int32(0), v32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 540, 4))) = v28
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+536)) = v27
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+532)) = v26
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+16)) = int32(16060348)
	v39 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v14))+256))
	v41 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v30, v32, v26, v27, v28)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return
	} else {
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+8)) = v43
		*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+4)) = v30
		*(*int32)(unsafe.Add(mBase, uint64(uint32(v11)))) = v15
		F_my_printf_error(m, int32(1064), v39, int32(0), v11)
		mBase = m.M
		v50 = m.ExcPending
		if v50 != 0 {
			return
		} else {
			m.G0 = v11 + int32(544)
			return
		}
	}
}
func F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v73 int64
	_ = v73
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
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	F__ZN3THD21print_aborted_warningEjPKc(m, l0, int32(8793424))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if base.Ui32(int32(12)) <= base.Ui32(v9) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639])))
	v13 = v12
	goto L5
L4:
	;
	v13 = l1
	goto L5
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639])))
	if base.Ui32(v13) < base.Ui32(v14) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if base.Ui32(v13-int32(12)) <= base.Ui32(int32(-12)) {
		goto L24
	} else {
		goto L25
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639]))) = v13
	if l2 == int32(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v19 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v24 = F_my_malloc(m, int32(260), int32(16))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L12
	}
L10:
	;
	v29 = v19
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = l2
	v31 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[638])))
	goto L16
L12:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[638]))) = v24
	if v24 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v29 = v24
	goto L11
L14:
	;
	goto L6
L15:
	;
	goto L14
L16:
	;
	v36 = v31 + int32(4)
	v37 = l3
	v38 = int32(255)
	goto L19
L18:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v54)
	goto L15
L19:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v40)
	if v40 == int32(0) {
		goto L15
	} else {
		goto L21
	}
L20:
	;
	goto L18
L21:
	;
	v44 = int32(1)
	v45 = v36 + v44
	v49 = v38 - v44
	if v49 != 0 {
		v36 = v45
		v37 = v37 + v44
		v38 = v49
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v139 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	if v139 != 0 {
		goto L52
	} else {
		goto L53
	}
L24:
	;
	v65 = m.G1
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(372))), 0, 4)))
	goto L28
L25:
	;
	goto L26
L26:
	;
	v96 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639])))
	if v96 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L27:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v83 != 0 {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	if v68 == l0 {
		goto L27
	} else {
		goto L29
	}
L29:
	;
	v70 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[954])))
	v73 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27406184), int32(0), 8)))))
	if v70 == v73 {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v75 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[956])))
	if v75 == int32(0) {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 220, 4)))
	v80 = m.T0[v79].(func(*base.Module, int32, int32) int32)(m, v75, int32(3))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	if v13 == int32(0) {
		goto L23
	} else {
		goto L38
	}
L34:
	;
	v84 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+1208))
	if v84 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 28, 4)))
	if v87 == int32(0) {
		goto L33
	} else {
		goto L36
	}
L36:
	;
	m.T0[v87].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	goto L26
L39:
	;
	v120 = m.G0
	v122 = v120 - int32(16)
	m.G0 = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = v119
	v130 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(3291), int32(1), int32(8), v122+int32(12))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L1
	} else {
		goto L50
	}
L40:
	;
	v99 = int32(0)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10632, 4)))
	if v100 == v99 {
		v119 = v99
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v115 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639])))
	if v115&int32(1) != 0 {
		goto L47
	} else {
		goto L48
	}
L43:
	;
	v103 = m.G1
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(372))), 0, 4)))
	goto L44
L44:
	;
	if v106 != l0 {
		v119 = v99
		goto L39
	} else {
		goto L45
	}
L45:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, l0+int32(10624), int32(0))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v119 = v99
	goto L39
L47:
	;
	v118 = int32(100)
	goto L49
L48:
	;
	v118 = int32(50)
	goto L49
L49:
	;
	v119 = v118
	goto L39
L50:
	;
	m.G0 = v122 + int32(16)
	goto L23
L51:
	;
	return
L52:
	;
	v142 = F___pthread_mutex_lock(m, v139+int32(56))
	mBase = m.M
	goto L56
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	v149 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 96, 4)))
	if v150 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	v145 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[958])))
	if v145 != 0 {
		goto L55
	} else {
		goto L59
	}
L58:
	;
	v146 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 136, 4))) = int32(1)
	goto L55
L59:
	;
	goto L58
L60:
	;
	v178 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	v181 = F___pthread_mutex_unlock(m, v178+int32(56))
	mBase = m.M
	goto L54
L61:
	;
	v153 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v149))+92))
	if v153 == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v159 = int32(40)
	goto L63
L63:
	;
	v160 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 92, 4)))
	v162 = F___pthread_mutex_trylock(m, v161)
	mBase = m.M
	v163 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 96, 4)))
	v165 = F_pthread_cond_broadcast(m, v164)
	mBase = m.M
	if v162 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L60
L65:
	;
	v168 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[953])))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 92, 4)))
	v170 = F___pthread_mutex_unlock(m, v169)
	mBase = m.M
	goto L60
L66:
	;
	goto L67
L67:
	;
	F_my_sleep(m, int32(50000))
	mBase = m.M
	v174 = v159 - int32(1)
	if v174 != 0 {
		v159 = v174
		goto L63
	} else {
		goto L68
	}
L68:
	;
	goto L64
}
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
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
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	v6 = l0 + int32(5244)
	v7 = F___pthread_mutex_lock(m, v6)
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v26 = v10
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[639])))
		switch v12 - int32(4) {
		case 0, 1:
			v26 = int32(1317)
		default:
			v24 = int32(0)
			v26 = v24
		case 4, 5:
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
			if v18 != 0 {
				v19 = int32(4192)
			} else {
				v19 = int32(1969)
			}
			v26 = v19
		case 6:
			v26 = int32(4052)
		case 8, 9, 10, 11:
			v24 = int32(1927)
			v26 = v24
		case 12, 13:
			v26 = int32(1053)
		case 14, 15:
			v26 = int32(1159)
		}
	}
	if v26 != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[638])))
		if v27 != 0 {
			v45 = v27 + int32(4)
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2516))
			v31 = int32(1000)
			v34 = base.I32_div_s(v26-v31, v31)
			v35 = int32(2)
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v34<<(uint(v35)%32))), 0, 4)))
			v40 = base.I32_rem_s(v26, v31)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v40<<(uint(v35)%32))), 0, 4)))
			v45 = v44
		}
		F_my_message(m, v26, v45, int32(0))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return
		} else {
			v50 = F___pthread_mutex_unlock(m, v6)
			mBase = m.M
			return
		}
	} else {
		v50 = F___pthread_mutex_unlock(m, v6)
		mBase = m.M
		return
	}
}
func F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+180)) = v6 | int32(2)
	if l2|l3 == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473516, 0, 4)))
		if v15&l4 != 0 {
			v36 = int32(1)
		} else {
			v18, v18__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l1, int32(16), v18, v18__h)
			base.Simd_p_v128_store(m, l1, int32(0), v18, v18__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(1)
			v36 = int32(0)
		}
		return v36
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
		m.T0[v27].(func(*base.Module, int32, int32, int32))(m, v25, l1, l2)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = l3
			v36 = int32(0)
			return v36
		}
	}
}
func F__ZN3THD18raise_error_printfEjz(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v11 = int32(1000)
	v14 = base.I32_div_u_s(l1-v11, v11)
	v15 = int32(2)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v14<<(uint(v15)%32))), 0, 4)))
	v20 = base.I32_rem_u_s(l1, v11)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v20<<(uint(v15)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 524, 4))) = l2
	v27 = F_my_vsnprintf(m, v8, int32(512), v24, l2)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return
	} else {
		F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m, l0, l1, int32(16782152), int32(2), v8)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return
		} else {
			m.G0 = v8 + int32(528)
			return
		}
	}
}
func F__ZN3THD19send_explain_fieldsEP13select_resulthb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4058, 1))))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v9))+8)) = v9 + int32(4)
	if v16&v8 != 0 {
		F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb(m, l0, v9+int32(4), l3)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, l1, v9+int32(4), int32(0))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 == int32(0) {
					v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, l1, v9+int32(4), int32(3))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = v47
						m.G0 = v9 + int32(16)
						return v49
					}
				} else {
					v49 = int32(1)
					m.G0 = v9 + int32(16)
					return v49
				}
			}
		}
	} else {
		F__ZN3THD23make_explain_field_listER4ListI4ItemEhb(m, l0, v9+int32(4), l2, l3)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
			v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, l1, v9+int32(4), int32(0))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return int32(0)
			} else {
				if v38 == int32(0) {
					v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 28, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, l1, v9+int32(4), int32(3))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = v47
						m.G0 = v9 + int32(16)
						return v49
					}
				} else {
					v49 = int32(1)
					m.G0 = v9 + int32(16)
					return v49
				}
			}
		}
	}
}
func F__ZN3THD20collect_unit_resultsEyy(m *base.Module, l0 int32, l1 int64, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16548, 4)))
	if v9 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = l2
		*(*int64)(unsafe.Add(mBase, uint64(uint32(v7)))) = l1
		v12 = F_insert_dynamic(m, v9, v7)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v11 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v19 = v11
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 848, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v19))+340))
	if v24 != l2 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	if v23 != 0 {
		v19 = v23
		goto L3
	} else {
		goto L48
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v19))+336))
	v27 = int32(0)
	if l2 == v27 {
		v51 = v27
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v51 != 0 {
		goto L5
	} else {
		goto L16
	}
L8:
	;
	goto L7
L9:
	;
	v32 = v26
	v33 = l1
	v34 = l2
	goto L10
L10:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v38 == v39 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v51 = v38 - v39
	goto L8
L12:
	;
	v41 = int32(1)
	v46 = v34 - v41
	if v46 != 0 {
		v32 = v32 + v41
		v33 = v33 + v41
		v34 = v46
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v51 = v27
	goto L8
L16:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 856, 4)))
	switch l3 {
	case 0:
		goto L20
	case 1:
		goto L19
	case 2:
		goto L18
	default:
		goto L1
	}
L17:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 476, 4)))
	if v96 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L18:
	;
	if v54 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L19:
	;
	v76 = v54
	goto L25
L20:
	;
	v61 = v54
	goto L21
L21:
	;
	if v61 == int32(0) {
		goto L1
	} else {
		goto L23
	}
L22:
	;
	v91 = v61
	goto L17
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 16, 4)))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 376, 8)))
	if v67 <= int64(0) {
		v61 = v66
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	if v76 == int32(0) {
		goto L1
	} else {
		goto L27
	}
L26:
	;
	v91 = v76
	goto L17
L27:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
	v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 376, 8)))
	if v82 != int64(0) {
		v76 = v81
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v91 = v54
	goto L17
L30:
	;
	v103 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v91))+20))
	v104 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v91))+16))
	if v104 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 527, 1))))
	if v99&int32(1) != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	return v91
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 20, 4))) = v103
	goto L35
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = v104
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v108 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, l0, v107, v91)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	F__Z8closefrmP5TABLE(m, v91)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	F_my_free(m, v91)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L36
	} else {
		goto L39
	}
L39:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v116 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v120 = base.AtomicRmwSub32(m, int32(0), int32(27397992), int32(1))
	goto L42
L41:
	;
	goto L42
L42:
	;
	v121 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v19))+856))
	if v121 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v126 = F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m, l0, v19, v19+int32(352))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L36
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v129 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v10))))
	if v129 != 0 {
		v19 = v129
		goto L3
	} else {
		goto L47
	}
L46:
	;
	return v126
L47:
	;
	goto L1
L48:
	;
	goto L4
}
func F__ZN3THD21decide_logging_formatEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int64
	_ = v9
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int64
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int64
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int64
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v283 int64
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int64
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v303 int64
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int64
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int64
	_ = v345
	var v346 int64
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int64
	_ = v359
	var v361 int64
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v447 int32
	_ = v447
	var v451 int64
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v471 int64
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v480 int64
	_ = v480
	var v481 int64
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int64
	_ = v498
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v764 int32
	_ = v764
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v820 int32
	_ = v820
	var v827, v827__h uint64
	_, _ = v827, v827__h
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v940 int64
	_ = v940
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v959 int32
	_ = v959
	var v991 int32
	_ = v991
	var v995 int32
	_ = v995
	var v997 int32
	_ = v997
	var v998 int64
	_ = v998
	var v999 int64
	_ = v999
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1071 int32
	_ = v1071
	v3 = int32(0)
	v9 = int64(0)
	v30 = m.G0
	v32 = v30 + int32(-64)
	m.G0 = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9616, 4))) = v3
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v37 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v32 - int32(-64)
	return v1071
L2:
	;
	v1071 = int32(-1)
	goto L1
L3:
	;
	v1071 = int32(0)
	goto L1
L4:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+1906)))
	if v40&int32(4) == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320))
	if v45 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L6:
	;
	v471 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+1904))
	v472 = int32(0)
	v474 = F_thd_get_ha_data(m, l0, int32(27471048))
	mBase = m.M
	if v474 == v472 {
		v493 = v472
		goto L122
	} else {
		goto L123
	}
L7:
	;
	v447 = v438
	v451 = v439
	v452 = v440
	v454 = v3
	v455 = v3
	v457 = v3
	v459 = v3
	v460 = v3
	v464 = v441
	goto L6
L8:
	;
	v434 = int32(0)
	F_my_error(m, int32(4033), v434, v434)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L62
	} else {
		goto L120
	}
L9:
	;
	v356 = int32(0)
	v358 = base.B2i32(v337 != v356) & v341
	v359 = int64(8589934592)
	v361 = int64(33)
	v364 = v338 & base.I32_wrap_i64(int64(base.Ui64(v346&v359)>>(uint(v361)%64)))
	v370 = v334 & base.I32_wrap_i64(int64(base.Ui64(v345&v359)>>(uint(v361)%64)))
	v372 = base.B2i32(v340 == v356)
	if v45 == int32(2) {
		goto L101
	} else {
		goto L102
	}
L10:
	;
	v438 = int32(1)
	v439 = int64(51539607552)
	v440 = base.B2i32(v45 == int32(2))
	v441 = v121
	goto L7
L11:
	;
	v128 = l1
	v133 = v3
	v135 = int64(51539607552)
	v136 = v3
	v137 = v3
	v139 = v3
	v140 = v3
	v141 = v3
	v142 = v3
	v143 = v3
	v144 = v3
	v145 = v3
	v146 = v3
	v149 = v9
	v150 = v9
	v151 = v3
	v152 = v3
	v153 = v3
	v154 = v3
	goto L37
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402848, 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100))
	v55 = v49 + int32(200)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 196, 4)))
	if v55 == v56 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	goto L14
L14:
	;
	v121 = l0 + int32(9968)
	if l1 == int32(0) {
		goto L10
	} else {
		goto L36
	}
L15:
	;
	if v112 == int32(0) {
		v1071 = v3
		goto L1
	} else {
		goto L33
	}
L16:
	;
	v112 = v106
	goto L15
L17:
	;
	v58 = int32(1)
	if v50 == int32(0) {
		v106 = v58
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	if v50 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v62 = v49 + int32(216)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 212, 4)))
	if v62 == v63 {
		v106 = v58
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v69 = v49 + int32(212)
	goto L22
L22:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v76 = base.B2i32(v72 == v62) | base.B2i32(v72 == int32(0))
	if v76 != 0 {
		v106 = v76
		goto L16
	} else {
		goto L24
	}
L23:
	;
	v106 = v76
	goto L16
L24:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
	v80 = F_strcmp(m, v79, v50)
	mBase = m.M
	if v80 != 0 {
		v69 = v72 + int32(8)
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v112 = int32(1)
	goto L15
L27:
	;
	goto L28
L28:
	;
	v88 = v49 + int32(196)
	goto L29
L29:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v93 = int32(0)
	v95 = base.B2i32(v91 != v55) & base.B2i32(v91 != v93)
	if v95 == v93 {
		v106 = v95
		goto L16
	} else {
		goto L31
	}
L30:
	;
	v106 = v95
	goto L16
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 12, 4)))
	v101 = F_strcmp(m, v100, v50)
	mBase = m.M
	if v101 != 0 {
		v88 = v91 + int32(8)
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9968, 4)))
	if v115 != 0 {
		goto L8
	} else {
		goto L34
	}
L34:
	;
	v117 = l0 + int32(9968)
	if l1 != 0 {
		v124 = v117
		goto L11
	} else {
		goto L35
	}
L35:
	;
	v438 = int32(1)
	v439 = int64(51539607552)
	v440 = v3
	v441 = v117
	goto L7
L36:
	;
	v124 = v121
	goto L11
L37:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 180, 4)))
	if v155 != 0 {
		v331 = v133
		v333 = v135
		v334 = v136
		v335 = v137
		v337 = v139
		v338 = v140
		v339 = v141
		v340 = v142
		v341 = v143
		v342 = v144
		v343 = v145
		v344 = v146
		v345 = v149
		v346 = v150
		v347 = v151
		v348 = v152
		v349 = v153
		v350 = v154
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L9
L39:
	;
	v351 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))+4))
	if v351 != 0 {
		v128 = v351
		v133 = v331
		v135 = v333
		v136 = v334
		v137 = v335
		v139 = v337
		v140 = v338
		v141 = v339
		v142 = v340
		v143 = v341
		v144 = v342
		v145 = v343
		v146 = v344
		v149 = v345
		v150 = v346
		v151 = v347
		v152 = v348
		v153 = v349
		v154 = v350
		goto L37
	} else {
		goto L100
	}
L40:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 244, 4)))
	if v156 != 0 {
		v331 = v133
		v333 = v135
		v334 = v136
		v335 = v137
		v337 = v139
		v338 = v140
		v339 = v141
		v340 = v142
		v341 = v143
		v342 = v144
		v343 = v145
		v344 = v146
		v345 = v149
		v346 = v150
		v347 = v151
		v348 = v152
		v349 = v153
		v350 = v154
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v157 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))+224))
	if v157 != 0 {
		v331 = v133
		v333 = v135
		v334 = v136
		v335 = v137
		v337 = v139
		v338 = v140
		v339 = v141
		v340 = v142
		v341 = v143
		v342 = v144
		v343 = v145
		v344 = v146
		v345 = v149
		v346 = v150
		v347 = v151
		v348 = v152
		v349 = v153
		v350 = v154
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v158 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))+148))
	if v158 == int32(0) {
		v331 = v133
		v333 = v135
		v334 = v136
		v335 = v137
		v337 = v139
		v338 = v140
		v339 = v141
		v340 = v142
		v341 = v143
		v342 = v144
		v343 = v145
		v344 = v146
		v345 = v149
		v346 = v150
		v347 = v151
		v348 = v152
		v349 = v153
		v350 = v154
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v161 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))+64))
	if v161 != 0 {
		v331 = v133
		v333 = v135
		v334 = v136
		v335 = v137
		v337 = v139
		v338 = v140
		v339 = v141
		v340 = v142
		v341 = v143
		v342 = v144
		v343 = v145
		v344 = v146
		v345 = v149
		v346 = v150
		v347 = v151
		v348 = v152
		v349 = v153
		v350 = v154
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 8)))
	v164 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v158))))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 636, 4)))
	if v165 != int32(1) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4))) = int32(2)
	v172 = v163 & int64(-34359738369)
	goto L47
L46:
	;
	v172 = v163
	goto L47
L47:
	;
	v173 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 725, 1))))
	if v174 == int32(1) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v331 = v133
	v333 = v135
	v334 = v136
	v335 = v137
	v337 = v139
	v338 = v140
	v339 = v141
	v340 = v142 + int32(1)
	v341 = v143
	v342 = v144
	v343 = v145
	v344 = v146
	v345 = v149
	v346 = v150
	v347 = v151
	v348 = v152
	v349 = v153
	v350 = v154
	goto L39
L49:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v173))+108)) = v177 | int32(4)
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 556, 4)))
	if int32(6) < v181 {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	v185 = v173
	goto L51
L51:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 16, 4)))
	if v186 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v184 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v185 = v184
	goto L51
L53:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v190 = base.B2i32(v128 == v187) | v141
	goto L55
L54:
	;
	v190 = v141
	goto L55
L55:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 652, 4)))
	if v191 == int32(2) {
		v214 = v146
		v215 = v151
		v216 = v152
		v217 = v153
		v218 = v154
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v219 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))+556))
	if int32(7) <= v219 {
		goto L64
	} else {
		goto L65
	}
L57:
	;
	v194 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v128))+556))
	if v194 < int32(7) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v214 = v146
	v215 = v151
	v216 = v152
	v217 = v153
	v218 = int32(1)
	goto L56
L59:
	;
	goto L60
L60:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 132, 4)))
	if v198 == int32(0) {
		v214 = v146
		v215 = v151
		v216 = v152
		v217 = v153
		v218 = v154
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v201 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v164))+696))
	v206 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v158))+4))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 796, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32) int32)(m, v206)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	return int32(0)
L63:
	;
	v214 = base.B2i32(v201 != int32(0)) | v146
	v215 = v209
	v216 = v190
	v217 = int32(1)
	v218 = v154
	goto L56
L64:
	;
	v222 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v158))+4))
	if v133 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v282 = v133
	v283 = v135
	v284 = v136
	v286 = v143
	v287 = v144
	v288 = v145
	v289 = v149
	goto L66
L66:
	;
	v290 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	if v291 == int32(1) {
		goto L87
	} else {
		goto L88
	}
L67:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 84, 4)))
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 730, 1))))
	if v234 != int32(1) {
		v252 = v145
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 112, 4)))
	v231 = v225
	v232 = v136
	goto L67
L69:
	;
	goto L70
L70:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 112, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 112, 4)))
	v231 = v228
	v232 = base.B2i32(v227 != v228) | v136
	goto L67
L71:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v128))+578)))
	if v255 == int32(1) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v237 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238<<(uint(int32(2))%32))), 27475920, 4)))
	if v241&int32(512) == int32(0) {
		v252 = v145
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v252 = base.B2i32(v241&int32(4194304) == int32(0)) | v145
	goto L71
L74:
	;
	v258 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 112, 4)))
	v262 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v222))+16))
	v266 = base.B2i32(v262&int64(281474976710657) == int64(0))
	if v262&int64(281474976710657) == int64(0) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v282 = v158
	v283 = v172 & v135
	v284 = v232
	v286 = int32(1)
	v287 = base.B2i32(v233 == int32(19)) | v144
	v288 = v252
	v289 = v172 | v149
	goto L66
L77:
	;
	v267 = int32(64)
	goto L79
L78:
	;
	v267 = int32(128)
	goto L79
L79:
	;
	if v262&int64(281474976710657) == int64(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v270 = int32(16)
	goto L82
L81:
	;
	v270 = int32(32)
	goto L82
L82:
	;
	v271 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v164))+552))
	if v271 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v272 = v267
	goto L85
L84:
	;
	v272 = v270
	goto L85
L85:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+112)) = v259 | v272
	goto L76
L86:
	;
	if v137 != 0 {
		goto L97
	} else {
		goto L98
	}
L87:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 3328, 4)))
	if v294&int32(1) == int32(0) {
		goto L86
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 112, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v158))+4))
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 16, 8)))
	v307 = base.B2i32(v303&int64(281474976710657) != int64(0))
	if v303&int64(281474976710657) != int64(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L89
L91:
	;
	v308 = int32(8)
	goto L93
L92:
	;
	v308 = int32(4)
	goto L93
L93:
	;
	v311 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v164))+552))
	if v311 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v312 = v308
	goto L96
L95:
	;
	v312 = int32(1) << (uint(v307) % 32)
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v290))+112)) = v299 | v312
	goto L86
L97:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 112, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v158))+4))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 112, 4)))
	v325 = base.B2i32(v320 != v322) | v140
	goto L99
L98:
	;
	v325 = v140
	goto L99
L99:
	;
	v331 = v282
	v333 = v283
	v334 = v284
	v335 = v158
	v337 = v139 + int32(1)
	v338 = v325
	v339 = v190
	v340 = v142
	v341 = v286
	v342 = v287
	v343 = v288
	v344 = v214
	v345 = v289
	v346 = v172 | v150
	v347 = v215
	v348 = v216
	v349 = v217
	v350 = v218
	goto L39
L100:
	;
	goto L38
L101:
	;
	v447 = v372
	v451 = v333
	v452 = int32(1)
	v454 = v364
	v455 = v370
	v457 = v358
	v459 = v341
	v460 = v342
	v464 = v124
	goto L6
L102:
	;
	goto L103
L103:
	;
	if v349&v350 != 0 {
		goto L110
	} else {
		goto L111
	}
L104:
	;
	v421 = int32(0)
	v422 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 4)))
	if base.B2i32(v423 != v421)&v348 == v421 {
		v447 = v372
		v451 = v333
		v452 = v421
		v454 = v364
		v455 = v370
		v457 = v358
		v459 = v341
		v460 = v342
		v464 = v124
		goto L6
	} else {
		goto L119
	}
L105:
	;
	v415 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v415))+108)) = v416 | int32(1048576)
	goto L104
L106:
	;
	v405 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v405))+108)) = v406 | int32(64)
	if v347&int32(1) == int32(0) {
		goto L104
	} else {
		goto L118
	}
L107:
	;
	if v347&int32(1) != 0 {
		goto L105
	} else {
		goto L117
	}
L108:
	;
	if v343&int32(1) != 0 {
		goto L106
	} else {
		goto L116
	}
L109:
	;
	v389 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v389))+108)) = v390 | int32(524288)
	if v343&int32(1) == int32(0) {
		goto L107
	} else {
		goto L115
	}
L110:
	;
	v377 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v377))+108)) = v378 | int32(4096)
	if v344&int32(1) != 0 {
		goto L109
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	if v344&int32(1) == int32(0) {
		goto L108
	} else {
		goto L114
	}
L113:
	;
	goto L108
L114:
	;
	goto L109
L115:
	;
	goto L106
L116:
	;
	goto L107
L117:
	;
	goto L104
L118:
	;
	goto L105
L119:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v422))+108)) = v429 | int32(8)
	v447 = v372
	v451 = v333
	v452 = v421
	v454 = v364
	v455 = v370
	v457 = v358
	v459 = v341
	v460 = v342
	v464 = v124
	goto L6
L120:
	;
	goto L2
L121:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10356, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v496 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+2455)))
	v498 = v471 & int64(1572864)
	if v498 == int64(0) {
		goto L127
	} else {
		goto L128
	}
L122:
	;
	goto L121
L123:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 496, 4)))
	if v478 != 0 {
		v493 = int32(1)
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v480 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 528, 4))))
	v481 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v474))+272))
	v482 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v474))+312))
	v483 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v474))+304))
	if v480 == v481+base.I64_extend_i32_s(v482-v483) {
		v493 = int32(0)
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v474))+500)))
	v493 = base.B2i32(v488&int32(10) != int32(0))
	goto L122
L126:
	;
	v527 = int32(512)
	v528 = int32(33)
	if base.B2i32(v525&v528 == v528)&base.B2i32(base.Ui32(v494) <= base.Ui32(int32(1))) != 0 {
		v556 = v527
		goto L140
	} else {
		goto L141
	}
L127:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 112, 4)))
	v525 = v501
	v526 = int32(0)
	goto L126
L128:
	;
	goto L129
L129:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 112, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503<<(uint(int32(2))%32))), 27474112, 4)))
	if v496&int32(255) != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v511 = int32(240)
	goto L132
L131:
	;
	v511 = int32(15)
	goto L132
L132:
	;
	if v493 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v514 = int32(204)
	goto L135
L134:
	;
	v514 = int32(51)
	goto L135
L135:
	;
	if base.Ui32(int32(1)) < base.Ui32(v494) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v520 = int32(85)
	goto L138
L137:
	;
	v520 = int32(170)
	goto L138
L138:
	;
	v525 = v503
	v526 = base.B2i32(v506&(v511&v514&v520) != int32(0))
	goto L126
L139:
	;
	if v455 != 0 {
		goto L151
	} else {
		goto L152
	}
L140:
	;
	v557 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v495))+108))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v495))+108)) = v557 | v556
	goto L139
L141:
	;
	if v525&int32(128) != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if int32(base.Ui32(v525)>>(uint(int32(5))%32))&base.B2i32(v498 != int64(0))&v493 == int32(0) {
		goto L139
	} else {
		goto L148
	}
L143:
	;
	if (base.B2i32(base.Ui32(v494) < base.Ui32(int32(2)))&v525|v526)&int32(1) == int32(0) {
		goto L142
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	if v526 != 0 {
		v556 = v527
		goto L140
	} else {
		goto L147
	}
L146:
	;
	v556 = v527
	goto L140
L147:
	;
	goto L142
L148:
	;
	if v496&int32(255) != 0 {
		goto L139
	} else {
		goto L149
	}
L149:
	;
	v556 = int32(128)
	goto L140
L150:
	;
	if v451&int64(51539607552) == int64(0) {
		goto L157
	} else {
		goto L158
	}
L151:
	;
	v561 = int32(1667)
	v563 = int32(0)
	F_my_error(m, v561, v563, v563)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L62
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v567 = int32(0)
	if v454 == v567 {
		v576 = v567
		goto L150
	} else {
		goto L155
	}
L154:
	;
	v576 = v561
	goto L150
L155:
	;
	v570 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v570))+108)) = v571 | int32(256)
	v576 = v567
	goto L150
L156:
	;
	v787 = int32(1)
	v788 = int32(-1)
	if (v447|(v457^v788))&v787 != 0 {
		goto L208
	} else {
		goto L209
	}
L157:
	;
	v581 = int32(1661)
	v583 = int32(0)
	F_my_error(m, v581, v583, v583)
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L62
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v587 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 108, 4)))
	if v451&int64(17179869184) == int64(0) {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	v764 = v581
	goto L156
L161:
	;
	v753 = int32(0)
	F_my_error(m, int32(1662), v753, v753)
	mBase = m.M
	v756 = m.ExcPending
	if v756 != 0 {
		goto L62
	} else {
		goto L206
	}
L162:
	;
	if v588&int32(4194304) != 0 {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	goto L164
L164:
	;
	if v45 == int32(1) {
		goto L184
	} else {
		goto L185
	}
L165:
	;
	v596 = int32(0)
	F_my_error(m, int32(1664), v596, v596)
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L62
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	if v452 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L168:
	;
	v764 = int32(1661)
	goto L156
L169:
	;
	v619 = v617 & int32(4194303)
	if v619 == int32(0) {
		v764 = v576
		goto L156
	} else {
		goto L176
	}
L170:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	if v603 == int32(0) {
		v617 = v588
		goto L169
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v606 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 4, 4)))
	v608 = int32(2)
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607<<(uint(v608)%32))), 27475921, 1))))
	goto L174
L173:
	;
	goto L172
L174:
	;
	if int32(base.Ui32(v610&v608)>>(uint(int32(1))%32)) != 0 {
		goto L161
	} else {
		goto L175
	}
L175:
	;
	v615 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 108, 4)))
	v617 = v616
	goto L169
L176:
	;
	v626 = int32(0)
	v628 = int32(16786592)
	v630 = v576
	goto L177
L177:
	;
	if int32(base.Ui32(v619)>>(uint(v626)%32))&int32(1) != 0 {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v764 = v680
	goto L156
L179:
	;
	v656 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2516))
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
	v658 = int32(1000)
	v661 = base.I32_div_s(v657-v658, v658)
	v662 = int32(2)
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656+v661<<(uint(v662)%32))), 0, 4)))
	v667 = base.I32_rem_s(v657, v658)
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665+v667<<(uint(v662)%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 4))) = v671
	v673 = int32(1663)
	F_my_error(m, v673, int32(0), v30+int32(-48))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L62
	} else {
		goto L182
	}
L180:
	;
	v680 = v630
	goto L181
L181:
	;
	v684 = v626 + int32(1)
	if v684 != int32(22) {
		v626 = v684
		v628 = v628 + int32(4)
		v630 = v680
		goto L177
	} else {
		goto L183
	}
L182:
	;
	v680 = v673
	goto L181
L183:
	;
	goto L178
L184:
	;
	if v588&int32(4194304) != 0 {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	if v588&int32(4194303) != 0 {
		goto L200
	} else {
		goto L201
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[322]))) = int32(2)
	v764 = v576
	goto L156
L188:
	;
	goto L189
L189:
	;
	if v451&int64(34359738368) != int64(0) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	if v459 == int32(0) {
		v764 = v576
		goto L156
	} else {
		goto L198
	}
L191:
	;
	v697 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 4, 4)))
	v699 = int32(2)
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698<<(uint(v699)%32))), 27475921, 1))))
	goto L192
L192:
	;
	if int32(base.Ui32(v701&v699)>>(uint(int32(1))%32)) == int32(0) {
		goto L190
	} else {
		goto L193
	}
L193:
	;
	v708 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 112, 1))))
	if v709&int32(48) == int32(0) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[322]))) = int32(2)
	v764 = v576
	goto L156
L195:
	;
	goto L196
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4))) = int32(8953159)
	F_my_error(m, int32(1665), int32(0), v30+int32(-32))
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L62
	} else {
		goto L197
	}
L197:
	;
	v764 = int32(1661)
	goto L156
L198:
	;
	v727 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 108, 4)))
	v730 = v728 & int32(4194303)
	if v730 == int32(0) {
		v764 = v576
		goto L156
	} else {
		goto L199
	}
L199:
	;
	v733 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1024])))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1024]))) = v733 | v730
	v764 = v576
	goto L156
L200:
	;
	v747 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320))
	v748 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[937])))
	if v747|v748 != 0 {
		v764 = v576
		goto L156
	} else {
		goto L205
	}
L201:
	;
	if v588&int32(4194304) != 0 {
		goto L200
	} else {
		goto L202
	}
L202:
	;
	if v451&int64(34359738368) == int64(0) {
		goto L200
	} else {
		goto L203
	}
L203:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	if v744 == int32(0) {
		v764 = v576
		goto L156
	} else {
		goto L204
	}
L204:
	;
	goto L200
L205:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[322]))) = int32(2)
	v764 = v576
	goto L156
L206:
	;
	v764 = int32(1661)
	goto L156
L207:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1018]))) = v805
	if v764 != 0 {
		v1071 = v788
		goto L1
	} else {
		goto L216
	}
L208:
	;
	if v447 != 0 {
		goto L211
	} else {
		goto L212
	}
L209:
	;
	goto L210
L210:
	;
	v797 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[322])))
	if v797 == int32(2) {
		v805 = v787
		goto L207
	} else {
		goto L214
	}
L211:
	;
	v796 = int32(1)
	goto L213
L212:
	;
	v796 = int32(2)
	goto L213
L213:
	;
	v805 = v796
	goto L207
L214:
	;
	v801 = int32(0)
	F_my_error(m, int32(1844), v801, v801)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L62
	} else {
		goto L215
	}
L215:
	;
	goto L2
L216:
	;
	if v460&int32(1) == int32(0) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	if v459 == int32(0) {
		goto L3
	} else {
		goto L262
	}
L218:
	;
	v811 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+2320))
	if v811 != int32(2) {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	v814 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 4, 4)))
	v820 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815<<(uint(int32(2))%32)+int32(27475920))), 2, 2))))
	if v820&int32(260) == int32(0) {
		goto L217
	} else {
		goto L220
	}
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4))) = int32(18521900)
	v827, v827__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v32, int32(40), v827, v827__h)
	v830 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 2))) = uint16(v830)
	v833 = v30 + int32(-24)
	v835 = l1
	goto L221
L221:
	;
	goto L224
L223:
	;
	v959 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v835))+4))
	v835 = v959
	goto L221
L224:
	;
	if v835 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L225:
	;
	goto L223
L226:
	;
	v939 = int32(m.ExcTag)
	v940 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v32
	v943 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 56, 1))))
	if v943 == int32(1) {
		goto L254
	} else {
		goto L255
	}
L227:
	;
	v865 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+44))
	if v865 != 0 {
		goto L230
	} else {
		goto L231
	}
L228:
	;
	goto L229
L229:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 180, 4)))
	if v907 != 0 {
		goto L223
	} else {
		goto L245
	}
L230:
	;
	v866 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+48))
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v866)), 4, 4)))
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867<<(uint(int32(2))%32))), 27475920, 4)))
	v871 = int32(1)
	v876 = F__ZN13Binary_string7replaceEjjPKcj(m, v833, v865-v871, v871, int32(8863664), v871)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L226
	} else {
		goto L233
	}
L231:
	;
	goto L232
L232:
	;
	v893 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v32))+56)))
	if v893 != int32(1) {
		goto L217
	} else {
		goto L239
	}
L233:
	;
	v878 = F__ZN13Binary_string5c_ptrEv(m, v833)
	mBase = m.M
	v879 = m.ExcPending
	if v879 != 0 {
		goto L226
	} else {
		goto L234
	}
L234:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+4)) = v878
	if v870&int32(262144) != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v885 = int32(8774536)
	goto L237
L236:
	;
	v885 = int32(8773739)
	goto L237
L237:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v32)))) = v885
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1105), int32(8902780), v32)
	mBase = m.M
	v891 = m.ExcPending
	if v891 != 0 {
		goto L226
	} else {
		goto L238
	}
L238:
	;
	goto L232
L239:
	;
	v896 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v32))+56)) = uint8(v896)
	goto L240
L240:
	;
	v898 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+40))
	F_my_free(m, v898)
	mBase = m.M
	v900 = m.ExcPending
	if v900 != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L226
	} else {
		goto L244
	}
L243:
	;
	goto L217
L244:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L245:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 244, 4)))
	if v908 != 0 {
		goto L223
	} else {
		goto L246
	}
L246:
	;
	v909 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v835))+224))
	if v909 != 0 {
		goto L223
	} else {
		goto L247
	}
L247:
	;
	v910 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v835))+148))
	if v910 == int32(0) {
		goto L223
	} else {
		goto L248
	}
L248:
	;
	v913 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v835))+64))
	if v913 != 0 {
		goto L223
	} else {
		goto L249
	}
L249:
	;
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 4, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 112, 4)))
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v915)), 84, 4)))
	if v916 != int32(19) {
		goto L223
	} else {
		goto L250
	}
L250:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 556, 4)))
	if v919 < int32(7) {
		goto L223
	} else {
		goto L251
	}
L251:
	;
	v924 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v835))+28))
	v925 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v835))+32))
	v926 = F__ZN6String6appendEPKcm(m, v30+int32(-28), v924, v925)
	mBase = m.M
	v927 = m.ExcPending
	if v927 != 0 {
		goto L226
	} else {
		goto L252
	}
L252:
	;
	v928 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 63, 1))) = uint8(v928)
	v935 = F__ZN6String6appendEPKcm(m, v30+int32(-28), v30+int32(-1), int32(1))
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L226
	} else {
		goto L253
	}
L253:
	;
	goto L225
L254:
	;
	v946 = int32(0)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v32))+56)) = uint8(v946)
	goto L257
L255:
	;
	goto L256
L256:
	;
	{
		m.ExcTag = uint32(v939)
		m.ExcVals[0] = uint64(v940)
		m.ExcPending = 1
	}
	goto L62
L257:
	;
	v948 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v32))+40))
	F_my_free(m, v948)
	mBase = m.M
	v950 = m.ExcPending
	if v950 != 0 {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	goto L256
L259:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L62
	} else {
		goto L261
	}
L260:
	;
	goto L258
L261:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L262:
	;
	v991 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[322])))
	if v991 != int32(2) {
		goto L3
	} else {
		goto L263
	}
L263:
	;
	v995 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+208))
	if v995 != 0 {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	goto L3
L265:
	;
	v997 = v995
	goto L268
L266:
	;
	goto L267
L267:
	;
	goto L264
L268:
	;
	v998 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 376, 8)))
	v999 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[692])))
	if v998 != v999 {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	goto L267
L270:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v997))+8))
	if v1006 != 0 {
		v997 = v1006
		goto L268
	} else {
		goto L273
	}
L271:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 492, 4)))
	if v1001 != int32(1) {
		goto L270
	} else {
		goto L272
	}
L272:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v997))+4))
	v1005 = F__ZN7handler23prepare_for_row_loggingEv(m, v1004)
	mBase = m.M
	goto L270
L273:
	;
	goto L269
}
func F__ZN3THD24leave_locked_tables_modeEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v7 != int32(1) {
	} else {
		v11 = l0 + int32(296)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 92, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+88))
		*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+92)) = v13
		*(*int32)(unsafe.Add(mBase, uint64(uint32(v11))+88)) = v12
		v17 = l0 + int32(388)
		v19 = l0 + int32(384)
		if v12 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v19
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v22 = v21
		} else {
			v22 = v13
		}
		if v22 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v17
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			if v26 == int32(0) {
			} else {
				v30 = v26
				for {
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v30))+12))
					if v36 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = v35
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v36
					v40 = v30 + int32(12)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v41
					if v41 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v40
					} else {
					}
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v19)))) = v30
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v30))+16)) = v19
					if v36 != 0 {
						v30 = v36
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(9940))), 4, 4)))
		if v54 != 0 {
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
			v63 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+12))
			if v63 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4))) = v62
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v63
			v67 = v54 + int32(12)
			v69 = l0 + int32(388)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v70
			if v70 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4))) = v67
			} else {
			}
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v69)))) = v54
			*(*int32)(unsafe.Add(mBase, uint64(uint32(v54))+16)) = v69
		} else {
		}
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
		if v75 != 0 {
			v77 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1016])))
			if v77 != 0 {
				v81 = l0 + int32(7204)
				v85 = int32(0)
				for {
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
					if base.Ui32(v85) < base.Ui32(v89) {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 20, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v85*int32(12))), 8, 4)))
						v96 = v95
					} else {
						v96 = int32(0)
					}
					v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
					if v97 == int32(0) {
					} else {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 664, 4)))
						if v100 == int32(0) {
						} else {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v100))+12))
							if v109 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 4))) = v108
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v109
							v113 = v100 + int32(12)
							v115 = l0 + int32(388)
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = v116
							if v116 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v113
							} else {
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v115)))) = v100
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v100))+16)) = v115
						}
					}
					v123 = v85 + int32(1)
					v124 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1016])))
					if base.Ui32(v123) < base.Ui32(v124) {
						v85 = v123
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
		} else {
		}
		v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7280, 4)))
		if v138 == int32(0) {
		} else {
			v142 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1017])))
			if v142 != 0 {
				v146 = l0 + int32(7268)
				v150 = int32(0)
				for {
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 12, 4)))
					if base.Ui32(v150) < base.Ui32(v154) {
						v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 20, 4)))
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v150*int32(12))), 8, 4)))
						v161 = v160
					} else {
						v161 = int32(0)
					}
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4)))
					v169 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v162))+12))
					if v169 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 16, 4))) = v168
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v169
					v173 = v162 + int32(12)
					v175 = l0 + int32(388)
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v176
					if v176 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4))) = v173
					} else {
					}
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v175)))) = v162
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v162))+16)) = v175
					v182 = v150 + int32(1)
					v183 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[1017])))
					if base.Ui32(v182) < base.Ui32(v183) {
						v150 = v182
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
		}
	}
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+232)) = int32(0)
	return
}
func F__ZN3THD24set_status_no_index_usedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+uint64(_consts[845]))) = v2 | int32(32)
	return
}
func F__ZN3THD25make_string_literal_ncharERK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v78 int64
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v11 != 0 {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v31 = F_alloc_root(m, v29, int32(84))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v31 == int32(0) {
				return int32(0)
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406112, 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
				v46 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
				v48 = F__ZN4ItemC2EP3THD(m, v31, l0)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = int32(16283964)
				*(*int32)(unsafe.Add(mBase, uint64(uint32(v48)))) = int32(16283084)
				F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v48+int32(28), v46, v45, v44)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					v92 = int32(m.ExcTag)
					v93 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v96 = F__ZN16Item_basic_valueD2Ev(m, v48)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
					} else {
						{
							m.ExcTag = uint32(v92)
							m.ExcVals[0] = uint64(v93)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+28))
					v58 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+32))
					v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+36))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 104, 4)))
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
					v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v57, v58, v58+v59)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						v92 = int32(m.ExcTag)
						v93 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v96 = F__ZN16Item_basic_valueD2Ev(m, v48)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
						} else {
							{
								m.ExcTag = uint32(v92)
								m.ExcVals[0] = uint64(v93)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						if v47 != 0 {
							v67 = int32(255)
						} else {
							v67 = int32(223)
						}
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+20)) = v67
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+16)) = int32(6)
						v71 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+28))
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+12)) = v71
						v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 88, 4))))
						v74 = int32(39)
						*(*uint16)(unsafe.Add(mBase, uint64(uint32(v48))+8)) = uint16(v74)
						v78 = v73 * base.I64_extend_i32_u(v63)
						if base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(int64(32))%64))) != 0 {
							v83 = int32(-1)
						} else {
							v83 = base.I32_wrap_i64(v78)
						}
						*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+4)) = v83
						v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+32))
						v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+36))
						F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v48, l0, v85, v86, v71)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							v92 = int32(m.ExcTag)
							v93 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v96 = F__ZN16Item_basic_valueD2Ev(m, v48)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
							} else {
								{
									m.ExcTag = uint32(v92)
									m.ExcVals[0] = uint64(v93)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v125 = v48
							return v125
						}
					}
				}
			}
		}
	} else {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1884, 1))))
		if v12&int32(1) == int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v31 = F_alloc_root(m, v29, int32(84))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v31 == int32(0) {
					return int32(0)
				} else {
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406112, 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
					v46 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
					v48 = F__ZN4ItemC2EP3THD(m, v31, l0)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 80, 4))) = int32(16283964)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v48)))) = int32(16283084)
					F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v48+int32(28), v46, v45, v44)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						v92 = int32(m.ExcTag)
						v93 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v96 = F__ZN16Item_basic_valueD2Ev(m, v48)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
						} else {
							{
								m.ExcTag = uint32(v92)
								m.ExcVals[0] = uint64(v93)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+28))
						v58 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+32))
						v59 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+36))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 104, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
						v63 = m.T0[v62].(func(*base.Module, int32, int32, int32) int32)(m, v57, v58, v58+v59)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							v92 = int32(m.ExcTag)
							v93 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v96 = F__ZN16Item_basic_valueD2Ev(m, v48)
							mBase = m.M
							v97 = m.ExcPending
							if v97 != 0 {
							} else {
								{
									m.ExcTag = uint32(v92)
									m.ExcVals[0] = uint64(v93)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							if v47 != 0 {
								v67 = int32(255)
							} else {
								v67 = int32(223)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+20)) = v67
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+16)) = int32(6)
							v71 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+28))
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+12)) = v71
							v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 88, 4))))
							v74 = int32(39)
							*(*uint16)(unsafe.Add(mBase, uint64(uint32(v48))+8)) = uint16(v74)
							v78 = v73 * base.I64_extend_i32_u(v63)
							if base.I32_wrap_i64(int64(base.Ui64(v78)>>(uint(int64(32))%64))) != 0 {
								v83 = int32(-1)
							} else {
								v83 = base.I32_wrap_i64(v78)
							}
							*(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+4)) = v83
							v85 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+32))
							v86 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v48))+36))
							F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v48, l0, v85, v86, v71)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v92 = int32(m.ExcTag)
								v93 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v96 = F__ZN16Item_basic_valueD2Ev(m, v48)
								mBase = m.M
								v97 = m.ExcPending
								if v97 != 0 {
								} else {
									{
										m.ExcTag = uint32(v92)
										m.ExcVals[0] = uint64(v93)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v125 = v48
								return v125
							}
						}
					}
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
			v19 = F_alloc_root(m, v17, int32(84))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v19 == int32(0) {
					return int32(0)
				} else {
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406112, 0, 4)))
					v105 = F__ZN4ItemC2EP3THD(m, v19, l0)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 80, 4))) = int32(16281048)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v105)))) = int32(16280172)
					v110 = int32(1)
					*(*uint8)(unsafe.Add(mBase, uint64(uint32(v105))+74)) = uint8(v110)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+56)) = int32(4)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+52)) = int32(8761110)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+4)) = int32(0)
					*(*int64)(unsafe.Add(mBase, uint64(uint32(v105))+16)) = int64(8)
					*(*int32)(unsafe.Add(mBase, uint64(uint32(v105))+12)) = v104
					v121 = int32(*(*uint16)(unsafe.Add(mBase, uint64(uint32(v105))+68)))
					v123 = v121 | v110
					*(*uint16)(unsafe.Add(mBase, uint64(uint32(v105))+68)) = uint16(v123)
					v125 = v105
					return v125
				}
			}
		}
	}
}
func F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l2))+4)) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20)) = v10
	v12 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16)) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+24)) = v14
	return
}
func F__ZN3THD31binlog_flush_pending_rows_eventEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v8 == int32(1) {
		v60 = v4
		return v60
	} else {
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
		v13 = F_thd_get_ha_data(m, l0, int32(27471048))
		mBase = m.M
		if v13 == int32(0) {
			v60 = v4
			return v60
		} else {
			v21 = l2 | base.I32_wrap_i64(int64(base.Ui64(v11&int64(33554432))>>(uint(int64(25))%64)))
			v23 = int32(1)
			if v21 != 0 {
				v48 = v23
				v51 = v48
			} else {
				v25 = F_thd_get_ha_data(m, l0, int32(27471048))
				mBase = m.M
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
				if v26 == int32(2) {
					v51 = int32(0)
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(l0))+2455)))
					if v30 != 0 {
						v51 = int32(0)
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 496, 4)))
						if v32 != 0 {
							v48 = v23
						} else {
							v34 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 528, 4))))
							v35 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v25))+272))
							v36 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+312))
							v37 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v25))+304))
							if v34 == v35+base.I64_extend_i32_s(v36-v37) {
								v48 = int32(0)
							} else {
								v42 = int32(*(*uint8)(unsafe.Add(mBase, uint64(uint32(v25))+500)))
								v48 = base.B2i32(v42&int32(10) != int32(0))
							}
						}
						v51 = v48
					}
				}
			}
			if v51 != 0 {
				v54 = int32(272)
			} else {
				v54 = int32(8)
			}
			v56 = F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data(m, l0, l1, v21, v13+v54)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				v60 = v56
				return v60
			}
		}
	}
}
func F__ZN3THD32reset_n_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int64
	_ = v4
	var v6 int32
	_ = v6
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v14 int64
	_ = v14
	v3, v3__h = 0x0, 0x0
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v4
	v6 = int32(220)
	v10 = int32(204)
	base.Simd_p_fx143(m, l0, l1)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v14
	base.Simd_p_v128_store(m, l0, v6, v3, v3__h)
	base.Simd_p_v128_store(m, l0, v10, v3, v3__h)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+240)) = int32(1)
	return
}
func F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v8 != 0 {
		if v7 == int32(0) {
			v26 = l0 + int32(5216)
			v27 = F___pthread_mutex_lock(m, v26)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = int32(0)
			v43 = v26
			v44 = v3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v44
			v47 = F___pthread_mutex_unlock(m, v43)
			mBase = m.M
			F_my_free(m, v8)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return
			} else {
				return
			}
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(v11) < base.Ui32(v12) {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414748, 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v34 = F_my_strndup(m, v7, v32, int32(4112))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					v37 = l0 + int32(5216)
					v38 = F___pthread_mutex_lock(m, v37)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v34
					if v34 == int32(0) {
						v43 = v37
						v44 = v3
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
						v43 = v37
						v44 = v42
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v44
					v47 = F___pthread_mutex_unlock(m, v43)
					mBase = m.M
					F_my_free(m, v8)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v15 = l0 + int32(5216)
				v16 = F___pthread_mutex_lock(m, v15)
				mBase = m.M
				v17 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+104)) = v17
				v20 = v17 + int32(1)
				if v20 != 0 {
					v21 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100))
					v22 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))))
					base.MemoryCopy(m, v21, v22, v20)
				} else {
				}
				v24 = F___pthread_mutex_unlock(m, v15)
				mBase = m.M
				return
			}
		}
	} else {
		if v7 != 0 {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414748, 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v34 = F_my_strndup(m, v7, v32, int32(4112))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				v37 = l0 + int32(5216)
				v38 = F___pthread_mutex_lock(m, v37)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = v34
				if v34 == int32(0) {
					v43 = v37
					v44 = v3
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+4))
					v43 = v37
					v44 = v42
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v44
				v47 = F___pthread_mutex_unlock(m, v43)
				mBase = m.M
				F_my_free(m, v8)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v26 = l0 + int32(5216)
			v27 = F___pthread_mutex_lock(m, v26)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+100)) = int32(0)
			v43 = v26
			v44 = v3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v44
			v47 = F___pthread_mutex_unlock(m, v43)
			mBase = m.M
			F_my_free(m, v8)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__ZN3THD8reset_dbEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v4 == v5 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		if v7 == v8 {
		} else {
			v11 = l0 + int32(5216)
			v12 = F___pthread_mutex_lock(m, v11)
			mBase = m.M
			v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v13
			v15 = F___pthread_mutex_unlock(m, v11)
			mBase = m.M
		}
	} else {
		v11 = l0 + int32(5216)
		v12 = F___pthread_mutex_lock(m, v11)
		mBase = m.M
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v13
		v15 = F___pthread_mutex_unlock(m, v11)
		mBase = m.M
	}
	return
}
func F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt13runtime_errorC2EPKc(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4))) = int32(16599476)
		return v3
	}
}
func F__ZN3fmt3v1212format_facetINSt3__26localeEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16602160)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+40))
		v8 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+32))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	v21 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(l0))+31)))
	if v21 < int32(0) {
		v24 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+28))
		v25 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+20))
		if v25 == int32(0) {
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v29 == int32(0) {
			} else {
				v33 = F_malloc_usable_size(m, v25)
				mBase = m.M
				v36 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v33))
			}
		}
		F_dlfree(m, v25)
		mBase = m.M
	} else {
	}
	v38 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(l0))+19)))
	if v38 < int32(0) {
		v41 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+16))
		v42 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
		if v42 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, v42)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, v42)
		mBase = m.M
	} else {
	}
	if l0 == int32(0) {
	} else {
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
		if v58 == int32(0) {
		} else {
			v62 = F_malloc_usable_size(m, l0)
			mBase = m.M
			v65 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v62))
		}
	}
	F_dlfree(m, l0)
	mBase = m.M
	return
}
func F__ZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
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
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v375, v375__h uint64
	_, _ = v375, v375__h
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v532 int32
	_ = v532
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v686 int32
	_ = v686
	var v695 int32
	_ = v695
	var v702 int32
	_ = v702
	var v703, v703__h uint64
	_, _ = v703, v703__h
	var v706 int32
	_ = v706
	var v711 int32
	_ = v711
	var v717 int32
	_ = v717
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v741 int32
	_ = v741
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v837 int32
	_ = v837
	var v860 int32
	_ = v860
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v916 int32
	_ = v916
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int64
	_ = v981
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v1008 int32
	_ = v1008
	var v1009 int64
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1024 int64
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1039 int64
	_ = v1039
	var v1054 int32
	_ = v1054
	var v1065 int32
	_ = v1065
	var v1066 int32
	_ = v1066
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1085 int32
	_ = v1085
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1115 int32
	_ = v1115
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1134 int32
	_ = v1134
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1181 int32
	_ = v1181
	var v1182 int64
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1194 int32
	_ = v1194
	var v1195 int32
	_ = v1195
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1213 int32
	_ = v1213
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1226 int32
	_ = v1226
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	var v1243 int32
	_ = v1243
	var v1249 int32
	_ = v1249
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1282 int32
	_ = v1282
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1356 int32
	_ = v1356
	var v1357 int32
	_ = v1357
	var v1359 int32
	_ = v1359
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1368 int32
	_ = v1368
	var v1369 int32
	_ = v1369
	var v1371 int32
	_ = v1371
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1383 int32
	_ = v1383
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1394 int32
	_ = v1394
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1439 int32
	_ = v1439
	var v1441 int32
	_ = v1441
	var v1442 int32
	_ = v1442
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1448 int32
	_ = v1448
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1459 int64
	_ = v1459
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1475 int32
	_ = v1475
	var v1476 int64
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1484 int32
	_ = v1484
	var v1488 int32
	_ = v1488
	var v1491 int64
	_ = v1491
	var v1494 int32
	_ = v1494
	var v1499 int32
	_ = v1499
	var v1503 int32
	_ = v1503
	var v1506 int64
	_ = v1506
	var v1508 int32
	_ = v1508
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1525 int32
	_ = v1525
	var v1545 int32
	_ = v1545
	var v1547 int32
	_ = v1547
	var v1548 int32
	_ = v1548
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1561 int32
	_ = v1561
	var v1564 int32
	_ = v1564
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1612 int32
	_ = v1612
	var v1613 int64
	_ = v1613
	var v1616 int32
	_ = v1616
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1622 int32
	_ = v1622
	var v1625 int32
	_ = v1625
	var v1626 int32
	_ = v1626
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1634 int32
	_ = v1634
	var v1639 int32
	_ = v1639
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1648 int32
	_ = v1648
	var v1650 int32
	_ = v1650
	var v1652 int32
	_ = v1652
	var v1656 int32
	_ = v1656
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1660 int32
	_ = v1660
	var v1662 int32
	_ = v1662
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1668 int32
	_ = v1668
	var v1671 int32
	_ = v1671
	var v1673 int32
	_ = v1673
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1704 int32
	_ = v1704
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1709 int32
	_ = v1709
	var v1713 int32
	_ = v1713
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1719 int32
	_ = v1719
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1725 int32
	_ = v1725
	var v1726 int32
	_ = v1726
	var v1728 int32
	_ = v1728
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1775 int32
	_ = v1775
	var v1776 int32
	_ = v1776
	var v1784 int32
	_ = v1784
	var v1800 int32
	_ = v1800
	var v1802 int32
	_ = v1802
	var v1803 int32
	_ = v1803
	var v1805 int32
	_ = v1805
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1811 int32
	_ = v1811
	var v1812 int32
	_ = v1812
	var v1814 int32
	_ = v1814
	var v1816 int32
	_ = v1816
	var v1819 int32
	_ = v1819
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1870 int32
	_ = v1870
	var v1871 int32
	_ = v1871
	var v1875 int32
	_ = v1875
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1879 int32
	_ = v1879
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1885 int32
	_ = v1885
	var v1886 int32
	_ = v1886
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1896 int32
	_ = v1896
	var v1897 int32
	_ = v1897
	var v1902 int32
	_ = v1902
	var v1909 int32
	_ = v1909
	var v1918 int32
	_ = v1918
	var v1919, v1919__h uint64
	_, _ = v1919, v1919__h
	var v1922 int32
	_ = v1922
	var v1927 int32
	_ = v1927
	var v1939 int32
	_ = v1939
	var v1951 int32
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1957 int32
	_ = v1957
	var v1975 int32
	_ = v1975
	var v1977 int32
	_ = v1977
	var v1978 int32
	_ = v1978
	var v1980 int32
	_ = v1980
	var v1981 int32
	_ = v1981
	var v2011 int32
	_ = v2011
	var v2016 int32
	_ = v2016
	var v2018 int32
	_ = v2018
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2030 int32
	_ = v2030
	var v2034 int32
	_ = v2034
	var v2036 int32
	_ = v2036
	var v2040 int32
	_ = v2040
	var v2042 int32
	_ = v2042
	var v2046 int32
	_ = v2046
	var v2048 int32
	_ = v2048
	var v2053 int32
	_ = v2053
	var v2076 int32
	_ = v2076
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2101 int32
	_ = v2101
	var v2126 int32
	_ = v2126
	var v2127 int32
	_ = v2127
	var v2128 int32
	_ = v2128
	var v2131 int32
	_ = v2131
	var v2132 int32
	_ = v2132
	var v2136 int32
	_ = v2136
	var v2140 int32
	_ = v2140
	var v2143 int64
	_ = v2143
	var v2145 int32
	_ = v2145
	var v2148 int32
	_ = v2148
	var v2149 int32
	_ = v2149
	var v2153 int32
	_ = v2153
	var v2157 int32
	_ = v2157
	var v2160 int64
	_ = v2160
	var v2163 int32
	_ = v2163
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2171 int32
	_ = v2171
	var v2175 int32
	_ = v2175
	var v2178 int64
	_ = v2178
	var v2180 int32
	_ = v2180
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2188 int32
	_ = v2188
	var v2192 int32
	_ = v2192
	var v2195 int64
	_ = v2195
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2227 int32
	_ = v2227
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2235 int32
	_ = v2235
	var v2240 int32
	_ = v2240
	var v2241 int32
	_ = v2241
	var v2242 int32
	_ = v2242
	var v2243 int32
	_ = v2243
	var v2247 int64
	_ = v2247
	var v2249 int32
	_ = v2249
	var v2255 int32
	_ = v2255
	var v2263 int32
	_ = v2263
	var v2265 int32
	_ = v2265
	var v2268 int32
	_ = v2268
	var v2271 int32
	_ = v2271
	var v2273 int32
	_ = v2273
	var v2275 int32
	_ = v2275
	var v2276 int32
	_ = v2276
	var v2279 int32
	_ = v2279
	var v2282 int32
	_ = v2282
	var v2285 int32
	_ = v2285
	var v2287 int32
	_ = v2287
	var v2288 int32
	_ = v2288
	var v2289 int32
	_ = v2289
	var v2296 int32
	_ = v2296
	var v2297 int32
	_ = v2297
	var v2299 int32
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2304 int32
	_ = v2304
	var v2305 int32
	_ = v2305
	var v2306 int32
	_ = v2306
	var v2307 int32
	_ = v2307
	var v2308 int32
	_ = v2308
	var v2311 int32
	_ = v2311
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2314 int32
	_ = v2314
	var v2315 int32
	_ = v2315
	var v2317 int32
	_ = v2317
	var v2319 int32
	_ = v2319
	var v2322 int32
	_ = v2322
	var v2323 int32
	_ = v2323
	v22 = m.G0
	v24 = v22 - int32(48)
	m.G0 = v24
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v27&int32(16384) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l5 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v67 = v27
	v68 = int32(46)
	goto L3
L3:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v71 = v69 + v70
	switch v67&int32(7) - int32(1) {
	case 0:
		goto L22
	case 1:
		goto L23
	default:
		goto L24
	}
L4:
	;
	goto L14
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(12))), 0, 4))) = v32
	if v32 != int32(27464528) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v41 = F__ZNSt3__26localeC2Ev(m, v24+int32(12))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	goto L4
L9:
	;
	v38 = base.AtomicRmwAdd32(m, v32, int32(4), int32(1))
	goto L11
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	return
L13:
	;
	goto L4
L14:
	;
	v46 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v24+int32(12), int32(27464768))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v64 = F__ZNSt3__26localeD1Ev(m, v24+int32(12))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L12
	} else {
		goto L20
	}
L16:
	;
	v53 = int32(m.ExcTag)
	v54 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v59 = F__ZNSt3__26localeD1Ev(m, v24+int32(12))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v46)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	goto L15
L19:
	;
	{
		m.ExcTag = uint32(v53)
		m.ExcVals[0] = uint64(v54)
		m.ExcPending = 1
	}
	goto L12
L20:
	;
	v66 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v67 = v66
	v68 = v50
	goto L3
L21:
	;
	m.G0 = v24 + int32(48)
	return
L22:
	;
	v2223 = v71 - int32(1)
	v2224 = int32(0)
	v2227 = v69 + base.B2i32(l3 != v2224)
	if v67&int32(8192) != 0 {
		goto L435
	} else {
		goto L436
	}
L23:
	;
	v84 = m.G0
	v86 = v84 - int32(80)
	m.G0 = v86
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 75, 1))) = uint8(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 76, 4))) = v69
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+68)) = l3
	v91 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
	v92 = v91 + v69
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+64)) = v92
	v94 = int32(0)
	v96 = v69 + base.B2i32(l3 != v94)
	if v94 <= v91 {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	if v71 < int32(-3) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if int32(0) < v78 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v81 = v78
	goto L28
L27:
	;
	v81 = l4
	goto L28
L28:
	;
	if v81 < v71 {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	goto L23
L30:
	;
	m.G0 = v86 + int32(80)
	goto L21
L31:
	;
	v2163 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v133))+23)))
	if v2163 < int32(0) {
		goto L422
	} else {
		goto L423
	}
L32:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v100 = v99 - v92
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+60)) = v100
	v102 = v91 + v96
	v103 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	if v103&int32(8192) != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L34
L34:
	;
	if int32(0) < v92 {
		goto L218
	} else {
		goto L219
	}
L35:
	;
	if int32(0) < v100 {
		v117 = v100
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v125 = v102
	goto L37
L37:
	;
	v126 = int32(0)
	v133 = F__ZN3fmt3v126detail14digit_groupingIcEC2ENS0_10locale_refEb(m, v86+int32(36), l5, int32(base.Ui32(v103&int32(16384))>>(uint(int32(14))%32)))
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L12
	} else {
		goto L45
	}
L38:
	;
	v118 = int32(0)
	if v118 < v117 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v103&int32(7) == int32(2) {
		v117 = v100
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v114 = int32(0)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+60)) = v114
	v117 = v114
	goto L38
L41:
	;
	v121 = v117
	goto L43
L42:
	;
	v121 = v118
	goto L43
L43:
	;
	v125 = v102 + int32(1) + v121
	goto L37
L44:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+20)) = v133
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+12)) = l1
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+24)) = l2
	v216 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))+8))
	v217 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v217)>>(uint(int32(3))%32))&int32(7))), 16602230, 1))))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+32)) = v86 + int32(60)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+28)) = v86 + int32(75)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+16)) = v86 + int32(76)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+8)) = v86 + int32(68)
	goto L64
L45:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 4)))
	v136 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 23, 1))))
	if v136 < int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v139 = v135
	goto L48
L47:
	;
	v139 = v136
	goto L48
L48:
	;
	if v139 == int32(0) {
		v195 = v126
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v142 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))))
	v143 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v133))+11)))
	v145 = base.B2i32(v143 < int32(0))
	if v143 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v146 = v142
	goto L52
L51:
	;
	v146 = v133
	goto L52
L52:
	;
	v147 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+4))
	if v143 < int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v148 = v147
	goto L55
L54:
	;
	v148 = v143
	goto L55
L55:
	;
	v149 = v146 + v148
	v153 = v146
	v156 = v126
	v162 = int32(0)
	goto L56
L56:
	;
	if v153 == v149 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v188 = v162 + base.I32_extend8_s(v186)
	if v92 <= v188 {
		v195 = v156
		goto L44
	} else {
		goto L63
	}
L59:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149-int32(1))), 0, 1))))
	v185 = v153
	v186 = v175
	goto L58
L60:
	;
	goto L61
L61:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	if base.Ui32((v176-int32(127))&int32(255)) < base.Ui32(int32(130)) {
		v195 = v156
		goto L44
	} else {
		goto L62
	}
L62:
	;
	v185 = v153 + int32(1)
	v186 = v176
	goto L58
L63:
	;
	v153 = v185
	v156 = v156 + int32(1)
	v162 = v188
	goto L56
L64:
	;
	v237 = v195 + v125
	v239 = v216 - v237
	if base.Ui32(v239) <= base.Ui32(v216) {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	v1181 = int32(m.ExcTag)
	v1182 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v86
	v1185 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 23, 1))))
	if v1185 < int32(0) {
		goto L211
	} else {
		goto L212
	}
L67:
	;
	v242 = v239
	goto L69
L68:
	;
	v242 = int32(0)
	goto L69
L69:
	;
	v248 = v223 + v237 + v242*(int32(base.Ui32(v217)>>(uint(int32(15))%32))&int32(7))
	if base.Ui32(v224) < base.Ui32(v248) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v250].(func(*base.Module, int32, int32))(m, l0, v248)
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L66
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v254 = v86 + int32(8)
	v255 = int32(base.Ui32(v242) >> (uint(v222) % 32))
	if v255 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L72
L74:
	;
	v256 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v255, l2)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L66
	} else {
		goto L77
	}
L75:
	;
	v258 = l0
	goto L76
L76:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	if v260 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v258 = v256
	goto L76
L78:
	;
	v264 = int32(base.Ui32(int32(539700480)) >> (uint(v260<<(uint(int32(3))%32)) % 32))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4)))
	v267 = v265 + int32(1)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 8, 4)))
	if base.Ui32(v268) < base.Ui32(v267) {
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 12, 4)))
	v291 = int32(0)
	v292 = m.G0
	v294 = v292 - int32(544)
	m.G0 = v294
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 16, 4)))
	v297 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 23, 1))))
	if v297 < v291 {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	m.T0[v270].(func(*base.Module, int32, int32))(m, v258, v267)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L66
	} else {
		goto L84
	}
L82:
	;
	v276 = v265
	v277 = v267
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4)) = v277
	v279 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v276)), 0, 1))) = uint8(v264)
	goto L80
L84:
	;
	v273 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4))
	v276 = v273
	v277 = v273 + int32(1)
	goto L83
L85:
	;
	m.G0 = v294 + int32(544)
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 16, 4)))
	v1066 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 1, 1))))
	if v1066&int32(32) == int32(0) {
		goto L194
	} else {
		goto L195
	}
L86:
	;
	v300 = v296
	goto L88
L87:
	;
	v300 = v297
	goto L88
L88:
	;
	if v300 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v288 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 36, 4))) = int32(7456)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v294))+28)) = int64(2147483648000)
	v628 = v294 + int32(40)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+24)) = v628
	goto L134
L92:
	;
	v303 = v286 + v288
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4)))
	v305 = v304
	v306 = v286
	goto L95
L93:
	;
	goto L94
L94:
	;
	if v289 <= int32(0) {
		v1054 = v258
		goto L85
	} else {
		goto L126
	}
L95:
	;
	v326 = v303 - v306
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 8, 4)))
	if base.Ui32(v327-v305) < base.Ui32(v326) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L94
L97:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	m.T0[v331].(func(*base.Module, int32, int32))(m, v258, v305+v326)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L66
	} else {
		goto L100
	}
L98:
	;
	v339 = v305
	v341 = v326
	goto L99
L99:
	;
	if v341 != 0 {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	v334 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+8))
	v335 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4))
	v336 = v334 - v335
	if base.Ui32(v326) < base.Ui32(v336) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v338 = v326
	goto L103
L102:
	;
	v338 = v336
	goto L103
L103:
	;
	v339 = v335
	v341 = v338
	goto L99
L104:
	;
	v342 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))))
	v343 = v342 + v339
	v344 = int32(0)
	if base.Ui32(v341) < base.Ui32(int32(16)) {
		v389 = v344
		goto L108
	} else {
		goto L109
	}
L105:
	;
	v554 = v339
	goto L106
L106:
	;
	v555 = v554 + v341
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4)) = v555
	v557 = v306 + v341
	if v557 != v303 {
		v305 = v555
		v306 = v557
		goto L95
	} else {
		goto L125
	}
L107:
	;
	v532 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4))
	v554 = v532
	goto L106
L108:
	;
	v407 = v341 & int32(3)
	if v407 != 0 {
		goto L115
	} else {
		goto L116
	}
L109:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v306-(v339+v342)) {
		v389 = v344
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v352 = v341 & int32(-16)
	v353 = v306
	v358 = v343
	v367 = v352
	goto L111
L111:
	;
	v374 = int32(0)
	base.Simd_p_fx0(m, v353, v358)
	v378 = int32(16)
	v383 = v367 - v378
	if v383 != 0 {
		v353 = v353 + v378
		v358 = v358 + v378
		v367 = v383
		goto L111
	} else {
		goto L113
	}
L112:
	;
	if v352 == v341 {
		goto L107
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	v389 = v352
	goto L108
L115:
	;
	v408 = v389
	v413 = v407
	goto L118
L116:
	;
	v437 = v389
	goto L117
L117:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v389-v341) {
		goto L107
	} else {
		goto L121
	}
L118:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+v306)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+v343)), 0, 1))) = uint8(v431)
	v433 = int32(1)
	v434 = v408 + v433
	v436 = v413 - v433
	if v436 != 0 {
		v408 = v434
		v413 = v436
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v437 = v434
	goto L117
L120:
	;
	goto L119
L121:
	;
	v465 = v341
	v467 = v343
	v471 = v306
	goto L122
L122:
	;
	v482 = v437 + v467
	v483 = v437 + v471
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 1))) = uint8(v484)
	v486 = int32(1)
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v486)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v486)), 0, 1))) = uint8(v490)
	v492 = int32(2)
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v492)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v492)), 0, 1))) = uint8(v496)
	v498 = int32(3)
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v498)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v498)), 0, 1))) = uint8(v502)
	v504 = int32(4)
	v509 = v465 - v504
	if v437 != v509 {
		v465 = v509
		v467 = v467 + v504
		v471 = v471 + v504
		goto L122
	} else {
		goto L124
	}
L123:
	;
	goto L107
L124:
	;
	goto L123
L125:
	;
	goto L96
L126:
	;
	v599 = v289
	goto L127
L127:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4)))
	v605 = v603 + int32(1)
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 8, 4)))
	if base.Ui32(v606) < base.Ui32(v605) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v1054 = v258
	goto L85
L129:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	m.T0[v608].(func(*base.Module, int32, int32))(m, v258, v605)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L66
	} else {
		goto L132
	}
L130:
	;
	v614 = v603
	v615 = v605
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4)) = v615
	v617 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))))
	v619 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617+v614)), 0, 1))) = uint8(v619)
	v622 = v599 - int32(1)
	if v622 != 0 {
		v599 = v622
		goto L127
	} else {
		goto L133
	}
L132:
	;
	v611 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v258))+4))
	v614 = v611
	v615 = v611 + int32(1)
	goto L131
L133:
	;
	goto L128
L134:
	;
	if v288 != 0 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+24))
	if v1027 == v628 {
		v1054 = v985
		goto L85
	} else {
		goto L189
	}
L136:
	;
	v1008 = int32(m.ExcTag)
	v1009 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v294
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 24, 4)))
	if v628 != v1012 {
		goto L182
	} else {
		goto L183
	}
L137:
	;
	v630 = v286 + v288
	v631 = v291
	v632 = v286
	goto L140
L138:
	;
	v887 = v291
	goto L139
L139:
	;
	if int32(0) < v289 {
		goto L171
	} else {
		goto L172
	}
L140:
	;
	v652 = v630 - v632
	v653 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+32))
	if base.Ui32(v653-v631) < base.Ui32(v652) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v887 = v883
	goto L139
L142:
	;
	v659 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+36))
	m.T0[v659].(func(*base.Module, int32, int32))(m, v294+int32(24), v631+v652)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L136
	} else {
		goto L145
	}
L143:
	;
	v667 = v631
	v669 = v652
	goto L144
L144:
	;
	if v669 != 0 {
		goto L149
	} else {
		goto L150
	}
L145:
	;
	v662 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+32))
	v663 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28))
	v664 = v662 - v663
	if base.Ui32(v652) < base.Ui32(v664) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v666 = v652
	goto L148
L147:
	;
	v666 = v664
	goto L148
L148:
	;
	v667 = v663
	v669 = v666
	goto L144
L149:
	;
	v670 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+24))
	v671 = v670 + v667
	v672 = int32(0)
	if base.Ui32(v669) < base.Ui32(int32(16)) {
		v717 = v672
		goto L153
	} else {
		goto L154
	}
L150:
	;
	v882 = v667
	goto L151
L151:
	;
	v883 = v882 + v669
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28)) = v883
	v885 = v632 + v669
	if v885 != v630 {
		v631 = v883
		v632 = v885
		goto L140
	} else {
		goto L170
	}
L152:
	;
	v860 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28))
	v882 = v860
	goto L151
L153:
	;
	v735 = v669 & int32(3)
	if v735 != 0 {
		goto L160
	} else {
		goto L161
	}
L154:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v632-(v667+v670)) {
		v717 = v672
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v680 = v669 & int32(-16)
	v681 = v632
	v686 = v671
	v695 = v680
	goto L156
L156:
	;
	v702 = int32(0)
	base.Simd_p_fx0(m, v681, v686)
	v706 = int32(16)
	v711 = v695 - v706
	if v711 != 0 {
		v681 = v681 + v706
		v686 = v686 + v706
		v695 = v711
		goto L156
	} else {
		goto L158
	}
L157:
	;
	if v680 == v669 {
		goto L152
	} else {
		goto L159
	}
L158:
	;
	goto L157
L159:
	;
	v717 = v680
	goto L153
L160:
	;
	v736 = v717
	v741 = v735
	goto L163
L161:
	;
	v765 = v717
	goto L162
L162:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v717-v669) {
		goto L152
	} else {
		goto L166
	}
L163:
	;
	v759 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v632)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v671)), 0, 1))) = uint8(v759)
	v761 = int32(1)
	v762 = v736 + v761
	v764 = v741 - v761
	if v764 != 0 {
		v736 = v762
		v741 = v764
		goto L163
	} else {
		goto L165
	}
L164:
	;
	v765 = v762
	goto L162
L165:
	;
	goto L164
L166:
	;
	v793 = v669
	v795 = v671
	v799 = v632
	goto L167
L167:
	;
	v810 = v765 + v795
	v811 = v765 + v799
	v812 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 0, 1))) = uint8(v812)
	v814 = int32(1)
	v818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+v814)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+v814)), 0, 1))) = uint8(v818)
	v820 = int32(2)
	v824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+v820)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+v820)), 0, 1))) = uint8(v824)
	v826 = int32(3)
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811+v826)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810+v826)), 0, 1))) = uint8(v830)
	v832 = int32(4)
	v837 = v793 - v832
	if v765 != v837 {
		v793 = v837
		v795 = v795 + v832
		v799 = v799 + v832
		goto L167
	} else {
		goto L169
	}
L168:
	;
	goto L152
L169:
	;
	goto L168
L170:
	;
	goto L141
L171:
	;
	v916 = int32(0)
	goto L174
L172:
	;
	v977 = v887
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+20)) = v977
	v979 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+24))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+16)) = v979
	v981 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v294))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v294))+8)) = v981
	v985 = F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE(m, v290, v258, v294+int32(8))
	mBase = m.M
	v986 = m.ExcPending
	if v986 != 0 {
		goto L136
	} else {
		goto L181
	}
L174:
	;
	v932 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28))
	v934 = v932 + int32(1)
	v935 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+32))
	if base.Ui32(v935) < base.Ui32(v934) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v955 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28))
	v977 = v955
	goto L173
L176:
	;
	v939 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+36))
	m.T0[v939].(func(*base.Module, int32, int32))(m, v294+int32(24), v934)
	mBase = m.M
	v941 = m.ExcPending
	if v941 != 0 {
		goto L136
	} else {
		goto L179
	}
L177:
	;
	v945 = v932
	v946 = v934
	goto L178
L178:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28)) = v946
	v948 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+24))
	v950 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948+v945)), 0, 1))) = uint8(v950)
	v953 = v916 + int32(1)
	if v953 != v289 {
		v916 = v953
		goto L174
	} else {
		goto L180
	}
L179:
	;
	v942 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v294))+28))
	v945 = v942
	v946 = v942 + int32(1)
	goto L178
L180:
	;
	goto L175
L181:
	;
	goto L135
L182:
	;
	if v1012 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L183:
	;
	goto L184
L184:
	;
	{
		m.ExcTag = uint32(v1008)
		m.ExcVals[0] = uint64(v1009)
		m.ExcPending = 1
	}
	goto L66
L185:
	;
	goto L184
L186:
	;
	F_dlfree(m, v1012)
	mBase = m.M
	goto L185
L187:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1017 == int32(0) {
		goto L186
	} else {
		goto L188
	}
L188:
	;
	v1021 = F_malloc_usable_size(m, v1012)
	mBase = m.M
	v1024 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1021))
	goto L186
L189:
	;
	if v1027 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	v1054 = v985
	goto L85
L191:
	;
	F_dlfree(m, v1027)
	mBase = m.M
	goto L190
L192:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1032 == int32(0) {
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v1036 = F_malloc_usable_size(m, v1027)
	mBase = m.M
	v1039 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1036))
	goto L191
L194:
	;
	if v242 == v255 {
		goto L31
	} else {
		goto L208
	}
L195:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 20, 4)))
	v1072 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071)), 0, 1))))
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 4, 4)))
	v1075 = v1073 + int32(1)
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 8, 4)))
	if base.Ui32(v1076) < base.Ui32(v1075) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 12, 4)))
	m.T0[v1078].(func(*base.Module, int32, int32))(m, v1054, v1075)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L66
	} else {
		goto L199
	}
L197:
	;
	v1084 = v1073
	v1085 = v1075
	goto L198
L198:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))+4)) = v1085
	v1087 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1087+v1084)), 0, 1))) = uint8(v1072)
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 24, 4)))
	v1091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 4)))
	if v1091 <= int32(0) {
		goto L194
	} else {
		goto L200
	}
L199:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))+4))
	v1084 = v1081
	v1085 = v1081 + int32(1)
	goto L198
L200:
	;
	v1094 = v1091
	goto L201
L201:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))+4))
	v1117 = v1115 + int32(1)
	v1118 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))+8))
	if base.Ui32(v1118) < base.Ui32(v1117) {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L194
L203:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 12, 4)))
	m.T0[v1120].(func(*base.Module, int32, int32))(m, v1054, v1117)
	mBase = m.M
	v1122 = m.ExcPending
	if v1122 != 0 {
		goto L66
	} else {
		goto L206
	}
L204:
	;
	v1126 = v1115
	v1127 = v1117
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))+4)) = v1127
	v1129 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))))
	v1131 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129+v1126)), 0, 1))) = uint8(v1131)
	v1134 = v1094 - int32(1)
	if v1134 != 0 {
		v1094 = v1134
		goto L201
	} else {
		goto L207
	}
L206:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1054))+4))
	v1126 = v1123
	v1127 = v1123 + int32(1)
	goto L205
L207:
	;
	goto L202
L208:
	;
	v1158 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v1054, v242-v255, l2)
	mBase = m.M
	v1159 = m.ExcPending
	if v1159 != 0 {
		goto L66
	} else {
		goto L209
	}
L209:
	;
	goto L31
L210:
	;
	{
		m.ExcTag = uint32(v1181)
		m.ExcVals[0] = uint64(v1182)
		m.ExcPending = 1
	}
	goto L12
L211:
	;
	v1188 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+20))
	v1189 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+12))
	F___wrap_free(m, v1189)
	mBase = m.M
	goto L213
L212:
	;
	goto L213
L213:
	;
	v1191 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v133))+11)))
	if v1191 < int32(0) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+8))
	v1195 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))))
	F___wrap_free(m, v1195)
	mBase = m.M
	goto L216
L215:
	;
	goto L216
L216:
	;
	goto L210
L217:
	;
	v2128 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v1220))+23)))
	if v2128 < int32(0) {
		goto L410
	} else {
		goto L411
	}
L218:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v1202 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v1207 = (v1200 - v69) & (v1202 << (uint(int32(18)) % 32) >> (uint(int32(31)) % 32))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+60)) = v1207
	v1209 = int32(0)
	if v1209 < v1207 {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	goto L220
L220:
	;
	v1629 = int32(0)
	v1630 = v1629 - v92
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+36)) = v1630
	if v69 == v1629 {
		goto L328
	} else {
		goto L329
	}
L221:
	;
	v1213 = v1207
	goto L223
L222:
	;
	v1213 = v1209
	goto L223
L223:
	;
	v1220 = F__ZN3fmt3v126detail14digit_groupingIcEC2ENS0_10locale_refEb(m, v86+int32(36), l5, int32(base.Ui32(v1202&int32(16384))>>(uint(int32(14))%32)))
	mBase = m.M
	v1221 = m.ExcPending
	if v1221 != 0 {
		goto L12
	} else {
		goto L225
	}
L224:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+28)) = v1220
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+12)) = l1
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+32)) = v86 + int32(60)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+24)) = v86 + int32(75)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+20)) = v86 - int32(-64)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+16)) = v86 + int32(76)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+8)) = v86 + int32(68)
	goto L244
L225:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 16, 4)))
	v1223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 23, 1))))
	if v1223 < int32(0) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v1226 = v1222
	goto L228
L227:
	;
	v1226 = v1223
	goto L228
L228:
	;
	if v1226 == int32(0) {
		v1282 = v1209
		goto L224
	} else {
		goto L229
	}
L229:
	;
	v1229 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))))
	v1230 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v1220))+11)))
	v1232 = base.B2i32(v1230 < int32(0))
	if v1230 < int32(0) {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v1233 = v1229
	goto L232
L231:
	;
	v1233 = v1220
	goto L232
L232:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+4))
	if v1230 < int32(0) {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v1235 = v1234
	goto L235
L234:
	;
	v1235 = v1230
	goto L235
L235:
	;
	v1236 = v1233 + v1235
	v1240 = v1233
	v1243 = v1209
	v1249 = int32(0)
	goto L236
L236:
	;
	if v1240 == v1236 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v1275 = v1249 + base.I32_extend8_s(v1273)
	if v92 <= v1275 {
		v1282 = v1243
		goto L224
	} else {
		goto L243
	}
L239:
	;
	v1262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236-int32(1))), 0, 1))))
	v1272 = v1240
	v1273 = v1262
	goto L238
L240:
	;
	goto L241
L241:
	;
	v1263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 1))))
	if base.Ui32((v1263-int32(127))&int32(255)) < base.Ui32(int32(130)) {
		v1282 = v1243
		goto L224
	} else {
		goto L242
	}
L242:
	;
	v1272 = v1240 + int32(1)
	v1273 = v1263
	goto L238
L243:
	;
	v1240 = v1272
	v1243 = v1243 + int32(1)
	v1249 = v1275
	goto L236
L244:
	;
	v1320 = v1213 + v96 + v1282 + int32(1)
	v1322 = v86 + int32(8)
	v1323 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))+8))
	v1324 = v1323 - v1320
	if base.Ui32(v1324) <= base.Ui32(v1323) {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v1612 = int32(m.ExcTag)
	v1613 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v86
	v1616 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1220)), 23, 1))))
	if v1616 < int32(0) {
		goto L320
	} else {
		goto L321
	}
L247:
	;
	v1327 = v1324
	goto L249
L248:
	;
	v1327 = int32(0)
	goto L249
L249:
	;
	v1328 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v1331 = int32(7)
	v1333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1328)>>(uint(int32(3))%32))&v1331)), 16602230, 1))))
	v1334 = int32(base.Ui32(v1327) >> (uint(v1333) % 32))
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1342 = v1335 + v1320 + int32(base.Ui32(v1328)>>(uint(int32(15))%32))&v1331*v1327
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v1343) < base.Ui32(v1342) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v1345].(func(*base.Module, int32, int32))(m, l0, v1342)
	mBase = m.M
	v1347 = m.ExcPending
	if v1347 != 0 {
		goto L246
	} else {
		goto L253
	}
L251:
	;
	goto L252
L252:
	;
	if v1334 != 0 {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	goto L252
L254:
	;
	v1348 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v1334, l2)
	mBase = m.M
	v1349 = m.ExcPending
	if v1349 != 0 {
		goto L246
	} else {
		goto L257
	}
L255:
	;
	v1350 = l0
	goto L256
L256:
	;
	v1351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 0, 4)))
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 4)))
	if v1352 != 0 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	v1350 = v1348
	goto L256
L258:
	;
	v1356 = int32(base.Ui32(int32(539700480)) >> (uint(v1352<<(uint(int32(3))%32)) % 32))
	v1357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 4, 4)))
	v1359 = v1357 + int32(1)
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 8, 4)))
	if base.Ui32(v1360) < base.Ui32(v1359) {
		goto L261
	} else {
		goto L262
	}
L259:
	;
	goto L260
L260:
	;
	v1377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 4, 4)))
	v1378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377)), 0, 4)))
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 8, 4)))
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1379)), 0, 4)))
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 12, 4)))
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1381)), 0, 4)))
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 16, 4)))
	v1384 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1383)), 0, 1))))
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 20, 4)))
	v1386 = m.G0
	v1388 = v1386 - int32(544)
	m.G0 = v1388
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 16, 4)))
	v1391 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1385)), 23, 1))))
	if v1391 < int32(0) {
		goto L266
	} else {
		goto L267
	}
L261:
	;
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 12, 4)))
	m.T0[v1362].(func(*base.Module, int32, int32))(m, v1350, v1359)
	mBase = m.M
	v1364 = m.ExcPending
	if v1364 != 0 {
		goto L246
	} else {
		goto L264
	}
L262:
	;
	v1368 = v1357
	v1369 = v1359
	goto L263
L263:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1350))+4)) = v1369
	v1371 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1350))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1371+v1368)), 0, 1))) = uint8(v1356)
	goto L260
L264:
	;
	v1365 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1350))+4))
	v1368 = v1365
	v1369 = v1365 + int32(1)
	goto L263
L265:
	;
	m.G0 = v1388 + int32(544)
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1322)), 24, 4)))
	v1521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1520)), 0, 4)))
	if int32(0) < v1521 {
		goto L305
	} else {
		goto L306
	}
L266:
	;
	v1394 = v1390
	goto L268
L267:
	;
	v1394 = v1391
	goto L268
L268:
	;
	if v1394 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L269:
	;
	v1397 = v1378 + v1382
	v1398 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v1378, v1397, v1350)
	mBase = m.M
	v1399 = m.ExcPending
	if v1399 != 0 {
		goto L246
	} else {
		goto L272
	}
L270:
	;
	goto L271
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1388)), 36, 4))) = int32(7456)
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1388))+28)) = int64(2147483648000)
	v1427 = v1388 + int32(40)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+24)) = v1427
	goto L279
L272:
	;
	if v1384 == int32(0) {
		v1508 = v1398
		goto L265
	} else {
		goto L273
	}
L273:
	;
	v1402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 4, 4)))
	v1404 = v1402 + int32(1)
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 8, 4)))
	if base.Ui32(v1405) < base.Ui32(v1404) {
		goto L274
	} else {
		goto L275
	}
L274:
	;
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 12, 4)))
	m.T0[v1407].(func(*base.Module, int32, int32))(m, v1398, v1404)
	mBase = m.M
	v1409 = m.ExcPending
	if v1409 != 0 {
		goto L246
	} else {
		goto L277
	}
L275:
	;
	v1413 = v1402
	v1414 = v1404
	goto L276
L276:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1398))+4)) = v1414
	v1416 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1398))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1416+v1413)), 0, 1))) = uint8(v1384)
	v1420 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v1397, v1378+v1380, v1398)
	mBase = m.M
	v1421 = m.ExcPending
	if v1421 != 0 {
		goto L246
	} else {
		goto L278
	}
L277:
	;
	v1410 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1398))+4))
	v1413 = v1410
	v1414 = v1410 + int32(1)
	goto L276
L278:
	;
	v1508 = v1420
	goto L265
L279:
	;
	v1429 = v1378 + v1382
	v1432 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v1378, v1429, v1388+int32(24))
	mBase = m.M
	v1433 = m.ExcPending
	if v1433 != 0 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	v1494 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+24))
	if v1494 == v1427 {
		v1508 = v1469
		goto L265
	} else {
		goto L300
	}
L281:
	;
	v1475 = int32(m.ExcTag)
	v1476 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1388
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1388)), 24, 4)))
	if v1427 != v1479 {
		goto L293
	} else {
		goto L294
	}
L282:
	;
	if v1384 != 0 {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 4, 4)))
	v1436 = v1434 + int32(1)
	v1437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 8, 4)))
	if base.Ui32(v1437) < base.Ui32(v1436) {
		goto L286
	} else {
		goto L287
	}
L284:
	;
	goto L285
L285:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+20)) = v1382
	v1457 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+24))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+16)) = v1457
	v1459 = *(*int64)(unsafe.Add(mBase, uint64(uint32(v1388))+16))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v1388))+8)) = v1459
	v1463 = F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE(m, v1385, v1350, v1388+int32(8))
	mBase = m.M
	v1464 = m.ExcPending
	if v1464 != 0 {
		goto L281
	} else {
		goto L291
	}
L286:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 12, 4)))
	m.T0[v1439].(func(*base.Module, int32, int32))(m, v1432, v1436)
	mBase = m.M
	v1441 = m.ExcPending
	if v1441 != 0 {
		goto L281
	} else {
		goto L289
	}
L287:
	;
	v1445 = v1434
	v1446 = v1436
	goto L288
L288:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1432))+4)) = v1446
	v1448 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1432))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1448+v1445)), 0, 1))) = uint8(v1384)
	v1452 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v1429, v1378+v1380, v1432)
	mBase = m.M
	v1453 = m.ExcPending
	if v1453 != 0 {
		goto L281
	} else {
		goto L290
	}
L289:
	;
	v1442 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1432))+4))
	v1445 = v1442
	v1446 = v1442 + int32(1)
	goto L288
L290:
	;
	goto L285
L291:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+24))
	v1467 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1388))+28))
	v1469 = F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m, v1465+v1382, v1465+v1467, v1350)
	mBase = m.M
	v1470 = m.ExcPending
	if v1470 != 0 {
		goto L281
	} else {
		goto L292
	}
L292:
	;
	goto L280
L293:
	;
	if v1479 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L294:
	;
	goto L295
L295:
	;
	{
		m.ExcTag = uint32(v1475)
		m.ExcVals[0] = uint64(v1476)
		m.ExcPending = 1
	}
	goto L246
L296:
	;
	goto L295
L297:
	;
	F_dlfree(m, v1479)
	mBase = m.M
	goto L296
L298:
	;
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1484 == int32(0) {
		goto L297
	} else {
		goto L299
	}
L299:
	;
	v1488 = F_malloc_usable_size(m, v1479)
	mBase = m.M
	v1491 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1488))
	goto L297
L300:
	;
	if v1494 == int32(0) {
		goto L302
	} else {
		goto L303
	}
L301:
	;
	v1508 = v1469
	goto L265
L302:
	;
	F_dlfree(m, v1494)
	mBase = m.M
	goto L301
L303:
	;
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1499 == int32(0) {
		goto L302
	} else {
		goto L304
	}
L304:
	;
	v1503 = F_malloc_usable_size(m, v1494)
	mBase = m.M
	v1506 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1503))
	goto L302
L305:
	;
	v1525 = v1521
	goto L308
L306:
	;
	goto L307
L307:
	;
	if v1334 != v1327 {
		goto L315
	} else {
		goto L316
	}
L308:
	;
	v1545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 4, 4)))
	v1547 = v1545 + int32(1)
	v1548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 8, 4)))
	if base.Ui32(v1548) < base.Ui32(v1547) {
		goto L310
	} else {
		goto L311
	}
L309:
	;
	goto L307
L310:
	;
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1508)), 12, 4)))
	m.T0[v1550].(func(*base.Module, int32, int32))(m, v1508, v1547)
	mBase = m.M
	v1552 = m.ExcPending
	if v1552 != 0 {
		goto L246
	} else {
		goto L313
	}
L311:
	;
	v1556 = v1545
	v1557 = v1547
	goto L312
L312:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1508))+4)) = v1557
	v1559 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1508))))
	v1561 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559+v1556)), 0, 1))) = uint8(v1561)
	v1564 = v1525 - int32(1)
	if v1564 != 0 {
		v1525 = v1564
		goto L308
	} else {
		goto L314
	}
L313:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1508))+4))
	v1556 = v1553
	v1557 = v1553 + int32(1)
	goto L312
L314:
	;
	goto L309
L315:
	;
	v1588 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v1508, v1327-v1334, l2)
	mBase = m.M
	v1589 = m.ExcPending
	if v1589 != 0 {
		goto L246
	} else {
		goto L318
	}
L316:
	;
	goto L317
L317:
	;
	goto L217
L318:
	;
	goto L317
L319:
	;
	{
		m.ExcTag = uint32(v1612)
		m.ExcVals[0] = uint64(v1613)
		m.ExcPending = 1
	}
	goto L12
L320:
	;
	v1619 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+20))
	v1620 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+12))
	F___wrap_free(m, v1620)
	mBase = m.M
	goto L322
L321:
	;
	goto L322
L322:
	;
	v1622 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v1220))+11)))
	if v1622 < int32(0) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	v1625 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+8))
	v1626 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))))
	F___wrap_free(m, v1626)
	mBase = m.M
	goto L325
L324:
	;
	goto L325
L325:
	;
	goto L319
L326:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+24)) = l1
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1664 = v1659 + v96 + v1660
	v1665 = v1662 - v1664
	if base.Ui32(v1665) <= base.Ui32(v1662) {
		goto L338
	} else {
		goto L339
	}
L327:
	;
	v1648 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v1650 = v1648 & int32(8192)
	v1652 = int32(base.Ui32(v1650) >> (uint(int32(13)) % 32))
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v86))+60)) = uint8(v1652)
	if v1650 != 0 {
		goto L335
	} else {
		goto L336
	}
L328:
	;
	v1634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v1634 < int32(0) {
		v1639 = v1630
		goto L331
	} else {
		goto L332
	}
L329:
	;
	v1643 = v1630
	goto L330
L330:
	;
	v1644 = int32(1)
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v86))+60)) = uint8(v1644)
	v1646 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l2))))
	v1658 = v1646
	v1659 = v1643
	v1660 = int32(2)
	goto L326
L331:
	;
	if v1639 == int32(0) {
		goto L327
	} else {
		goto L334
	}
L332:
	;
	if v1630 <= v1634 {
		v1639 = v1630
		goto L331
	} else {
		goto L333
	}
L333:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+36)) = v1634
	v1639 = v1634
	goto L331
L334:
	;
	v1643 = v1639
	goto L330
L335:
	;
	v1656 = int32(2)
	goto L337
L336:
	;
	v1656 = int32(1)
	goto L337
L337:
	;
	v1658 = v1648
	v1659 = int32(0)
	v1660 = v1656
	goto L326
L338:
	;
	v1668 = v1665
	goto L340
L339:
	;
	v1668 = int32(0)
	goto L340
L340:
	;
	v1671 = int32(7)
	v1673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1658)>>(uint(int32(3))%32))&v1671)), 16602230, 1))))
	v1674 = int32(base.Ui32(v1668) >> (uint(v1673) % 32))
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+28)) = v86 + int32(76)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+20)) = v86 + int32(36)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+16)) = v86 + int32(75)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+12)) = v86 + int32(60)
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v86))+8)) = v86 + int32(68)
	v1698 = v1675 + v1664 + int32(base.Ui32(v1658)>>(uint(int32(15))%32))&v1671*v1668
	if base.Ui32(v1676) < base.Ui32(v1698) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v1700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v1700].(func(*base.Module, int32, int32))(m, l0, v1698)
	mBase = m.M
	v1702 = m.ExcPending
	if v1702 != 0 {
		goto L12
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	v1704 = v86 + int32(8)
	if v1674 != 0 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	goto L343
L345:
	;
	v1705 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v1674, l2)
	mBase = m.M
	v1706 = m.ExcPending
	if v1706 != 0 {
		goto L12
	} else {
		goto L348
	}
L346:
	;
	v1707 = l0
	goto L347
L347:
	;
	v1708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 4)))
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1708)), 0, 4)))
	if v1709 != 0 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	v1707 = v1705
	goto L347
L349:
	;
	v1713 = int32(base.Ui32(int32(539700480)) >> (uint(v1709<<(uint(int32(3))%32)) % 32))
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 4, 4)))
	v1716 = v1714 + int32(1)
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 8, 4)))
	if base.Ui32(v1717) < base.Ui32(v1716) {
		goto L352
	} else {
		goto L353
	}
L350:
	;
	goto L351
L351:
	;
	v1734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 4, 4)))
	v1736 = v1734 + int32(1)
	v1737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 8, 4)))
	if base.Ui32(v1737) < base.Ui32(v1736) {
		goto L356
	} else {
		goto L357
	}
L352:
	;
	v1719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 12, 4)))
	m.T0[v1719].(func(*base.Module, int32, int32))(m, v1707, v1716)
	mBase = m.M
	v1721 = m.ExcPending
	if v1721 != 0 {
		goto L12
	} else {
		goto L355
	}
L353:
	;
	v1725 = v1714
	v1726 = v1716
	goto L354
L354:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4)) = v1726
	v1728 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1728+v1725)), 0, 1))) = uint8(v1713)
	goto L351
L355:
	;
	v1722 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1725 = v1722
	v1726 = v1722 + int32(1)
	goto L354
L356:
	;
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 12, 4)))
	m.T0[v1739].(func(*base.Module, int32, int32))(m, v1707, v1736)
	mBase = m.M
	v1741 = m.ExcPending
	if v1741 != 0 {
		goto L12
	} else {
		goto L359
	}
L357:
	;
	v1745 = v1734
	v1746 = v1736
	goto L358
L358:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4)) = v1746
	v1748 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))))
	v1750 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748+v1745)), 0, 1))) = uint8(v1750)
	v1752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 4, 4)))
	v1753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1752)), 0, 1))))
	if v1753 != int32(1) {
		goto L360
	} else {
		goto L361
	}
L359:
	;
	v1742 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1745 = v1742
	v1746 = v1742 + int32(1)
	goto L358
L360:
	;
	if v1674 == v1668 {
		goto L30
	} else {
		goto L408
	}
L361:
	;
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 8, 4)))
	v1757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 0, 1))))
	v1758 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1760 = v1758 + int32(1)
	v1761 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+8))
	if base.Ui32(v1761) < base.Ui32(v1760) {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 12, 4)))
	m.T0[v1763].(func(*base.Module, int32, int32))(m, v1707, v1760)
	mBase = m.M
	v1765 = m.ExcPending
	if v1765 != 0 {
		goto L12
	} else {
		goto L365
	}
L363:
	;
	v1769 = v1758
	v1770 = v1760
	goto L364
L364:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4)) = v1770
	v1772 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1772+v1769)), 0, 1))) = uint8(v1757)
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 12, 4)))
	v1776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1775)), 0, 4)))
	if int32(0) < v1776 {
		goto L366
	} else {
		goto L367
	}
L365:
	;
	v1766 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1769 = v1766
	v1770 = v1766 + int32(1)
	goto L364
L366:
	;
	v1784 = v1776
	goto L369
L367:
	;
	goto L368
L368:
	;
	v1841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 20, 4)))
	v1842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1841)), 0, 4)))
	if v1842 == int32(0) {
		goto L360
	} else {
		goto L376
	}
L369:
	;
	v1800 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1802 = v1800 + int32(1)
	v1803 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+8))
	if base.Ui32(v1803) < base.Ui32(v1802) {
		goto L371
	} else {
		goto L372
	}
L370:
	;
	goto L368
L371:
	;
	v1805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 12, 4)))
	m.T0[v1805].(func(*base.Module, int32, int32))(m, v1707, v1802)
	mBase = m.M
	v1807 = m.ExcPending
	if v1807 != 0 {
		goto L12
	} else {
		goto L374
	}
L372:
	;
	v1811 = v1800
	v1812 = v1802
	goto L373
L373:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4)) = v1812
	v1814 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))))
	v1816 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1814+v1811)), 0, 1))) = uint8(v1816)
	v1819 = v1784 - int32(1)
	if v1819 != 0 {
		v1784 = v1819
		goto L369
	} else {
		goto L375
	}
L374:
	;
	v1808 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1811 = v1808
	v1812 = v1808 + int32(1)
	goto L373
L375:
	;
	goto L370
L376:
	;
	v1845 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1704))+16))
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845)), 0, 4)))
	v1847 = v1846 + v1842
	v1848 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1849 = v1848
	v1850 = v1846
	goto L377
L377:
	;
	v1870 = v1847 - v1850
	v1871 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+8))
	if base.Ui32(v1871-v1849) < base.Ui32(v1870) {
		goto L379
	} else {
		goto L380
	}
L378:
	;
	goto L360
L379:
	;
	v1875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1707)), 12, 4)))
	m.T0[v1875].(func(*base.Module, int32, int32))(m, v1707, v1849+v1870)
	mBase = m.M
	v1877 = m.ExcPending
	if v1877 != 0 {
		goto L12
	} else {
		goto L382
	}
L380:
	;
	v1883 = v1849
	v1885 = v1870
	goto L381
L381:
	;
	if v1885 != 0 {
		goto L386
	} else {
		goto L387
	}
L382:
	;
	v1878 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+8))
	v1879 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v1880 = v1878 - v1879
	if base.Ui32(v1870) < base.Ui32(v1880) {
		goto L383
	} else {
		goto L384
	}
L383:
	;
	v1882 = v1870
	goto L385
L384:
	;
	v1882 = v1880
	goto L385
L385:
	;
	v1883 = v1879
	v1885 = v1882
	goto L381
L386:
	;
	v1886 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))))
	v1887 = v1886 + v1883
	v1888 = int32(0)
	if base.Ui32(v1885) < base.Ui32(int32(16)) {
		v1939 = v1888
		goto L390
	} else {
		goto L391
	}
L387:
	;
	v2098 = v1883
	goto L388
L388:
	;
	v2099 = v2098 + v1885
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4)) = v2099
	v2101 = v1850 + v1885
	if v2101 != v1847 {
		v1849 = v2099
		v1850 = v2101
		goto L377
	} else {
		goto L407
	}
L389:
	;
	v2076 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1707))+4))
	v2098 = v2076
	goto L388
L390:
	;
	v1951 = v1885 & int32(3)
	if v1951 != 0 {
		goto L397
	} else {
		goto L398
	}
L391:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1850-(v1883+v1886)) {
		v1939 = v1888
		goto L390
	} else {
		goto L392
	}
L392:
	;
	v1896 = v1885 & int32(-16)
	v1897 = v1850
	v1902 = v1887
	v1909 = v1896
	goto L393
L393:
	;
	v1918 = int32(0)
	base.Simd_p_fx0(m, v1897, v1902)
	v1922 = int32(16)
	v1927 = v1909 - v1922
	if v1927 != 0 {
		v1897 = v1897 + v1922
		v1902 = v1902 + v1922
		v1909 = v1927
		goto L393
	} else {
		goto L395
	}
L394:
	;
	if v1885 == v1896 {
		goto L389
	} else {
		goto L396
	}
L395:
	;
	goto L394
L396:
	;
	v1939 = v1896
	goto L390
L397:
	;
	v1952 = v1939
	v1957 = v1951
	goto L400
L398:
	;
	v1981 = v1939
	goto L399
L399:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1939-v1885) {
		goto L389
	} else {
		goto L403
	}
L400:
	;
	v1975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952+v1850)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952+v1887)), 0, 1))) = uint8(v1975)
	v1977 = int32(1)
	v1978 = v1952 + v1977
	v1980 = v1957 - v1977
	if v1980 != 0 {
		v1952 = v1978
		v1957 = v1980
		goto L400
	} else {
		goto L402
	}
L401:
	;
	v1981 = v1978
	goto L399
L402:
	;
	goto L401
L403:
	;
	v2011 = v1887
	v2016 = v1885
	v2018 = v1850
	goto L404
L404:
	;
	v2026 = v1981 + v2011
	v2027 = v1981 + v2018
	v2028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026)), 0, 1))) = uint8(v2028)
	v2030 = int32(1)
	v2034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027+v2030)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026+v2030)), 0, 1))) = uint8(v2034)
	v2036 = int32(2)
	v2040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027+v2036)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026+v2036)), 0, 1))) = uint8(v2040)
	v2042 = int32(3)
	v2046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2027+v2042)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2026+v2042)), 0, 1))) = uint8(v2046)
	v2048 = int32(4)
	v2053 = v2016 - v2048
	if v1981 != v2053 {
		v2011 = v2011 + v2048
		v2016 = v2053
		v2018 = v2018 + v2048
		goto L404
	} else {
		goto L406
	}
L405:
	;
	goto L389
L406:
	;
	goto L405
L407:
	;
	goto L378
L408:
	;
	v2126 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v1707, v1668-v1674, l2)
	mBase = m.M
	v2127 = m.ExcPending
	if v2127 != 0 {
		goto L12
	} else {
		goto L409
	}
L409:
	;
	goto L30
L410:
	;
	v2131 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+20))
	v2132 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+12))
	if v2132 == int32(0) {
		goto L414
	} else {
		goto L415
	}
L411:
	;
	goto L412
L412:
	;
	v2145 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v1220))+11)))
	if int32(0) <= v2145 {
		goto L30
	} else {
		goto L417
	}
L413:
	;
	goto L412
L414:
	;
	F_dlfree(m, v2132)
	mBase = m.M
	goto L413
L415:
	;
	v2136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2136 == int32(0) {
		goto L414
	} else {
		goto L416
	}
L416:
	;
	v2140 = F_malloc_usable_size(m, v2132)
	mBase = m.M
	v2143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2140))
	goto L414
L417:
	;
	v2148 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))+8))
	v2149 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v1220))))
	if v2149 == int32(0) {
		goto L419
	} else {
		goto L420
	}
L418:
	;
	goto L30
L419:
	;
	F_dlfree(m, v2149)
	mBase = m.M
	goto L418
L420:
	;
	v2153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2153 == int32(0) {
		goto L419
	} else {
		goto L421
	}
L421:
	;
	v2157 = F_malloc_usable_size(m, v2149)
	mBase = m.M
	v2160 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2157))
	goto L419
L422:
	;
	v2166 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+20))
	v2167 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+12))
	if v2167 == int32(0) {
		goto L426
	} else {
		goto L427
	}
L423:
	;
	goto L424
L424:
	;
	v2180 = int32(*(*int8)(unsafe.Add(mBase, uint64(uint32(v133))+11)))
	if int32(0) <= v2180 {
		goto L30
	} else {
		goto L429
	}
L425:
	;
	goto L424
L426:
	;
	F_dlfree(m, v2167)
	mBase = m.M
	goto L425
L427:
	;
	v2171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2171 == int32(0) {
		goto L426
	} else {
		goto L428
	}
L428:
	;
	v2175 = F_malloc_usable_size(m, v2167)
	mBase = m.M
	v2178 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2175))
	goto L426
L429:
	;
	v2183 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))+8))
	v2184 = *(*int32)(unsafe.Add(mBase, uint64(uint32(v133))))
	if v2184 == int32(0) {
		goto L431
	} else {
		goto L432
	}
L430:
	;
	goto L30
L431:
	;
	F_dlfree(m, v2184)
	mBase = m.M
	goto L430
L432:
	;
	v2188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2188 == int32(0) {
		goto L431
	} else {
		goto L433
	}
L433:
	;
	v2192 = F_malloc_usable_size(m, v2184)
	mBase = m.M
	v2195 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2192))
	goto L431
L434:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v2241
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v24))+28)) = v69
	v2247 = *(*int64)(unsafe.Add(mBase, uint64(uint32(l1))))
	*(*int64)(unsafe.Add(mBase, uint64(uint32(v24))+16)) = v2247
	v2249 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l1))+8))
	*(*int32)(unsafe.Add(mBase, uint64(uint32(v24))+24)) = v2249
	if v67&int32(4096) != 0 {
		goto L444
	} else {
		goto L445
	}
L435:
	;
	v2230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v2231 = v2230 - v69
	v2232 = int32(0)
	if v2232 < v2231 {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	goto L437
L437:
	;
	if v69 != int32(1) {
		goto L441
	} else {
		goto L442
	}
L438:
	;
	v2235 = v2231
	goto L440
L439:
	;
	v2235 = v2232
	goto L440
L440:
	;
	v2241 = v2235
	v2242 = v68
	v2243 = v2235 + v2227
	goto L434
L441:
	;
	v2240 = v68
	goto L443
L442:
	;
	v2240 = int32(0)
	goto L443
L443:
	;
	v2241 = v2224
	v2242 = v2240
	v2243 = v2227
	goto L434
L444:
	;
	v2255 = int32(69)
	goto L446
L445:
	;
	v2255 = int32(101)
	goto L446
L446:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 1))) = uint8(v2255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 44, 4))) = v2223
	*(*uint8)(unsafe.Add(mBase, uint64(uint32(v24))+32)) = uint8(v2242)
	v2263 = v2223 >> (uint(int32(31)) % 32)
	v2265 = v2223 ^ v2263 - v2263
	if base.Ui32(int32(999)) < base.Ui32(v2265) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v2268 = int32(6)
	goto L449
L448:
	;
	v2268 = int32(5)
	goto L449
L449:
	;
	if base.Ui32(v2265) < base.Ui32(int32(100)) {
		goto L450
	} else {
		goto L451
	}
L450:
	;
	v2271 = int32(4)
	goto L452
L451:
	;
	v2271 = v2268
	goto L452
L452:
	;
	v2273 = int32(0)
	v2275 = v2243 + v2271 + base.B2i32(v2242 != v2273)
	v2276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v2273 < v2276 {
		goto L453
	} else {
		goto L454
	}
L453:
	;
	v2279 = v2276 - v2275
	if base.Ui32(v2279) <= base.Ui32(v2276) {
		goto L456
	} else {
		goto L457
	}
L454:
	;
	goto L455
L455:
	;
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2314 = v2313 + v2275
	v2315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v2315) < base.Ui32(v2314) {
		goto L470
	} else {
		goto L471
	}
L456:
	;
	v2282 = v2279
	goto L458
L457:
	;
	v2282 = int32(0)
	goto L458
L458:
	;
	v2285 = int32(7)
	v2287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v67)>>(uint(int32(3))%32))&v2285)), 16602230, 1))))
	v2288 = int32(base.Ui32(v2282) >> (uint(v2287) % 32))
	v2289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v2296 = v2289 + (v2282*(int32(base.Ui32(v67)>>(uint(int32(15))%32))&v2285) + v2275)
	v2297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v2297) < base.Ui32(v2296) {
		goto L459
	} else {
		goto L460
	}
L459:
	;
	v2299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v2299].(func(*base.Module, int32, int32))(m, l0, v2296)
	mBase = m.M
	v2301 = m.ExcPending
	if v2301 != 0 {
		goto L12
	} else {
		goto L462
	}
L460:
	;
	goto L461
L461:
	;
	if v2288 != 0 {
		goto L463
	} else {
		goto L464
	}
L462:
	;
	goto L461
L463:
	;
	v2304 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v2288, l2)
	mBase = m.M
	v2305 = m.ExcPending
	if v2305 != 0 {
		goto L12
	} else {
		goto L466
	}
L464:
	;
	v2306 = l0
	goto L465
L465:
	;
	v2307 = F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_(m, v24+int32(12), v2306)
	mBase = m.M
	v2308 = m.ExcPending
	if v2308 != 0 {
		goto L12
	} else {
		goto L467
	}
L466:
	;
	v2306 = v2304
	goto L465
L467:
	;
	if v2282 == v2288 {
		goto L21
	} else {
		goto L468
	}
L468:
	;
	v2311 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v2307, v2282-v2288, l2)
	mBase = m.M
	v2312 = m.ExcPending
	if v2312 != 0 {
		goto L12
	} else {
		goto L469
	}
L469:
	;
	goto L21
L470:
	;
	v2317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v2317].(func(*base.Module, int32, int32))(m, l0, v2314)
	mBase = m.M
	v2319 = m.ExcPending
	if v2319 != 0 {
		goto L12
	} else {
		goto L473
	}
L471:
	;
	goto L472
L472:
	;
	v2322 = F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_(m, v24+int32(12), l0)
	mBase = m.M
	v2323 = m.ExcPending
	if v2323 != 0 {
		goto L12
	} else {
		goto L474
	}
L473:
	;
	goto L472
L474:
	;
	goto L21
}
func F__ZN3fmt3v126detail17write_significandIcjTnNSt3__29enable_ifIXsr3std11is_integralIT0_EE5valueEiE4typeELi0EEEPT_S9_S5_iiS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v26 int64
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int64
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	v5 = l4
	if v5 == int32(0) {
		if base.Ui32(l1) < base.Ui32(int32(100)) {
			v48 = l1
			v52 = l2
		} else {
			v16 = l1
			v20 = l2
			for {
				v26 = base.I64_extend_i32_u(v16) * int64(5497558139)
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+(l0-int32(2)))), 0, 2))) = uint16(v32)
				v35 = v20 - int32(2)
				if base.Ui32(int32(-939524097)) < base.Ui32(v16) {
					v43 = int32(33554432)
				} else {
					v43 = int32(0)
				}
				v44 = base.I32_wrap_i64(int64(base.Ui64(v26)>>(uint(int64(39))%64))) | v43
				if base.Ui32(int32(99)) < base.Ui32(v44) {
					v16 = v44
					v20 = v35
					continue
				} else {
					break
				}
				break
			}
			v48 = v44
			v52 = v35
		}
		if base.Ui32(int32(10)) <= base.Ui32(v48) {
			v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48<<(uint(int32(1))%32))), 16601714, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v52-int32(2))), 0, 2))) = uint16(v62)
			return l0 + l2
		} else {
			v70 = v48 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v52-int32(1))), 0, 1))) = uint8(v70)
			return l0 + l2
		}
	} else {
		v76 = l0 + l2 + int32(1)
		v77 = l2 - l3
		if v77 < int32(2) {
			v108 = l1
			v113 = v76
		} else {
			v80 = int32(1)
			v85 = l1
			v89 = int32(base.Ui32(v77)>>(uint(v80)%32)) + v80
			v90 = v76
			for {
				v93 = v90 - int32(2)
				v94 = int32(100)
				v95 = base.I32_div_u_s(v85, v94)
				v99 = int32(1)
				v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v85-v95*v94)<<(uint(v99)%32))), 16601714, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))) = uint16(v101)
				v104 = v89 - v99
				if base.Ui32(v99) < base.Ui32(v104) {
					v85 = v95
					v89 = v104
					v90 = v93
					continue
				} else {
					break
				}
				break
			}
			v108 = v95
			v113 = v93
		}
		if v77&int32(1) == int32(0) {
			v129 = v108
			v130 = v113
		} else {
			v120 = v113 - int32(1)
			v121 = int32(10)
			v122 = base.I32_div_u_s(v108, v121)
			v127 = v108 - v122*v121 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v127)
			v129 = v122
			v130 = v120
		}
		v132 = v130 - int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))) = uint8(v5)
		if base.Ui32(v129) < base.Ui32(int32(100)) {
			v176 = v129
			v177 = l3
		} else {
			v139 = v130 - int32(3)
			v143 = v129
			v144 = l3
			for {
				v148 = base.I64_extend_i32_u(v143) * int64(5497558139)
				v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(int64(base.Ui64(v148)>>(uint(int64(31))%64)))&int32(254))), 16601456, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))) = uint16(v154)
				v156 = int32(2)
				v159 = v144 - v156
				if base.Ui32(int32(-939524097)) < base.Ui32(v143) {
					v167 = int32(33554432)
				} else {
					v167 = int32(0)
				}
				v168 = base.I32_wrap_i64(int64(base.Ui64(v148)>>(uint(int64(39))%64))) | v167
				if base.Ui32(int32(99)) < base.Ui32(v168) {
					v139 = v139 - v156
					v143 = v168
					v144 = v159
					continue
				} else {
					break
				}
				break
			}
			v176 = v168
			v177 = v159
		}
		v179 = v132 - l3
		if base.Ui32(int32(10)) <= base.Ui32(v176) {
			v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176<<(uint(int32(1))%32))), 16601714, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v177-int32(2))), 0, 2))) = uint16(v187)
			return v76
		} else {
			v194 = v176 | int32(48)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v177-int32(1))), 0, 1))) = uint8(v194)
			return v76
		}
	}
}
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138, v138__h uint64
	_, _ = v138, v138__h
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v260 int32
	_ = v260
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	v16 = l2 + int32(4)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = int32(base.Ui32(v17)>>(uint(int32(15))%32)) & int32(7)
	if v21 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return l0
L2:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L14
	}
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v28 = l1
	goto L6
L6:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v43 = v41 + int32(1)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v44) < base.Ui32(v43) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L1
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v46].(func(*base.Module, int32, int32))(m, l0, v43)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v54 = v41
	v55 = v43
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v55
	v57 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v54)), 0, 1))) = uint8(v26)
	v61 = v28 - int32(1)
	if v61 != 0 {
		v28 = v61
		goto L6
	} else {
		goto L13
	}
L11:
	;
	return int32(0)
L12:
	;
	v51 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
	v54 = v51
	v55 = v51 + int32(1)
	goto L10
L13:
	;
	goto L7
L14:
	;
	if v21 == int32(0) {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v66 = v21 + v16
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v70 = v67
	v80 = int32(0)
	goto L16
L16:
	;
	v84 = v70
	v88 = v16
	goto L18
L17:
	;
	goto L1
L18:
	;
	v96 = v66 - v88
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v97-v84) < base.Ui32(v96) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v281 = v80 + int32(1)
	if v281 != l1 {
		v70 = v276
		v80 = v281
		goto L16
	} else {
		goto L49
	}
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v101].(func(*base.Module, int32, int32))(m, l0, v84+v96)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L11
	} else {
		goto L23
	}
L21:
	;
	v109 = v84
	v110 = v96
	goto L22
L22:
	;
	if v110 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v104 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+8))
	v105 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
	v106 = v104 - v105
	if base.Ui32(v96) < base.Ui32(v106) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v108 = v96
	goto L26
L25:
	;
	v108 = v106
	goto L26
L26:
	;
	v109 = v105
	v110 = v108
	goto L22
L27:
	;
	v112 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))))
	v113 = v112 + v109
	v114 = int32(0)
	if base.Ui32(v110) < base.Ui32(int32(16)) {
		v156 = v114
		goto L31
	} else {
		goto L32
	}
L28:
	;
	v275 = v109
	goto L29
L29:
	;
	v276 = v275 + v110
	*(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4)) = v276
	v278 = v110 + v88
	if v278 != v66 {
		v84 = v276
		v88 = v278
		goto L18
	} else {
		goto L48
	}
L30:
	;
	v260 = *(*int32)(unsafe.Add(mBase, uint64(uint32(l0))+4))
	v275 = v260
	goto L29
L31:
	;
	v163 = v110 & int32(3)
	if v163 != 0 {
		goto L38
	} else {
		goto L39
	}
L32:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v88-(v109+v112)) {
		v156 = v114
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v122 = v110 & int32(-16)
	v125 = v88
	v126 = v113
	v130 = v122
	goto L34
L34:
	;
	v137 = int32(0)
	base.Simd_p_fx0(m, v125, v126)
	v141 = int32(16)
	v146 = v130 - v141
	if v146 != 0 {
		v125 = v125 + v141
		v126 = v126 + v141
		v130 = v146
		goto L34
	} else {
		goto L36
	}
L35:
	;
	if v110 == v122 {
		goto L30
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	v156 = v122
	goto L31
L38:
	;
	v166 = v156
	v167 = v163
	goto L41
L39:
	;
	v188 = v156
	goto L40
L40:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v156-v110) {
		goto L30
	} else {
		goto L44
	}
L41:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v88)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v113)), 0, 1))) = uint8(v180)
	v182 = int32(1)
	v183 = v166 + v182
	v185 = v167 - v182
	if v185 != 0 {
		v166 = v183
		v167 = v185
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v188 = v183
	goto L40
L43:
	;
	goto L42
L44:
	;
	v208 = v113
	v213 = v88
	v216 = v110
	goto L45
L45:
	;
	v217 = v188 + v208
	v218 = v188 + v213
	v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 1))) = uint8(v219)
	v221 = int32(1)
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v221)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v221)), 0, 1))) = uint8(v225)
	v227 = int32(2)
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v227)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v227)), 0, 1))) = uint8(v231)
	v233 = int32(3)
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+v233)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v233)), 0, 1))) = uint8(v237)
	v239 = int32(4)
	v244 = v216 - v239
	if v188 != v244 {
		v208 = v208 + v239
		v213 = v213 + v239
		v216 = v244
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L30
L47:
	;
	goto L46
L48:
	;
	goto L19
L49:
	;
	goto L17
}
