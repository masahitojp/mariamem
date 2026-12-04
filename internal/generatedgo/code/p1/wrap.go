package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wrap_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v219 int32
	_ = v219
	var v230 int32
	_ = v230
	var v231 int64
	_ = v231
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v245 int32
	_ = v245
	var v247 int64
	_ = v247
	var v251 int32
	_ = v251
	var v253 int64
	_ = v253
	var v268 int32
	_ = v268
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l1&int32(4096) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = l2 + int32(4)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v22 = v20
	goto L3
L2:
	;
	v22 = int32(0)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v22
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	v31 = m.G1
	v33 = v31 + int32(328)
	v36 = F___wasilibc_find_relpath_alloc(m, l0, v26+int32(12), v33, v31+int32(332))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v26 + int32(16)
	v51 = int32(0)
	v52 = m.G0
	v54 = v52 - int32(784)
	m.G0 = v54
	v56 = m.G1
	if v47 < v51 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	return int32(0)
L6:
	;
	if v36 == int32(-1) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v42 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(44)
	v47 = int32(-1)
	goto L4
L8:
	;
	goto L9
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v46 = F___wasilibc_nocwd_openat_nomode(m, v36, v45, l1)
	mBase = m.M
	v47 = v46
	goto L4
L10:
	;
	m.G0 = v54 + int32(784)
	m.G0 = v13 + int32(16)
	return v47
L11:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v60 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(344))), 0, 4)))
	if v65 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v66 = m.G1
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v68 != int32(47) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v67
	goto L10
L15:
	;
	v74 = F_getcwd(m, v54+int32(16), int32(384))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L18
	}
L16:
	;
	v92 = l0
	goto L17
L17:
	;
	v93 = int32(8826929)
	goto L24
L18:
	;
	if v74 == int32(0) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v54 + int32(16)
	v86 = F_snprintf(m, v54+int32(400), int32(384), int32(8506006), v54)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	if int32(384) <= v86 {
		goto L14
	} else {
		goto L21
	}
L21:
	;
	v92 = v54 + int32(400)
	goto L17
L22:
	;
	if v134-v136 != 0 {
		goto L14
	} else {
		goto L37
	}
L24:
	;
	goto L25
L25:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v100 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	goto L22
L27:
	;
	v132 = v93
	v134 = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v108 = v92 + int32(1)
	v109 = v93
	v110 = int32(8)
	v111 = v100
	goto L31
L30:
	;
	v132 = v128
	v134 = v130
	goto L26
L31:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v111 != v113 {
		v128 = v109
		v130 = v111
		goto L30
	} else {
		goto L33
	}
L32:
	;
	v128 = v122
	v130 = int32(0)
	goto L30
L33:
	;
	if v113 == int32(0) {
		v128 = v109
		v130 = v111
		goto L30
	} else {
		goto L34
	}
L34:
	;
	if v110 == int32(0) {
		v128 = v109
		v130 = v111
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v119 = int32(1)
	v122 = v109 + v119
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	if v123 != 0 {
		v108 = v108 + v119
		v109 = v122
		v110 = v110 - v119
		v111 = v123
		goto L31
	} else {
		goto L36
	}
L36:
	;
	goto L32
L37:
	;
	v145 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(v47) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v268 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	goto L14
L39:
	;
	v251 = int32(18831488)
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18831488, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18831488, 0, 8))) = v253 + int64(1)
	goto L38
L40:
	;
	v148 = F_strlen(m, v92)
	mBase = m.M
	if base.Ui32(int32(383)) < base.Ui32(v148) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18831536, 0, 4)))
	if v152 <= int32(0) {
		v203 = v51
		goto L42
	} else {
		goto L43
	}
L42:
	;
	if v203 != v152 {
		goto L58
	} else {
		goto L59
	}
L43:
	;
	v157 = v51
	v160 = int32(18831552)
	goto L44
L44:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
	if v169 == int32(0) {
		v192 = v168
		v193 = v169
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v203 = v152
	goto L42
L46:
	;
	if v193-v192 == int32(0) {
		v203 = v157
		goto L42
	} else {
		goto L54
	}
L47:
	;
	goto L46
L48:
	;
	if v168 != v169 {
		v192 = v168
		v193 = v169
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v173 = int32(1)
	v177 = v92 + v173
	v178 = v160 + v173
	goto L50
L50:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	if v182 == int32(0) {
		v192 = v181
		v193 = v182
		goto L47
	} else {
		goto L52
	}
L51:
	;
	v192 = v181
	v193 = v182
	goto L47
L52:
	;
	v185 = int32(1)
	if v181 == v182 {
		v177 = v177 + v185
		v178 = v178 + v185
		goto L50
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	v200 = v157 + int32(1)
	if v152 != v200 {
		v157 = v200
		v160 = v160 + int32(440)
		goto L44
	} else {
		goto L55
	}
L55:
	;
	goto L45
L56:
	;
	v245 = int32(18831488)
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18831488, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18831488, 0, 8))) = v247 + int64(1)
	goto L38
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47<<(uint(int32(2))%32))), 18873792, 4))) = v203
	v230 = v203 * int32(440)
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 18831976, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 18831976, 8))) = v231 + int64(1)
	if l1&int32(32768) == int32(0) {
		goto L38
	} else {
		goto L63
	}
L58:
	;
	if base.Ui32(int32(95)) < base.Ui32(v203) {
		goto L56
	} else {
		goto L62
	}
L59:
	;
	if base.Ui32(int32(95)) < base.Ui32(v203) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v219 = F___stpcpy(m, v152*int32(440)+int32(18831552), v92)
	mBase = m.M
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18831536, 0, 4))) = v152 + int32(1)
	goto L57
L62:
	;
	goto L57
L63:
	;
	v240 = v230 + int32(18831552)
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 432, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 432, 8))) = v241 + int64(1)
	goto L38
}
