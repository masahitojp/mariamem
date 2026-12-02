package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_client_find_plugin(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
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
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457492, 0, 1))))
	if v11 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(32)
	return v76
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(8668117)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548620, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2059), v19, v21, v8+int32(16))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v32 = int32(27457572)
	goto L8
L5:
	;
	return int32(0)
L6:
	;
	v76 = v3
	goto L1
L7:
	;
	F_mysql_load_plugin(m, l0, l1, int32(2))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L20
	}
L8:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v34 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L9:
	;
	v76 = v37
	goto L1
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v42 == int32(0) {
		v65 = v41
		v66 = v42
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v66-v65 != 0 {
		v32 = v34
		goto L8
	} else {
		goto L19
	}
L12:
	;
	goto L11
L13:
	;
	if v41 != v42 {
		v65 = v41
		v66 = v42
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v46 = int32(1)
	v50 = v38 + v46
	v51 = l1 + v46
	goto L15
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v55 == int32(0) {
		v65 = v54
		v66 = v55
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v65 = v54
	v66 = v55
	goto L12
L17:
	;
	v58 = int32(1)
	if v54 == v55 {
		v50 = v50 + v58
		v51 = v51 + v58
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	goto L9
L20:
	;
	v76 = int32(0)
	goto L1
}
func F_mysql_client_plugin_deinit(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457492, 0, 1))))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457564, 0, 4)))
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v7 = v6
	goto L7
L5:
	;
	goto L6
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457568, 0, 4)))
	if v17 != 0 {
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4)))
	if v10 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v11 = m.T0[v10].(func(*base.Module) int32)(m)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v13 != 0 {
		v7 = v13
		goto L7
	} else {
		goto L14
	}
L12:
	;
	return
L13:
	;
	goto L11
L14:
	;
	goto L8
L15:
	;
	v18 = v17
	goto L18
L16:
	;
	goto L17
L17:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457572, 0, 4)))
	if v28 != 0 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4)))
	if v21 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L17
L20:
	;
	v22 = m.T0[v21].(func(*base.Module) int32)(m)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L12
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v24 != 0 {
		v18 = v24
		goto L18
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	goto L19
L25:
	;
	v29 = v28
	goto L28
L26:
	;
	goto L27
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27457564, 0, 8))) = int64(0)
	v42 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457572, 0, 4))) = v42
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457492, 0, 1))) = uint8(v42)
	F_free_root(m, int32(27457528), v42)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L12
	} else {
		goto L35
	}
L28:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
	if v32 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	v33 = m.T0[v32].(func(*base.Module) int32)(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L12
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v35 != 0 {
		v29 = v35
		goto L28
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	goto L29
L35:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457496, 0, 4)))
	goto L37
L36:
	;
	goto L3
L37:
	;
	goto L39
L39:
	;
	goto L36
}
func F_mysql_errno_to_sqlstate(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	v8 = int32(0)
	v9 = int32(268)
	for {
		v13 = int32(1)
		v14 = int32(base.Ui32(v8+v9) >> (uint(v13) % 32))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14*int32(12))), 18625744, 4)))
		v20 = base.B2i32(base.Ui32(v19) < base.Ui32(l0))
		if base.Ui32(v19) < base.Ui32(l0) {
			v21 = v14 + v13
		} else {
			v21 = v8
		}
		if base.Ui32(v19) < base.Ui32(l0) {
			v22 = v9
		} else {
			v22 = v14
		}
		if v21 != v22 {
			v8 = v21
			v9 = v22
			continue
		} else {
			break
		}
		break
	}
	v26 = v21 * int32(12)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 18625744, 4)))
	if l0 == v27 {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(18625744))), 4, 4)))
		v32 = v31
	} else {
		v32 = int32(8820700)
	}
	return v32
}
func F_mysql_num_fields(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	return v2
}
func F_mysql_real_query(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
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
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 1))))
	if v5&int32(128) == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v74 = int32(1)
	v76 = int32(0)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	v82 = m.T0[v81].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(3), v76, v76, l1, l2, v74, v76)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))))
	if v10 != int32(1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v13|int32(32) != int32(108) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = int32(8693309)
	goto L7
L5:
	;
	if v62-v64 != 0 {
		goto L1
	} else {
		goto L22
	}
L7:
	;
	goto L8
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v25 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v62 = F_tolower(m, v60)
	mBase = m.M
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v64 = F_tolower(m, v63)
	mBase = m.M
	goto L5
L10:
	;
	v30 = l1 + int32(1)
	v31 = v18
	v32 = int32(3)
	v33 = v25
	goto L13
L11:
	;
	v52 = v18
	goto L12
L12:
	;
	v58 = v52
	v60 = int32(0)
	goto L9
L13:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v35 == int32(0) {
		v58 = v31
		v60 = v33
		goto L9
	} else {
		goto L15
	}
L14:
	;
	v52 = v47
	goto L12
L15:
	;
	if v32 == int32(0) {
		v58 = v31
		v60 = v33
		goto L9
	} else {
		goto L16
	}
L16:
	;
	if v33 != v35 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v41 = F_tolower(m, v33)
	mBase = m.M
	v42 = F_tolower(m, v35)
	mBase = m.M
	if v41 != v42 {
		v58 = v31
		v60 = v33
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v44 = int32(1)
	v47 = v31 + v44
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v48 != 0 {
		v30 = v30 + v44
		v31 = v47
		v32 = v32 - v44
		v33 = v48
		goto L13
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L14
L22:
	;
	v72 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))) = uint8(v72)
	goto L1
L23:
	;
	return int32(0)
L24:
	;
	if v82 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v90 = v74
	goto L27
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L23
	} else {
		goto L28
	}
L27:
	;
	return v90
