package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8Datafile12set_filepathEPKc(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v4 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v19 = F_strlen(m, l1)
	mBase = m.M
	v22 = F___wrap_malloc(m, v19+int32(1))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	goto L3
L5:
	;
	F_dlfree(m, v4)
	mBase = m.M
	goto L4
L6:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v8 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v12 = F_malloc_usable_size(m, v4)
	mBase = m.M
	v15 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v12))
	goto L5
L8:
	;
	return
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v22
	v25 = F___stpcpy(m, v22, l1)
	mBase = m.M
	goto L10
L10:
	;
	v29 = F_strlen(m, v22)
	mBase = m.M
	v36 = v29 + int32(1)
	goto L13
L11:
	;
	if v48 != 0 {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v38 = int32(0)
	if v36 == v38 {
		v48 = v38
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v48 = v43
	goto L12
L15:
	;
	v42 = v36 - int32(1)
	v43 = v42 + v22
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v44 != int32(47) {
		v36 = v42
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v51 = v48 + int32(1)
	goto L19
L18:
	;
	v51 = v22
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v51
	return
}
func F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v6 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v22 = F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m, l1, l2, l3, int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
	goto L3
L5:
	;
	F_dlfree(m, v6)
	mBase = m.M
	goto L4
L6:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v10 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v14 = F_malloc_usable_size(m, v6)
	mBase = m.M
	v17 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v14))
	goto L5
L8:
	;
	return
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v22
	if v22 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v28 = F_strlen(m, v22)
	mBase = m.M
	v35 = v28 + int32(1)
	goto L15
L11:
	;
	goto L12
L12:
	;
	return
L13:
	;
	if v47 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	goto L13
L15:
	;
	v37 = int32(0)
	if v35 == v37 {
		v47 = v37
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v47 = v42
	goto L14
L17:
	;
	v41 = v35 - int32(1)
	v42 = v41 + v22
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v43 != int32(47) {
		v35 = v41
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v50 = v47 + int32(1)
	goto L21
L20:
	;
	v50 = v22
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v50
	goto L12
}
func F__ZN8Geometry10find_classEPKcm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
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
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559024, 0, 4)))
	if v6 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v132
L2:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = v131
	goto L1
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559028, 0, 4)))
	if v23 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v9 != l1 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v12, l1, l0, l1, int32(0))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v17 != 0 {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v130 = int32(18559024)
	goto L2
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559032, 0, 4)))
	if v38 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L10:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v26 != l1 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v29, l1, l0, l1, int32(0))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	if v34 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v130 = int32(18559028)
	goto L2
L14:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559036, 0, 4)))
	if v53 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v41 != l1 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v44, l1, l0, l1, int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	if v49 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	v130 = int32(18559032)
	goto L2
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559040, 0, 4)))
	if v68 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v56 != l1 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v59, l1, l0, l1, int32(0))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	if v64 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v130 = int32(18559036)
	goto L2
L24:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559044, 0, 4)))
	if v83 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v71 != l1 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v74, l1, l0, l1, int32(0))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	if v79 != 0 {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v130 = int32(18559040)
	goto L2
L29:
	;
	v97 = int32(0)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559048, 0, 4)))
	if v99 == v97 {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	if v86 != l1 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v89, l1, l0, l1, int32(0))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L6
	} else {
		goto L32
	}
L32:
	;
	if v94 != 0 {
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v130 = int32(18559044)
	goto L2
L34:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559052, 0, 4)))
	if v114 == int32(0) {
		v132 = v97
		goto L1
	} else {
		goto L39
	}
L35:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	if v102 != l1 {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v105, l1, l0, l1, int32(0))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	if v110 != 0 {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	v130 = int32(18559048)
	goto L2
L39:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	if v117 != l1 {
		v132 = v97
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4)))
	v125 = m.T0[v124].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18519836), v120, l1, l0, l1, int32(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	if v125 != 0 {
		v132 = v97
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v130 = int32(18559052)
	goto L2
}
func F__ZN8Geometry18init_from_opresultEP6StringPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2+int32(4), int32(-1), int32(1), l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11 + int32(4)
	}
}
func F__ZN8SEQUENCE11read_unlockEP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1248, 1))))
	if v4 == int32(0) {
		v8 = l0 + int32(168)
		for {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
			v20 = int32(1)
			v24 = v19 & int32(2147483647)
			if v24 != v20 {
				v27 = v19 - v20
			} else {
				v27 = int32(0)
			}
			if v24 != int32(2147483647) {
				v31 = v27
			} else {
				v31 = int32(0)
			}
			v33 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v19, v31)
			if v33 != v19 {
				continue
			} else {
				break
			}
			break
		}
		if v31 != 0 {
		} else {
			v35 = int32(0)
			if base.B2i32(v18 == v35)&base.B2i32(v35 <= v19) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v8, v24)
				mBase = m.M
			}
		}
	} else {
	}
	return
}
func F__ZN8SEQUENCE9read_lockEP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1248, 1))))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = l0 + int32(168)
	v11 = F___pthread_rwlock_tryrdlock(m, v8)
	mBase = m.M
	if v11 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	goto L3
L5:
	;
	goto L4
