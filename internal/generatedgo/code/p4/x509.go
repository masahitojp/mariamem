package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetX509Error(m *base.Module, l0 int32) int32 {
	var v31 int32
	_ = v31
	if l0 <= int32(-239) {
		switch l0 + int32(362) {
		case 0:
			return int32(3)
		case 1:
			return int32(23)
		default:
			if l0 == int32(-275) {
				return int32(18)
			} else {
				v31 = l0
				return v31
			}
		}
	} else {
		switch l0 + int32(238) {
		case 0, 1:
			return int32(25)
		case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 51, 52, 53, 54, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 84, 85:
			v31 = l0
			return v31
		case 50:
			return int32(20)
		case 59:
			return int32(12)
		case 81, 82, 83, 86:
			return int32(7)
		case 87:
			return int32(10)
		case 88:
			v31 = int32(9)
			return v31
		default:
			if base.Ui32(int32(2)) <= base.Ui32(l0) {
				v31 = l0
				return v31
			} else {
				return int32(0)
			}
		}
	}
}
func F_X509StoreGetIssuerEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	v4 = int32(0)
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	if l1 == int32(0) {
		v183 = v4
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v183
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v16 <= int32(0) {
		v183 = v4
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v24 = v4
	goto L7
L7:
	;
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v183 = int32(0)
	goto L4
L9:
	;
	v32 = v24
	v33 = l1
	goto L12
L10:
	;
	v52 = int32(0)
	v53 = l1
	goto L11
L11:
	;
	if v53 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	v39 = v32 - int32(1)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 4)))
	if v40 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v52 = base.B2i32(v39 != int32(0))
	v53 = v40
	goto L11
L14:
	;
	goto L13
L15:
	;
	if base.Ui32(int32(1)) < base.Ui32(v32) {
		v32 = v39
		v33 = v40
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v177 = v24 + int32(1)
	if v177 != v16 {
		v24 = v177
		goto L7
	} else {
		goto L57
	}
L18:
	;
	if v52 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v60 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 760, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2052, 4)))
	if v63 != v64 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 752, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2044, 4)))
	v68 = int32(0)
	if v63 == v68 {
		v92 = v68
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v92 != 0 {
		goto L17
	} else {
		goto L31
	}
L23:
	;
	goto L22
L24:
	;
	v73 = v66
	v74 = v67
	v75 = v63
	goto L25
L25:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v79 == v80 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v92 = v79 - v80
	goto L23
L27:
	;
	v82 = int32(1)
	v87 = v75 - v82
	if v87 != 0 {
		v73 = v73 + v82
		v74 = v74 + v82
		v75 = v87
		goto L25
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v92 = v68
	goto L23
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	if v95 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v133 = int32(0)
	if v24 != 0 {
		goto L46
	} else {
		goto L47
	}
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 176, 4)))
	if v98 == int32(0) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 328, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 336, 4)))
	if v101 != v102 {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	v104 = int32(0)
	if v101 == v104 {
		v128 = v104
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v128 != 0 {
		goto L17
	} else {
		goto L45
	}
L37:
	;
	goto L36
L38:
	;
	v109 = v95
	v110 = v98
	v111 = v101
	goto L39
L39:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	if v115 == v116 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v128 = v115 - v116
	goto L37
L41:
	;
	v118 = int32(1)
	v123 = v111 - v118
	if v123 != 0 {
		v109 = v109 + v118
		v110 = v110 + v118
		v111 = v123
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	v128 = v104
	goto L37
L45:
	;
	goto L32
L46:
	;
	v135 = l1
	v139 = v24
	goto L49
L47:
	;
	v156 = l1
	v164 = int32(0)
	goto L48
L48:
	;
	if v156 == int32(0) {
		v168 = v133
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v144 = v139 - int32(1)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 4)))
	if v145 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v156 = v145
	v164 = base.B2i32(v144 != int32(0))
	goto L48
L51:
	;
	goto L50
L52:
	;
	if base.Ui32(int32(1)) < base.Ui32(v139) {
		v135 = v145
		v139 = v144
		goto L49
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v168
	return int32(1)
L55:
	;
	if v164 != 0 {
		v168 = v133
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	v168 = v167
	goto L54
L57:
	;
	goto L8
}