L28:
	;
	v90 = v88
	goto L27
}
func F_mysql_server_init(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v170 int32
	_ = v170
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v222 int32
	_ = v222
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v507 int32
	_ = v507
	var v531 int32
	_ = v531
	var v539 int32
	_ = v539
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v559 int32
	_ = v559
	var v583 int32
	_ = v583
	var v591 int32
	_ = v591
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v686 int32
	_ = v686
	var v703 int32
	_ = v703
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v726 int32
	_ = v726
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v759 int64
	_ = v759
	var v762 int32
	_ = v762
	var v767 int64
	_ = v767
	var v771 int64
	_ = v771
	var v775 int64
	_ = v775
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v793 int64
	_ = v793
	var v796 int32
	_ = v796
	var v801 int64
	_ = v801
	var v805 int64
	_ = v805
	var v809 int64
	_ = v809
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v829 int64
	_ = v829
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v849 int64
	_ = v849
	var v853 int64
	_ = v853
	var v857 int64
	_ = v857
	var v861 int64
	_ = v861
	var v865 int64
	_ = v865
	var v869 int64
	_ = v869
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v887 int64
	_ = v887
	var v890 int32
	_ = v890
	var v895 int64
	_ = v895
	var v899 int64
	_ = v899
	var v903 int64
	_ = v903
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v921 int64
	_ = v921
	var v924 int32
	_ = v924
	var v929 int64
	_ = v929
	var v933 int64
	_ = v933
	var v937 int64
	_ = v937
	var v950 int32
	_ = v950
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v955 int64
	_ = v955
	var v958 int32
	_ = v958
	var v963 int64
	_ = v963
	var v967 int64
	_ = v967
	var v971 int64
	_ = v971
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v989 int64
	_ = v989
	var v992 int32
	_ = v992
	var v997 int64
	_ = v997
	var v1001 int64
	_ = v1001
	var v1005 int64
	_ = v1005
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int64
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1031 int64
	_ = v1031
	var v1035 int64
	_ = v1035
	var v1039 int64
	_ = v1039
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1057 int64
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1065 int64
	_ = v1065
	var v1069 int64
	_ = v1069
	var v1073 int64
	_ = v1073
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1091 int64
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1099 int64
	_ = v1099
	var v1103 int64
	_ = v1103
	var v1107 int64
	_ = v1107
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1146 int32
	_ = v1146
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1159 int32
	_ = v1159
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1174 int32
	_ = v1174
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1216 int32
	_ = v1216
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1229 int32
	_ = v1229
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1273 int32
	_ = v1273
	var v1279 int32
	_ = v1279
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1308 int32
	_ = v1308
	var v1315 int32
	_ = v1315
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1337 int32
	_ = v1337
	var v1339 int32
	_ = v1339
	var v1342 int32
	_ = v1342
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1361 int32
	_ = v1361
	var v1365 int32
	_ = v1365
	var v1366 int32
	_ = v1366
	var v1371 int32
	_ = v1371
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1382 int32
	_ = v1382
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1439 int32
	_ = v1439
	var v1441 int32
	_ = v1441
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1454 int32
	_ = v1454
	var v1455 int32
	_ = v1455
	var v1468 int32
	_ = v1468
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1485 int32
	_ = v1485
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1503 int32
	_ = v1503
	var v1508 int32
	_ = v1508
	var v1512 int32
	_ = v1512
	var v1514 int32
	_ = v1514
	var v1519 int32
	_ = v1519
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1549 int32
	_ = v1549
	var v1554 int32
	_ = v1554
	var v1559 int32
	_ = v1559
	var v1566 int32
	_ = v1566
	var v1569 int32
	_ = v1569
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	var v1580 int32
	_ = v1580
	var v1582 int32
	_ = v1582
	var v1595 int32
	_ = v1595
	var v1603 int32
	_ = v1603
	var v1605 int32
	_ = v1605
	var v1624 int32
	_ = v1624
	var v1638 int32
	_ = v1638
	var v1642 int32
	_ = v1642
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1648 int32
	_ = v1648
	var v1649 int32
	_ = v1649
	var v1655 int32
	_ = v1655
	v3 = int32(0)
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))))
	if v10 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v1655
L2:
	;
	v13 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456928, 0, 1))) = uint8(v13)
	v18 = int32(18966404)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18966404, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27456929, 0, 1))) = uint8(v19)
	v21 = m.G0
	v23 = v21 - int32(528)
	m.G0 = v23
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18966404, 0, 1))))
	if v26 != 0 {
		v1315 = v3
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v1648 = F_my_thread_init(m)
	mBase = m.M
	v1649 = m.ExcPending
	if v1649 != 0 {
		goto L7
	} else {
		goto L352
	}
L5:
	;
	m.G0 = v23 + int32(528)
	if v1315 != 0 {
		v1655 = v13
		goto L1
	} else {
		goto L261
	}
L6:
	;
	v28 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18966404, 0, 1))) = uint8(v28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4))) = int32(432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126860, 0, 4))) = int32(448)
	v36 = int32(18966408)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966408, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966408, 0, 4))) = v38 + v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892812, 0, 4))) = int32(0)
	v47 = F_sysconf(m, int32(30))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519688, 0, 4))) = v47
	v50 = F_getenv(m, int32(8763153))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	return int32(0)
L8:
	;
	if v50 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v54 = int32(10)
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v55 == int32(0) {
		v88 = v50
		v92 = v54
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v389 = F_getenv(m, int32(8742325))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L7
	} else {
		goto L83
	}
L12:
	;
	v95 = v23 + int32(16)
	v103 = m.G0
	v105 = v103 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = int32(0)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v112 = v88
	goto L24
L13:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v64 = v50
	v65 = v55
	goto L14
L14:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(1)+v65&int32(255))), 0, 1))))
	if v73&int32(8) != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v65&int32(255) == int32(48) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v77 = v64 + int32(1)
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v78 != 0 {
		v64 = v77
		v65 = v78
		goto L14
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
	v88 = v77
	v92 = v54
	goto L12
L20:
	;
	v85 = int32(8)
	goto L22
L21:
	;
	v85 = int32(10)
	goto L22
L22:
	;
	v88 = v64
	v92 = v85
	goto L12
L23:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126856, 0, 4))) = v376 | int32(384)
	goto L11
L24:
	;
	v123 = v112 + int32(1)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(1)+v124)), 0, 1))))
	if v126&int32(8) != 0 {
		v112 = v123
		goto L24
	} else {
		goto L26
	}
