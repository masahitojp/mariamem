package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL25create_dir_path_if_neededPKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	v5 = m.G0
	v7 = v5 - int32(656)
	m.G0 = v7
	goto L3
L1:
	;
	v41 = v7
	v42 = v7 - int32(1)
	goto L13
L2:
	;
	goto L1
L3:
	;
	v11 = v7
	v12 = l0
	v13 = int32(511)
	goto L6
L5:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v29)
	v31 = v20
	goto L2
L6:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v15)
	if v15 == int32(0) {
		v31 = v11
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v19 = int32(1)
	v20 = v11 + v19
	v24 = v13 - v19
	if v24 != 0 {
		v11 = v20
		v12 = v12 + v19
		v13 = v24
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	m.G0 = v7 + int32(656)
	return v139
L11:
	;
	v127 = F_my_mkdir(m, l0, int32(16))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L34
	} else {
		goto L52
	}
L12:
	;
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v44 != int32(47) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v41 = v41 + int32(1)
	v42 = v50
	goto L13
L16:
	;
	if v44 != 0 {
		v50 = v42
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v50 = v41
	goto L15
L19:
	;
	v49 = v42 - v7 + int32(1)
	goto L12
L20:
	;
	v53 = v7 + v49
	if v31 == v53 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v118 = int32(0)
	v122 = F_my_stat(m, l0, v7+int32(512), v118)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L34
	} else {
		goto L49
	}
L23:
	;
	v55 = int32(1)
	v57 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-v55)), 0, 1))) = uint8(v57)
	v65 = v7
	v66 = v7 - v55
	goto L27
L24:
	;
	v77 = v49
	goto L25
L25:
	;
	v78 = int32(0)
	v82 = F_my_stat(m, l0, v7+int32(512), v78)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	v77 = v66 - v7 + int32(1)
	goto L25
L27:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v68 != int32(47) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v65 = v65 + int32(1)
	v66 = v74
	goto L27
L30:
	;
	if v68 != 0 {
		v74 = v66
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v74 = v65
	goto L29
L33:
	;
	goto L26
L34:
	;
	return int32(0)
L35:
	;
	if v82 != 0 {
		v139 = v78
		goto L10
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32(v77) < base.Ui32(int32(2)) {
		v124 = v78
		goto L11
	} else {
		goto L37
	}
L37:
	;
	if v77 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v113 = F__ZL25create_dir_path_if_neededPKc(m, v7)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L34
	} else {
		goto L47
	}
L39:
	;
	goto L38
L40:
	;
	v89 = v7
	v90 = l0
	v91 = v77
	goto L43
L41:
	;
	v103 = v7
	goto L42
L42:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v107)
	goto L39
L43:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v93)
	if v93 == int32(0) {
		goto L39
	} else {
		goto L45
	}
L44:
	;
	v103 = v98
	goto L42
L45:
	;
	v97 = int32(1)
	v98 = v89 + v97
	v102 = v91 - v97
	if v102 != 0 {
		v89 = v98
		v90 = v90 + v97
		v91 = v102
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L44
L47:
	;
	if v113 == int32(0) {
		v124 = v78
		goto L11
	} else {
		goto L48
	}
L48:
	;
	v139 = int32(1)
	goto L10
L49:
	;
	if v122 != 0 {
		v139 = v118
		goto L10
	} else {
		goto L50
	}
L50:
	;
	v124 = v118
	goto L11
L51:
	;
	v139 = v124
	goto L10
L52:
	;
	if v127 == int32(0) {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v131 = m.G1
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(368))), 0, 4)))
	goto L54
L54:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v135 == int32(20) {
		goto L51
	} else {
		goto L55
	}
L55:
	;
	v139 = int32(1)
	goto L10
}
func F__ZL25create_json_schema_one_ofP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(56))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4))) = int32(0)
			v18 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v18)
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = int32(18584248)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16748976)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = v6 + int32(36)
		} else {
		}
		return v6
	}
}
