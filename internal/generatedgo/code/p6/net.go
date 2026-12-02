package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_net_write_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	v2 = l1
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 1))) = uint8(v2)
	v17 = l3 + l5 + int32(1)
	if base.Ui32(v17) < base.Ui32(int32(16777215)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v147
L2:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v98 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v98)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 2))) = uint16(v90)
	v105 = int32(base.Ui32(v90) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v105)
	v109 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v12+int32(10), v96)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L6
	} else {
		goto L25
	}
L3:
	;
	v90 = v17
	v92 = l3
	v93 = l4
	v94 = l5
	v96 = int32(5)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v21 = int32(1)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v22 + v21
	v26 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v26)
	v28 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 2))) = uint16(v28)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v22)
	v34 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v12+int32(10), int32(5))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v34 != 0 {
		v147 = v21
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v38 = F__ZL14net_write_buffP6st_netPKhm(m, l0, l2, l3)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v38 != 0 {
		v147 = v21
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v41 = int32(16777214) - l3
	v42 = F__ZL14net_write_buffP6st_netPKhm(m, l0, l4, v41)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v42 != 0 {
		v147 = v21
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v44 = v41 + l4
	v45 = int32(16777215)
	v46 = v17 - v45
	if base.Ui32(v46) < base.Ui32(v45) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v90 = v46
	v92 = int32(0)
	v93 = v44
	v94 = v46
	v96 = int32(4)
	goto L2
L14:
	;
	goto L15
L15:
	;
	v55 = v44
	v56 = v46
	goto L16
L16:
	;
	v60 = int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v61 + v60
	v65 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v65)
	v67 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10, 2))) = uint16(v67)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 13, 1))) = uint8(v61)
	v73 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v12+int32(10), int32(4))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L18
	}
L17:
	;
	v90 = v86
	v92 = int32(0)
	v93 = v82
	v94 = v86
	v96 = int32(4)
	goto L2
L18:
	;
	if v73 != 0 {
		v147 = v60
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v76 = F__ZL14net_write_buffP6st_netPKhm(m, l0, l2, int32(0))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	if v76 != 0 {
		v147 = v60
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v79 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v55, int32(16777215))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L22
	}
L22:
	;
	if v79 != 0 {
		v147 = v60
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v81 = int32(16777215)
	v82 = v55 + v81
	v86 = v56 - v81
	if base.Ui32(int32(16777214)) < base.Ui32(v86) {
		v55 = v82
		v56 = v86
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	if v109 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v147 = int32(1)
	goto L1
L27:
	;
	goto L28
L28:
	;
	if v92 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v120 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v93, v94)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L6
	} else {
		goto L33
	}
L30:
	;
	v114 = F__ZL14net_write_buffP6st_netPKhm(m, l0, l2, v92)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	if v114 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v147 = int32(1)
	goto L1
L33:
	;
	if v120 != 0 {
		v147 = int32(1)
		goto L1
	} else {
		goto L34
	}
L34:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v122 == v123 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v134 = int32(0)
	goto L37
L36:
	;
	v127 = F_net_real_write(m, l0, v122, v123-v122)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L6
	} else {
		goto L38
	}
L37:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	if v135 == int32(0) {
		v147 = v134
		goto L1
	} else {
		goto L39
	}
L38:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v129
	v134 = base.B2i32(v127 != int32(0))
	goto L37
L39:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v138
	v147 = v134
	goto L1
}