L25:
	;
	switch v124 - int32(43) {
	case 0:
		v133 = v123
		goto L29
	default:
		goto L30
	case 2:
		goto L28
	}
L26:
	;
	goto L25
L27:
	;
	v138 = int32(-2147483647)
	v143 = v136
	goto L31
L28:
	;
	v136 = v123
	v137 = int32(0)
	goto L27
L29:
	;
	v136 = v133
	v137 = int32(1)
	goto L27
L30:
	;
	v133 = v123 - int32(1)
	goto L29
L31:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	v151 = v143 + int32(1)
	if v149 == int32(48) {
		v143 = v151
		goto L31
	} else {
		goto L33
	}
L32:
	;
	if int32(37) <= v92 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	goto L32
L34:
	;
	v373 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4))) = v366
	goto L23
L35:
	;
	if v136 == v270 {
		goto L61
	} else {
		goto L62
	}
L36:
	;
	v157 = v105
	v160 = v149
	v161 = int32(0)
	goto L39
L37:
	;
	goto L38
L38:
	;
	v209 = v105
	v212 = v149
	v213 = int32(0)
	goto L50
L39:
	;
	v170 = (v160 - int32(48)) & int32(255)
	if base.Ui32(v170) <= base.Ui32(int32(9)) {
		v194 = v170
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v264 = v161
	v270 = v161 + v151 - int32(1)
	goto L35
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v194
	if base.Ui32(v92) <= base.Ui32(v194) {
		goto L47
	} else {
		goto L48
	}
L42:
	;
	if base.Ui32((v160-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v194 = v160&int32(255) - int32(55)
	goto L41
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(int32(25)) < base.Ui32((v160-int32(97))&int32(255)) {
		v194 = int32(127)
		goto L41
	} else {
		goto L46
	}
L46:
	;
	v194 = (v160 - int32(61)) & int32(255)
	goto L41
L47:
	;
	goto L40
L48:
	;
	if base.Ui32(int32(19)) < base.Ui32(v161) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v151)), 0, 1))))
	v157 = v157 + int32(4)
	v160 = v202
	v161 = v161 + int32(1)
	goto L39
L50:
	;
	v222 = (v212 - int32(48)) & int32(255)
	if base.Ui32(v222) < base.Ui32(int32(10)) {
		v246 = v222
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v264 = v213
	v270 = v213 + v151 - int32(1)
	goto L35
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4))) = v246
	if v92 <= v246 {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	if base.Ui32(int32(26)) <= base.Ui32((v212-int32(65))&int32(255)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if base.Ui32(int32(25)) < base.Ui32((v212-int32(97))&int32(255)) {
		v246 = int32(127)
		goto L52
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v246 = v212&int32(255) - int32(55)
	goto L52
L57:
	;
	v246 = (v212 - int32(87)) & int32(255)
	goto L52
L58:
	;
	goto L51
L59:
	;
	if base.Ui32(int32(19)) < base.Ui32(v213) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213+v151)), 0, 1))))
	v209 = v209 + int32(4)
	v212 = v254
	v213 = v213 + int32(1)
	goto L50
L61:
	;
	v366 = int32(18)
	goto L34
L62:
	;
	goto L63
L63:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v264) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v366 = int32(68)
	goto L34
L65:
	;
	if v137 != 0 {
		goto L77
	} else {
		goto L78
	}
L66:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	if int32(0)-v322 < v319 {
		goto L64
	} else {
		goto L75
	}
L67:
	;
	v282 = int32(-1)
	v285 = v264<<(uint(int32(2))%32) + v105 - int32(4)
	v286 = v264
	v287 = int32(0)
	v290 = v138
	goto L70
L68:
	;
	goto L69
L69:
	;
	v308 = int32(0)
	if v264-int32(1) != 0 {
		v337 = v308
		goto L65
	} else {
		goto L74
	}
L70:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	if int32(0)-v293 < v290 {
		goto L64
	} else {
		goto L72
	}
L71:
	;
	v316 = v299
	v317 = v302
	v319 = v301
	goto L66
L72:
	;
	v299 = v282*v293 + v287
	v301 = base.I32_div_s(v293+v290, v92)
	v302 = v282 * v92
	v303 = int32(1)
	v304 = v286 - v303
	if v303 < v304 {
		v282 = v302
		v285 = v285 - int32(4)
		v286 = v304
		v287 = v299
		v290 = v301
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v316 = v308
	v317 = int32(-1)
	v319 = v138
	goto L66
L75:
	;
	v337 = v322*v317 + v316
	goto L65
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v349
	v366 = int32(0)
	goto L34
L77:
	;
	v338 = int32(68)
	if v337 == int32(-2147483648) {
		v366 = v338
		goto L34
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	if int32(0) <= v337 {
		v349 = v337
		goto L76
	} else {
		goto L82
	}
L80:
	;
	v342 = int32(0) - v337
	if int32(2147483647) < v342 {
		v366 = v338
		goto L34
	} else {
		goto L81
	}
L81:
	;
	v349 = v342
	goto L76
L82:
	;
	v366 = int32(68)
	goto L34
L83:
	;
	if v389 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v391 = int32(10)
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))))
	if v392 == int32(0) {
		v425 = v389
		v429 = v391
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v726 = int32(18966416)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966412, 0, 4))) = v726
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891760, 0, 4))) = int32(8544649)
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 13678160, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966416, 0, 4))) = v733
	v736 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966420, 0, 4))) = v736
	v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18966732, 0, 1))))
	if v741 != 0 {
		v1113 = v736
		goto L158
	} else {
		goto L159
	}
L87:
	;
	v432 = v23 + int32(16)
	v440 = m.G0
	v442 = v440 - int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = int32(0)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v449 = v425
	goto L99
L88:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v401 = v389
	v402 = v392
	goto L89
L89:
	;
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+int32(1)+v402&int32(255))), 0, 1))))
	if v410&int32(8) != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v402&int32(255) == int32(48) {
		goto L95
	} else {
		goto L96
	}
