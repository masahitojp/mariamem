package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN15Gis_line_string13init_from_wktEP15Gis_read_streamP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 float64
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 float64
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v15 = int32(1)
	v16 = int32(4)
	v17 = l2 + v16
	v20 = F__ZN13Binary_string7reserveEmm(m, v17, v16, int32(512))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v127
L2:
	;
	return int32(0)
L3:
	;
	if v20 != 0 {
		v127 = v15
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v24 + int32(4)
	v30 = F__ZN15Gis_read_stream15get_next_numberEPd(m, l1, v12+int32(8))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v30 != 0 {
		v127 = v15
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v36 = int32(0)
	goto L7
L7:
	;
	v41 = F__ZN15Gis_read_stream15get_next_numberEPd(m, l1, v12)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L2
	} else {
		goto L9
	}
L8:
	;
	if v99 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L9:
	;
	if v41 != 0 {
		v127 = v15
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v45 = F__ZN13Binary_string7reserveEmm(m, v17, int32(16), int32(512))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	if v45 != 0 {
		v127 = v15
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v50 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v48)), 0, 8))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v53 = int32(8)
	v54 = v52 + v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v58 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v54)), 0, 8))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v60 + v53
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v65) <= base.Ui32(v64) {
		v89 = v64
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v99 = v36 + int32(1)
	if base.Ui32(v65) <= base.Ui32(v89) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v67 = v64
	goto L15
L15:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v78)), 1, 1))))
	if v80&int32(8) == int32(0) {
		v89 = v67
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v89 = v86
	goto L13
L17:
	;
	v86 = v67 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v86
	if v86 != v65 {
		v67 = v86
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	goto L8
L20:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v101 != int32(44) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v89 + int32(1)
	v109 = F__ZN15Gis_read_stream15get_next_numberEPd(m, l1, v12+int32(8))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	if v109 == int32(0) {
		v36 = v99
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v127 = v15
	goto L1
L24:
	;
	F__ZN15Gis_read_stream13set_error_msgEPKc(m, l1, int32(8767753))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L2
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v14)), 0, 4))) = v99
	v127 = int32(0)
	goto L1
L27:
	;
	v127 = v15
	goto L1
}
func F__ZN15Gis_multi_point14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v120 int32
	_ = v120
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v9 != int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v120 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v120
	return v120
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v13 = int32(1)
	v14 = int32(4)
	v15 = l3 + v14
	v18 = F__ZN13Binary_string7reserveEmm(m, v15, v14, int32(512))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v103
L4:
	;
	return int32(0)
L5:
	;
	if v18 != 0 {
		v103 = v13
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v22 + int32(4)
	v26 = F_json_scan_next(m, l1)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v12)), 0, 4))) = v77
	v103 = int32(0)
	goto L3
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(5)
	return int32(1)
L9:
	;
	if v26 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v34 = int32(0)
	goto L13
L11:
	;
	goto L12
L12:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v83 != 0 {
		v103 = v13
		goto L3
	} else {
		goto L31
	}
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v80 != 0 {
		v103 = int32(1)
		goto L3
	} else {
		goto L29
	}
L15:
	;
	goto L14
L16:
	;
	if v38 != int32(5) {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v41 = int32(1)
	v42 = F_json_read_value(m, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v77 = v34
	goto L15
L20:
	;
	if v42 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v44 != int32(2) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v49 = F__ZN13Binary_string7reserveEmm(m, v15, int32(5), int32(512))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	if v49 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v52 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v51 + v52
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v55)), 0, 1))) = uint8(v52)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v60)), 0, 4))) = v52
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v64 + int32(4)
	v68 = F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String(m, l3, l1, l2, l3)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v68 != 0 {
		v103 = v41
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v71 = v34 + int32(1)
	v72 = F_json_scan_next(m, l1)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v72 == int32(0) {
		v34 = v71
		goto L13
	} else {
		goto L28
	}
L28:
	;
	v77 = v71
	goto L15
L29:
	;
	if v77 != 0 {
		goto L7
	} else {
		goto L30
	}
L30:
	;
	v94 = l1 + int32(16)
	goto L8
L31:
	;
	v94 = l1 + int32(16)
	goto L8
}