L6:
	;
	v16 = int32(-100)
	goto L7
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v18 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v31 = F___pthread_rwlock_tryrdlock(m, v8)
	mBase = m.M
	if v31 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v21 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v22 = base.AtomicFence(m)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v23 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v26 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v27 = base.AtomicFence(m)
	v29 = v16 + int32(2)
	if v29 != 0 {
		v16 = v29
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v38 = int32(2147483647)
	if v37&v38 != v38 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v73 = F___pthread_rwlock_tryrdlock(m, v8)
	mBase = m.M
	if v73 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v49 = base.AtomicRmwCmpxchg32(m, v8, int32(4), v45, v45+int32(1))
	if v45 != v49 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v51 = int32(-1)
	v53 = base.AtomicRmwCmpxchg32(m, v8, int32(0), v37, v51)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v56 = F___timedwait(m, v8, v51)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v64 = base.AtomicRmwCmpxchg32(m, v8, int32(4), v60, v60-int32(1))
	if v60 != v64 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v56 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v56 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
}
func F__ZN8Sql_path10add_schemaEPPcb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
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
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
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
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v10 = l0 + v7<<(uint(int32(3))%32)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v11 - v12
	v15 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v16 + v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v3)
	v22 = F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m, v10)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v131
L2:
	;
	return int32(0)
L3:
	;
	if v22 != 0 {
		v131 = v15
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 17038784, 0, 8)))
	v30 = int64(32)
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v28), base.I32_wrap_i64(int64(base.Ui64(v28)>>(uint(v30)%64))), base.I32_wrap_i64(v33), base.I32_wrap_i64(int64(base.Ui64(v33)>>(uint(v30)%64))), int32(0))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v118 + int32(1)
	v131 = int32(0)
	goto L1
L6:
	;
	if v42 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v46 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v73 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v50 = l0 + int32(4)
	v52 = v46
	goto L13
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v46<<(uint(int32(3))%32))), 4, 4))) = int32(0)
	v118 = v46
	goto L5
L13:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v55 == int32(0) {
		v131 = v15
		goto L1
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v61 = v52 - int32(1)
	if v61 != 0 {
		v50 = v50 + int32(8)
		v52 = v61
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v118 = int32(0)
	goto L5
L18:
	;
	goto L19
L19:
	;
	v79 = l0
	v80 = v73
	v83 = int32(0)
	goto L20
L20:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(4))), 0, 4)))
	if v86 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v118 = v109
	goto L5
L22:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	v91 = int64(32)
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 108, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v88, base.I32_wrap_i64(v89), base.I32_wrap_i64(int64(base.Ui64(v89)>>(uint(v91)%64))), base.I32_wrap_i64(v94), base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(v91)%64))), int32(0))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L2
	} else {
		goto L25
	}
L23:
	;
	v109 = v80
	goto L24
L24:
	;
	v114 = v83 + int32(1)
	if base.Ui32(v114) < base.Ui32(v109) {
		v79 = v79 + int32(8)
		v80 = v109
		v83 = v114
		goto L20
	} else {
		goto L29
	}
L25:
	;
	if v102 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	return int32(1)
L27:
	;
	goto L28
L28:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v109 = v108
	goto L24
L29:
	;
	goto L21
}
func F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 13, 1))))
	if v20&int32(32) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v80
	v92 = int32(1)
	v98 = m.G0
	v100 = v98 - int32(16)
	m.G0 = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v115 = F_find_body(m, v100+int32(7), v79, v80, l0, l2, v100+int32(12), v100+int32(8))
	mBase = m.M
	if v115 != 0 {
		v137 = v92
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v26 = v18 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v26
	v35 = l3
	v36 = int32(0)
	goto L6
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = l3
	v79 = l3
	v80 = l4
	goto L1
L5:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))) = uint8(v72)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(4))), 0, 4)))
	v79 = v74
	v80 = v69
	goto L1
L6:
	;
	v47 = v36 + v26
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 104, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, v18+int32(44), v35, l3+l4)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v69 = int32(31)
	v70 = v18 + int32(43)
	goto L5
L8:
	;
	return int32(0)
L9:
	;
	if v52 <= int32(0) {
		v69 = v36
		v70 = v47
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v58) {
		v69 = v36
		v70 = v47
		goto L5
	} else {
		goto L11
	}
L11:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v58)
	v64 = v36 + int32(1)
	if v64 != int32(31) {
		v35 = v35 + v52
		v36 = v64
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L7
L13:
	;
	m.G0 = v18 + int32(48)
	return v151
L14:
	;
	if v137 != 0 {
		v151 = v92
		goto L13
	} else {
		goto L20
	}
L15:
	;
	m.G0 = v100 + int32(16)
	goto L14
L16:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 12, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 8, 4)))
	v120 = int32(0)
	v122 = F_str_to_datetime_or_date_or_time_body(m, v116, v117, l0, base.I64_extend_i32_u(l6&int32(58720256)), l2, int32(838), int32(-1), v120, v120)
	mBase = m.M
	if v122 != 0 {
		v137 = v92
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 7, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v123)
	v125 = int32(0)
	if v123 == v125 {
		v137 = v125
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v128 == int32(2) {
		v137 = v125
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v131 | int32(2)
	v137 = int32(1)
	goto L15
L20:
	;
	if l6&int32(96) != int32(64) {
		v151 = int32(0)
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v149 = F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m, l0, l1, l2, l6&int32(58720285), v148)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	v151 = v149
	goto L13
}
func F__ZN8feedback8Url_httpD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16880896)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F_my_free(m, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v3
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
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			m.ExcPending = 0
			m.G0 = v3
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
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			F_my_free(m, v12)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v3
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
				v15 = int32(0)
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v15)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					m.ExcPending = 0
					m.G0 = v3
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
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16880984)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					F_my_free(m, v31)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				}
			}
		}
	}
}