L91:
	;
	v414 = v401 + int32(1)
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 1))))
	if v415 != 0 {
		v401 = v414
		v402 = v415
		goto L89
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	goto L90
L94:
	;
	v425 = v414
	v429 = v391
	goto L87
L95:
	;
	v422 = int32(8)
	goto L97
L96:
	;
	v422 = int32(10)
	goto L97
L97:
	;
	v425 = v401
	v429 = v422
	goto L87
L98:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126860, 0, 4))) = v713 | int32(448)
	goto L86
L99:
	;
	v460 = v449 + int32(1)
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(1)+v461)), 0, 1))))
	if v463&int32(8) != 0 {
		v449 = v460
		goto L99
	} else {
		goto L101
	}
L100:
	;
	switch v461 - int32(43) {
	case 0:
		v470 = v460
		goto L104
	default:
		goto L105
	case 2:
		goto L103
	}
L101:
	;
	goto L100
L102:
	;
	v475 = int32(-2147483647)
	v480 = v473
	goto L106
L103:
	;
	v473 = v460
	v474 = int32(0)
	goto L102
L104:
	;
	v473 = v470
	v474 = int32(1)
	goto L102
L105:
	;
	v470 = v460 - int32(1)
	goto L104
L106:
	;
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))))
	v488 = v480 + int32(1)
	if v486 == int32(48) {
		v480 = v488
		goto L106
	} else {
		goto L108
	}
L107:
	;
	if int32(37) <= v429 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	goto L107
L109:
	;
	v710 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4))) = v703
	goto L98
L110:
	;
	if v473 == v607 {
		goto L136
	} else {
		goto L137
	}
L111:
	;
	v494 = v442
	v497 = v486
	v498 = int32(0)
	goto L114
L112:
	;
	goto L113
L113:
	;
	v546 = v442
	v549 = v486
	v550 = int32(0)
	goto L125
L114:
	;
	v507 = (v497 - int32(48)) & int32(255)
	if base.Ui32(v507) <= base.Ui32(int32(9)) {
		v531 = v507
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v601 = v498
	v607 = v498 + v488 - int32(1)
	goto L110
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4))) = v531
	if base.Ui32(v429) <= base.Ui32(v531) {
		goto L122
	} else {
		goto L123
	}
L117:
	;
	if base.Ui32((v497-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v531 = v497&int32(255) - int32(55)
	goto L116
L119:
	;
	goto L120
L120:
	;
	if base.Ui32(int32(25)) < base.Ui32((v497-int32(97))&int32(255)) {
		v531 = int32(127)
		goto L116
	} else {
		goto L121
	}
L121:
	;
	v531 = (v497 - int32(61)) & int32(255)
	goto L116
L122:
	;
	goto L115
L123:
	;
	if base.Ui32(int32(19)) < base.Ui32(v498) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+v488)), 0, 1))))
	v494 = v494 + int32(4)
	v497 = v539
	v498 = v498 + int32(1)
	goto L114
L125:
	;
	v559 = (v549 - int32(48)) & int32(255)
	if base.Ui32(v559) < base.Ui32(int32(10)) {
		v583 = v559
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v601 = v550
	v607 = v550 + v488 - int32(1)
	goto L110
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4))) = v583
	if v429 <= v583 {
		goto L133
	} else {
		goto L134
	}
L128:
	;
	if base.Ui32(int32(26)) <= base.Ui32((v549-int32(65))&int32(255)) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	if base.Ui32(int32(25)) < base.Ui32((v549-int32(97))&int32(255)) {
		v583 = int32(127)
		goto L127
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v583 = v549&int32(255) - int32(55)
	goto L127
L132:
	;
	v583 = (v549 - int32(87)) & int32(255)
	goto L127
L133:
	;
	goto L126
L134:
	;
	if base.Ui32(int32(19)) < base.Ui32(v550) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550+v488)), 0, 1))))
	v546 = v546 + int32(4)
	v549 = v591
	v550 = v550 + int32(1)
	goto L125
L136:
	;
	v703 = int32(18)
	goto L109
L137:
	;
	goto L138
L138:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v601) {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	v703 = int32(68)
	goto L109
L140:
	;
	if v474 != 0 {
		goto L152
	} else {
		goto L153
	}
L141:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	if int32(0)-v659 < v656 {
		goto L139
	} else {
		goto L150
	}
L142:
	;
	v619 = int32(-1)
	v622 = v601<<(uint(int32(2))%32) + v442 - int32(4)
	v623 = v601
	v624 = int32(0)
	v627 = v475
	goto L145
L143:
	;
	goto L144
L144:
	;
	v645 = int32(0)
	if v601-int32(1) != 0 {
		v674 = v645
		goto L140
	} else {
		goto L149
	}
L145:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4)))
	if int32(0)-v630 < v627 {
		goto L139
	} else {
		goto L147
	}
L146:
	;
	v653 = v636
	v654 = v639
	v656 = v638
	goto L141
L147:
	;
	v636 = v619*v630 + v624
	v638 = base.I32_div_s(v630+v627, v429)
	v639 = v619 * v429
	v640 = int32(1)
	v641 = v623 - v640
	if v640 < v641 {
		v619 = v639
		v622 = v622 - int32(4)
		v623 = v641
		v624 = v636
		v627 = v638
		goto L145
	} else {
		goto L148
	}
L148:
	;
	goto L146
L149:
	;
	v653 = v645
	v654 = int32(-1)
	v656 = v475
	goto L141
L150:
	;
	v674 = v659*v654 + v653
	goto L140
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4))) = v686
	v703 = int32(0)
	goto L109
