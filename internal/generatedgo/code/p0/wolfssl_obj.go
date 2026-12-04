package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v2
	if l0 == v2 {
		v32 = v2
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v15 == int32(0) {
			v32 = v2
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			v24 = F_GetASNHeader_ex(m, v15, int32(6), v7+int32(12), v7+int32(8), v22)
			mBase = m.M
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			if v24&(v24>>(uint(int32(31))%32)) != 0 {
				v30 = int32(0)
			} else {
				v30 = v29
			}
			v32 = v30
		}
	}
	m.G0 = v7 + int32(16)
	return v32
}
func F_wolfSSL_OBJ_txt2nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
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
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	v2 = int32(0)
	if l0 == v2 {
		v137 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v137
L2:
	;
	v9 = F_strlen(m, l0)
	mBase = m.M
	v11 = int32(-2180)
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(18531584))), 0, 4)))
	v18 = F_strlen(m, v17)
	mBase = m.M
	if v18 == v9 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(18531572))), 0, 4)))
	v137 = v132
	goto L1
L5:
	;
	goto L4
L6:
	;
	if v9 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(18531588))), 0, 4)))
	v74 = F_strlen(m, v73)
	mBase = m.M
	if v74 == v9 {
		goto L25
	} else {
		goto L26
	}
L9:
	;
	if v68 == int32(0) {
		goto L5
	} else {
		goto L24
	}
L10:
	;
	v68 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v25 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 1))))
	v68 = v59 - v61
	goto L9
L14:
	;
	v57 = l0
	v59 = int32(0)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v29 = int32(1)
	v33 = v17 + v29
	v34 = l0
	v35 = v9 - v29
	v36 = v25
	goto L18
L17:
	;
	v57 = v53
	v59 = v55
	goto L13
L18:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v36 != v38 {
		v53 = v34
		v55 = v36
		goto L17
	} else {
		goto L20
	}
L19:
	;
	v53 = v47
	v55 = int32(0)
	goto L17
L20:
	;
	if v38 == int32(0) {
		v53 = v34
		v55 = v36
		goto L17
	} else {
		goto L21
	}
L21:
	;
	if v35 == int32(0) {
		v53 = v34
		v55 = v36
		goto L17
	} else {
		goto L22
	}
L22:
	;
	v44 = int32(1)
	v47 = v34 + v44
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v48 != 0 {
		v33 = v33 + v44
		v34 = v47
		v35 = v35 - v44
		v36 = v48
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	goto L8
L25:
	;
	if v9 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	goto L27
L27:
	;
	v128 = v11 + int32(20)
	if v128 != 0 {
		v11 = v128
		goto L3
	} else {
		goto L44
	}
L28:
	;
	if v124 == int32(0) {
		goto L5
	} else {
		goto L43
	}
L29:
	;
	v124 = int32(0)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	if v81 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v124 = v115 - v117
	goto L28
L33:
	;
	v113 = l0
	v115 = int32(0)
	goto L32
L34:
	;
	goto L35
L35:
	;
	v85 = int32(1)
	v89 = v73 + v85
	v90 = l0
	v91 = v9 - v85
	v92 = v81
	goto L37
L36:
	;
	v113 = v109
	v115 = v111
	goto L32
L37:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if v92 != v94 {
		v109 = v90
		v111 = v92
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v109 = v103
	v111 = int32(0)
	goto L36
L39:
	;
	if v94 == int32(0) {
		v109 = v90
		v111 = v92
		goto L36
	} else {
		goto L40
	}
L40:
	;
	if v91 == int32(0) {
		v109 = v90
		v111 = v92
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v100 = int32(1)
	v103 = v90 + v100
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v104 != 0 {
		v89 = v89 + v100
		v90 = v103
		v91 = v91 - v100
		v92 = v104
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L38
L43:
	;
	goto L27
L44:
	;
	v137 = v2
	goto L1
}