L152:
	;
	v675 = int32(68)
	if v674 == int32(-2147483648) {
		v703 = v675
		goto L109
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	if int32(0) <= v674 {
		v686 = v674
		goto L151
	} else {
		goto L157
	}
L155:
	;
	v679 = int32(0) - v674
	if int32(2147483647) < v679 {
		v703 = v675
		goto L109
	} else {
		goto L156
	}
L156:
	;
	v686 = v679
	goto L151
L157:
	;
	v703 = int32(68)
	goto L109
L158:
	;
	if v1113 != 0 {
		v1315 = int32(1)
		goto L5
	} else {
		goto L199
	}
L159:
	;
	v742 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18966732, 0, 1))) = uint8(v742)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966648, 0, 4))) = int32(0)
	v754 = m.G0
	v756 = v754 - int32(32)
	v758 = v756 + int32(16)
	v759 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 8))) = v759
	v762 = v756 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 8))) = v759
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 8, 8))) = v759
	v767 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966624, 0, 8))) = v767
	v771 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966632, 0, 8))) = v771
	v775 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966640, 0, 8))) = v775
	goto L162
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966676, 0, 4))) = int32(0)
	v788 = m.G0
	v790 = v788 - int32(32)
	v792 = v790 + int32(16)
	v793 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 8))) = v793
	v796 = v790 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 8))) = v793
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 8, 8))) = v793
	v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966652, 0, 8))) = v801
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966660, 0, 8))) = v805
	v809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v796)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966668, 0, 8))) = v809
	goto L166
L162:
	;
	goto L163
L163:
	;
	goto L160
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966728, 0, 4))) = int32(0)
	v824 = m.G0
	v826 = v824 - int32(48)
	v828 = v826 + int32(8)
	v829 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 8))) = v829
	v832 = v826 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 8))) = v829
	v836 = v826 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 8))) = v829
	v840 = v826 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 8))) = v829
	v844 = v826 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 8))) = v829
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 8))) = v829
	v849 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966680, 0, 8))) = v849
	v853 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966688, 0, 8))) = v853
	v857 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966696, 0, 8))) = v857
	v861 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966704, 0, 8))) = v861
	v865 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966712, 0, 8))) = v865
	v869 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966720, 0, 8))) = v869
	goto L168
L166:
	;
	goto L167
L167:
	;
	goto L164
L168:
	;
	v872 = F_my_thread_init(m)
	mBase = m.M
	v873 = m.ExcPending
	if v873 != 0 {
		goto L7
	} else {
		goto L169
	}
L169:
	;
	if v872 != 0 {
		v1113 = v742
		goto L158
	} else {
		goto L170
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966452, 0, 4))) = int32(0)
	v882 = m.G0
	v884 = v882 - int32(32)
	v886 = v884 + int32(16)
	v887 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 8))) = v887
	v890 = v884 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 8))) = v887
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 8, 8))) = v887
	v895 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966428, 0, 8))) = v895
	v899 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966436, 0, 8))) = v899
	v903 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966444, 0, 8))) = v903
	goto L173
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966480, 0, 4))) = int32(0)
	v916 = m.G0
	v918 = v916 - int32(32)
	v920 = v918 + int32(16)
	v921 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 8))) = v921
	v924 = v918 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 8))) = v921
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 8, 8))) = v921
	v929 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966456, 0, 8))) = v929
	v933 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966464, 0, 8))) = v933
	v937 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966472, 0, 8))) = v937
	goto L177
L173:
	;
	goto L174
L174:
	;
	goto L171
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966508, 0, 4))) = int32(0)
	v950 = m.G0
	v952 = v950 - int32(32)
	v954 = v952 + int32(16)
	v955 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 8))) = v955
	v958 = v952 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 0, 8))) = v955
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 8, 8))) = v955
	v963 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966484, 0, 8))) = v963
	v967 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966492, 0, 8))) = v967
	v971 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966500, 0, 8))) = v971
	goto L181
L177:
	;
	goto L178
L178:
	;
	goto L175
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966536, 0, 4))) = int32(0)
	v984 = m.G0
	v986 = v984 - int32(32)
	v988 = v986 + int32(16)
	v989 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 8))) = v989
	v992 = v986 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 8))) = v989
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 8, 8))) = v989
	v997 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966512, 0, 8))) = v997
	v1001 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966520, 0, 8))) = v1001
	v1005 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966528, 0, 8))) = v1005
	goto L185
L181:
	;
	goto L182
L182:
	;
	goto L179
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966564, 0, 4))) = int32(0)
	v1018 = m.G0
	v1020 = v1018 - int32(32)
	v1022 = v1020 + int32(16)
	v1023 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8))) = v1023
	v1026 = v1020 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 0, 8))) = v1023
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 8, 8))) = v1023
	v1031 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966540, 0, 8))) = v1031
	v1035 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966548, 0, 8))) = v1035
	v1039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966556, 0, 8))) = v1039
	goto L189
L185:
	;
	goto L186
L186:
	;
	goto L183
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966592, 0, 4))) = int32(0)
	v1052 = m.G0
	v1054 = v1052 - int32(32)
	v1056 = v1054 + int32(16)
	v1057 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 8))) = v1057
	v1060 = v1054 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 8))) = v1057
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 8, 8))) = v1057
	v1065 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966568, 0, 8))) = v1065
	v1069 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966576, 0, 8))) = v1069
	v1073 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966584, 0, 8))) = v1073
	goto L193
L189:
	;
	goto L190
L190:
	;
	goto L187
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966620, 0, 4))) = int32(0)
	v1086 = m.G0
	v1088 = v1086 - int32(32)
	v1090 = v1088 + int32(16)
	v1091 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 8))) = v1091
	v1094 = v1088 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 8))) = v1091
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 8, 8))) = v1091
	v1099 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966596, 0, 8))) = v1099
	v1103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966604, 0, 8))) = v1103
	v1107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18966612, 0, 8))) = v1107
	goto L197
L193:
	;
	goto L194
L194:
	;
	goto L191
L195:
	;
	v1113 = int32(0)
	goto L158
L197:
	;
	goto L198
L198:
	;
	goto L195
L199:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891756, 0, 4)))
	if v1115 == int32(0) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1284 = F_getenv(m, int32(8776951))
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L7
	} else {
		goto L253
	}
L201:
	;
	v1125 = v1115
	v1126 = v1115 - int32(1)
	goto L203
L202:
	;
	v1137 = v1126 - v1115 + int32(1) + v1115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891760, 0, 4))) = v1137
	v1139 = int32(8707877)
	goto L212
L203:
	;
	v1128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 0, 1))))
	if v1128 != int32(47) {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	v1125 = v1125 + int32(1)
	v1126 = v1134
	goto L203
L206:
	;
	if v1128 != 0 {
		v1134 = v1126
		goto L205
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v1134 = v1125
	goto L205
L209:
	;
	goto L202
L210:
	;
	if v1180-v1182 == int32(0) {
		goto L200
	} else {
		goto L225
	}
L212:
	;
	goto L213
L213:
	;
	v1146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1137)), 0, 1))))
	if v1146 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	v1182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1178)), 0, 1))))
	goto L210
L215:
	;
	v1178 = v1139
	v1180 = int32(0)
	goto L214
L216:
	;
	goto L217
L217:
	;
	v1154 = v1137 + int32(1)
	v1155 = v1139
	v1156 = int32(6)
	v1157 = v1146
	goto L219
L218:
	;
	v1178 = v1174
	v1180 = v1176
	goto L214
L219:
	;
	v1159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 0, 1))))
	if v1157 != v1159 {
		v1174 = v1155
		v1176 = v1157
		goto L218
	} else {
		goto L221
	}
L220:
	;
	v1174 = v1168
	v1176 = int32(0)
	goto L218
L221:
	;
	if v1159 == int32(0) {
		v1174 = v1155
		v1176 = v1157
		goto L218
	} else {
		goto L222
	}
L222:
	;
	if v1156 == int32(0) {
		v1174 = v1155
		v1176 = v1157
		goto L218
	} else {
		goto L223
	}
L223:
	;
	v1165 = int32(1)
	v1168 = v1155 + v1165
	v1169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 1))))
	if v1169 != 0 {
		v1154 = v1154 + v1165
		v1155 = v1168
		v1156 = v1156 - v1165
		v1157 = v1169
		goto L219
	} else {
		goto L224
	}
L224:
	;
	goto L220
L225:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891756, 0, 4)))
	v1197 = F_my_readlink(m, v23+int32(16), v1195, int32(0))
	mBase = m.M
	v1198 = m.ExcPending
	if v1198 != 0 {
		goto L7
	} else {
		goto L226
	}
L226:
	;
	if v1197 != 0 {
		goto L200
	} else {
		goto L227
	}
L227:
	;
	v1200 = v23 + int32(16)
	v1207 = v1200
	v1208 = v1200 - int32(1)
	goto L229
L228:
	;
	v1221 = v1208 - v1200 + int32(1) + (v23 + int32(16))
	v1222 = int32(8707877)
	goto L238
L229:
	;
	v1210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 0, 1))))
	if v1210 != int32(47) {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	v1207 = v1207 + int32(1)
	v1208 = v1216
	goto L229
L232:
	;
	if v1210 != 0 {
		v1216 = v1208
		goto L231
	} else {
		goto L235
	}
L233:
	;
	goto L234
L234:
	;
	v1216 = v1207
	goto L231
L235:
	;
	goto L228
L236:
	;
	if v1263-v1265 != 0 {
		goto L200
	} else {
		goto L251
	}
L238:
	;
	goto L239
L239:
	;
	v1229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 0, 1))))
	if v1229 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	v1265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1261)), 0, 1))))
	goto L236
L241:
	;
	v1261 = v1222
	v1263 = int32(0)
	goto L240
L242:
	;
	goto L243
L243:
	;
	v1237 = v1221 + int32(1)
	v1238 = v1222
	v1239 = int32(6)
	v1240 = v1229
	goto L245
L244:
	;
	v1261 = v1257
	v1263 = v1259
	goto L240
L245:
	;
	v1242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238)), 0, 1))))
	if v1240 != v1242 {
		v1257 = v1238
		v1259 = v1240
		goto L244
	} else {
		goto L247
	}
L246:
	;
	v1257 = v1251
	v1259 = int32(0)
	goto L244
L247:
	;
	if v1242 == int32(0) {
		v1257 = v1238
		v1259 = v1240
		goto L244
	} else {
		goto L248
	}
L248:
	;
	if v1239 == int32(0) {
		v1257 = v1238
		v1259 = v1240
		goto L244
	} else {
		goto L249
	}
L249:
	;
	v1248 = int32(1)
	v1251 = v1238 + v1248
	v1252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1237)), 0, 1))))
	if v1252 != 0 {
		v1237 = v1237 + v1248
		v1238 = v1251
		v1239 = v1239 - v1248
		v1240 = v1252
		goto L245
	} else {
		goto L250
	}
L250:
	;
	goto L246
L251:
	;
	v1273 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v23 + v1273
	F_my_error(m, int32(40), v1273, v23)
	mBase = m.M
	v1279 = m.ExcPending
	if v1279 != 0 {
		goto L7
	} else {
		goto L252
	}
L252:
	;
	goto L200
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891752, 0, 4))) = v1284
	if v1284 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v1288 = int32(18892288)
	v1292 = m.G0
	v1294 = v1292 - int32(528)
	m.G0 = v1294
	if v1288 == v1284 {
		goto L258
	} else {
		goto L259
	}
L255:
	;
	goto L256
L256:
	;
	v1315 = int32(0)
	goto L5
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891752, 0, 4))) = v1288
	goto L256
L258:
	;
	v1298 = F_strnmov(m, v1294, v1284, int32(512))
	mBase = m.M
	v1299 = v1294
	goto L260
L259:
	;
	v1299 = v1284
	goto L260
L260:
	;
	v1302 = F_dirname_part(m, v1288, v1299, v1294+int32(524))
	mBase = m.M
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1294)), 524, 4)))
	v1308 = F_strnmov(m, v1288+v1303, v1299+v1302, int32(512)-v1303)
	mBase = m.M
	m.G0 = v1294 + int32(528)
	goto L257
L261:
	;
	F_init_client_errs(m)
	mBase = m.M
	v1325 = m.ExcPending
	if v1325 != 0 {
		goto L7
	} else {
		goto L262
	}
L262:
	;
	v1326 = F_mysql_client_plugin_init(m)
	mBase = m.M
	v1327 = m.ExcPending
	if v1327 != 0 {
		goto L7
	} else {
		goto L263
	}
L263:
	;
	if v1326 != 0 {
		v1655 = v13
		goto L1
	} else {
		goto L264
	}
L264:
	;
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456936, 0, 4)))
	if v1329 != 0 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456940, 0, 4)))
	if v1566 == int32(0) {
		goto L332
	} else {
		goto L333
	}
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456936, 0, 4))) = int32(3306)
	v1333 = m.G0
	v1334 = int32(16)
	v1335 = v1333 - v1334
	m.G0 = v1335
	v1337 = m.G0
	v1339 = v1337 - v1334
	m.G0 = v1339
	v1342 = v1335 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 4, 4))) = int32(8951523)
	v1351 = F_strtoul(m, int32(8573890), v1339+int32(4), int32(10))
	mBase = m.M
	v1352 = m.ExcPending
	if v1352 != 0 {
		goto L7
	} else {
		goto L267
	}
L267:
	;
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 4, 4)))
	v1354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 0, 1))))
	if v1354 == int32(0) {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	v1474 = int32(16)
	m.G0 = v1339 + v1474
	m.G0 = v1335 + v1474
	if v1473 != 0 {
		goto L305
	} else {
		goto L306
	}
L269:
	;
	v1473 = int32(44)
	goto L268
L270:
	;
	goto L271
L271:
	;
	v1361 = int32(8540568)
	v1365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8540568, 0, 1))))
	v1366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8540568, 0, 1))))
	if v1366 == int32(0) {
		v1389 = v1365
		v1390 = v1366
		goto L273
	} else {
		goto L274
	}
L272:
	;
	if v1390-v1389 != 0 {
		goto L280
	} else {
		goto L281
	}
L273:
	;
	goto L272
L274:
	;
	if v1365 != v1366 {
		v1389 = v1365
		v1390 = v1366
		goto L273
	} else {
		goto L275
	}
L275:
	;
	v1371 = int32(8540569)
	v1374 = v1371
	v1375 = v1371
	goto L276
L276:
	;
	v1378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1375)), 0, 1))))
	v1379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 1))))
	if v1379 == int32(0) {
		v1389 = v1378
		v1390 = v1379
		goto L273
	} else {
		goto L278
	}
L277:
	;
	v1389 = v1378
	v1390 = v1379
	goto L273
L278:
	;
	v1382 = int32(1)
	if v1378 == v1379 {
		v1374 = v1374 + v1382
		v1375 = v1375 + v1382
		goto L276
	} else {
		goto L279
	}
L279:
	;
	goto L277
L280:
	;
	v1396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8540451, 0, 1))))
	v1397 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8540568, 0, 1))))
	if v1397 == int32(0) {
		v1420 = v1396
		v1421 = v1397
		goto L284
	} else {
		goto L285
	}
L281:
	;
	v1426 = int32(6)
	goto L282
L282:
	;
	v1427 = int32(0)
	v1429 = F___lookup_serv(m, v1339+int32(8), int32(8573890), v1426, v1427, v1427)
	mBase = m.M
	v1430 = m.ExcPending
	if v1430 != 0 {
		goto L7
	} else {
		goto L294
	}
L283:
	;
	if v1421-v1420 != 0 {
		goto L291
	} else {
		goto L292
	}
L284:
	;
	goto L283
L285:
	;
	if v1396 != v1397 {
		v1420 = v1396
		v1421 = v1397
		goto L284
	} else {
		goto L286
	}
L286:
	;
	v1405 = int32(8540569)
	v1406 = int32(8540452)
	goto L287
L287:
	;
	v1409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 0, 1))))
	v1410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 0, 1))))
	if v1410 == int32(0) {
		v1420 = v1409
		v1421 = v1410
		goto L284
	} else {
		goto L289
	}
L288:
	;
	v1420 = v1409
	v1421 = v1410
	goto L284
L289:
	;
	v1413 = int32(1)
	if v1409 == v1410 {
		v1405 = v1405 + v1413
		v1406 = v1406 + v1413
		goto L287
	} else {
		goto L290
	}
L290:
	;
	goto L288
L291:
	;
	v1473 = int32(28)
	goto L268
L292:
	;
	goto L293
L293:
	;
	v1426 = int32(17)
	goto L282
L294:
	;
	if v1429 < int32(0) {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	if base.Ui32(v1429+int32(11)) < base.Ui32(int32(2)) {
		goto L298
	} else {
		goto L299
	}
L296:
	;
	goto L297
L297:
	;
	v1441 = int32(8573890)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456876, 0, 4))) = v1441
	v1444 = int32(27456892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456880, 0, 4))) = v1444
	v1446 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456896, 0, 4))) = v1446
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456892, 0, 4))) = v1441
	v1454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 8, 2))))
	v1455 = int32(8)
	goto L301
L298:
	;
	v1439 = int32(48)
	goto L300
L299:
	;
	v1439 = int32(44)
	goto L300
L300:
	;
	v1473 = v1439
	goto L268
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456884, 0, 4))) = (v1454<<(uint(v1455)%32) | int32(base.Ui32(v1454)>>(uint(v1455)%32))) & int32(65535)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 4))) = int32(27456876)
	v1468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1339)), 10, 1))))
	if v1468 == int32(6) {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	v1471 = int32(8540568)
	goto L304
L303:
	;
	v1471 = int32(8540451)
	goto L304
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456888, 0, 4))) = v1471
	v1473 = v1446
	goto L268
L305:
	;
	v1482 = int32(0)
	goto L307
L306:
	;
	v1482 = int32(27456876)
	goto L307
L307:
	;
	if v1482 != 0 {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	v1484 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 8, 2))))
	v1485 = int32(8)
	goto L311
L309:
	;
	goto L310
L310:
	;
	v1494 = F_getenv(m, int32(8724439))
	mBase = m.M
	v1495 = m.ExcPending
	if v1495 != 0 {
		goto L7
	} else {
		goto L312
	}
L311:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456936, 0, 4))) = (v1484<<(uint(v1485)%32) | int32(base.Ui32(v1484)>>(uint(v1485)%32))) & int32(65535)
	goto L310
L312:
	;
	if v1494 == int32(0) {
		goto L265
	} else {
		goto L313
	}
L313:
	;
	v1503 = v1494
	goto L315
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456936, 0, 4))) = v1559
	goto L265
L315:
	;
	v1508 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1503)), 0, 1))))
	v1512 = v1503 + int32(1)
	v1514 = v1508 & int32(255)
	if v1514 == int32(32) {
		v1503 = v1512
		goto L315
	} else {
		goto L317
	}
L316:
	;
	v1519 = int32(1)
	switch v1514 - int32(43) {
	case 0:
		v1525 = v1519
		goto L320
	default:
		goto L322
	case 2:
		goto L321
	}
L317:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v1508-int32(14)) {
		v1503 = v1512
		goto L315
	} else {
		goto L318
	}
L318:
	;
	goto L316
L319:
	;
	v1530 = int32(0)
	v1532 = v1528 - int32(48)
	if base.Ui32(v1532) <= base.Ui32(int32(9)) {
		goto L323
	} else {
		goto L324
	}
L320:
	;
	v1526 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1512)), 0, 1))))
	v1527 = v1512
	v1528 = v1526
	v1529 = v1525
	goto L319
L321:
	;
	v1525 = int32(0)
	goto L320
L322:
	;
	v1527 = v1512 - int32(1)
	v1528 = v1508
	v1529 = v1519
	goto L319
L323:
	;
	v1537 = v1527 + int32(1)
	v1538 = v1532
	v1539 = v1530
	goto L326
L324:
	;
	v1554 = v1530
	goto L325
L325:
	;
	if v1529 != 0 {
		goto L329
	} else {
		goto L330
	}
L326:
	;
	v1542 = int32(10)
	v1544 = v1539*v1542 - v1538
	v1545 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1537)), 0, 1))))
	v1549 = v1545 - int32(48)
	if base.Ui32(v1549) < base.Ui32(v1542) {
		v1537 = v1537 + int32(1)
		v1538 = v1549
		v1539 = v1544
		goto L326
	} else {
		goto L328
	}
L327:
	;
	v1554 = v1544
	goto L325
L328:
	;
	goto L327
L329:
	;
	v1559 = int32(0) - v1554
	goto L331
L330:
	;
	v1559 = v1554
	goto L331
L331:
	;
	goto L314
L332:
	;
	v1569 = int32(27456940)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456940, 0, 4))) = int32(8580552)
	v1574 = F_getenv(m, int32(8724411))
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L7
	} else {
		goto L335
	}
L333:
	;
	goto L334
L334:
	;
	v1580 = m.G0
	v1582 = v1580 - int32(48)
	m.G0 = v1582
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 20, 8))) = int64(268435456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 8, 4))) = int32(9)
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771364, 0, 4)))
	if v1595 == int32(0) {
		goto L339
	} else {
		goto L340
	}
L335:
	;
	if v1574 != 0 {
		goto L336
	} else {
		goto L337
	}
L336:
	;
	v1577 = v1574
	goto L338
L337:
	;
	v1577 = int32(8580552)
	goto L338
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456940, 0, 4))) = v1577
	goto L334
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771364, 0, 4))) = int32(8)
	goto L341
L340:
	;
	goto L341
L341:
	;
	v1603 = m.G0
	v1605 = v1603 - int32(16)
	m.G0 = v1605
	goto L345
L342:
	;
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1582)), 28, 4)))
	m.G0 = v1582 + int32(48)
	v1642 = int32(0)
	if l0 < v1642 {
		v1655 = v1642
		goto L1
	} else {
		goto L350
	}
L343:
	;
	m.G0 = v1605 + int32(16)
	goto L342
L345:
	;
	goto L346
L346:
	;
	goto L347
L347:
	;
	v1624 = F___libc_sigaction(m, int32(13), v1582+int32(8), v1582+int32(28))
	mBase = m.M
	goto L343
L350:
	;
	v1645 = F_init_embedded_server(m, l0, l1)
	mBase = m.M
	v1646 = m.ExcPending
	if v1646 != 0 {
		goto L7
	} else {
		goto L351
	}
L351:
	;
	return v1645
L352:
	;
	v1655 = v1648
	goto L1
}
func F_mysql_store_result(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90, v90__h uint64
	_, _ = v90, v90__h
	var v93 int32
	_ = v93
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103, v103__h uint64
	_, _ = v103, v103__h
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
	if v7 == int32(0) {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
		if v12 != int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548440, 0, 4)))
			v23 = F___stpcpy(m, l0+int32(95), v22)
			mBase = m.M
			v26 = F___stpcpy(m, l0+int32(607), v18)
			mBase = m.M
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(0)
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457484, 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
			v39 = F_my_malloc(m, v33<<(uint(int32(2))%32)+int32(96), int32(48))
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return int32(0)
			} else {
				if v39 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2008)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548416, 0, 4)))
					v53 = F___stpcpy(m, l0+int32(95), v52)
					mBase = m.M
					v56 = F___stpcpy(m, l0+int32(607), v48)
					mBase = m.M
					return int32(0)
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
					v60 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 84, 1))) = uint8(v60)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4))) = v59
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4))) = v39 + int32(96)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 8, 4)))
					v70 = m.T0[v69].(func(*base.Module, int32, int32, int32) int32)(m, l0, v66, v67)
					mBase = m.M
					v71 = m.ExcPending
					if v71 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4))) = v70
						if v70 == int32(0) {
							F_my_free(m, v39)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 48, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8))) = v79
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v79
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4))) = v83
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))) = v85
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 72, 4))) = v87
							v93 = int32(660)
							base.Simd_p_fx802(m, l0, v39)
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = v97
							v99 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 4))) = v99
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v99
							v103, v103__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, v93, v103, v103__h)
							return v39
						}
					}
				}
			}
		}
	}
}
