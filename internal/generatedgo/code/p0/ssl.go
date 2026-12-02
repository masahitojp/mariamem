package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_sslRefineSuites(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v32 = int32(0)
	v42 = m.G0
	v44 = v42 - int32(304)
	m.G0 = v44
	base.MemoryFill(m, v44, v32, int32(300))
	if int32(base.Ui32(v27)>>(uint(int32(19))%32))&int32(1) != 0 {
		goto L13
	} else {
		goto L14
	}
L3:
	;
	v7 = F_wolfSSL_Malloc(m, int32(350))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v7
	if v7 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	base.MemoryFill(m, v7, int32(0), int32(350))
	goto L2
L8:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4)))
	if v15 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	base.MemoryCopy(m, v7, v15, int32(350))
	goto L2
L10:
	;
	goto L1
L11:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))) = uint16(v247)
	base.MemoryCopy(m, v26+int32(4), v44, int32(300))
	m.G0 = v44 + int32(304)
	goto L10
L12:
	;
	v225 = int32(0)
	goto L51
L13:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v49 == int32(0) {
		v247 = v32
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	if v127 == int32(0) {
		v247 = v32
		goto L11
	} else {
		goto L31
	}
L16:
	;
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 2))))
	if v52 == int32(0) {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v55 = int32(4)
	v64 = v32
	v67 = v32
	goto L18
L18:
	;
	v73 = v67 + (l1 + v55)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v80 = int32(0)
	goto L21
L19:
	;
	v247 = v121
	goto L11
L20:
	;
	v125 = (v67 + int32(2)) & int32(65535)
	if base.Ui32(v125) < base.Ui32(v49) {
		v64 = v121
		v67 = v125
		goto L18
	} else {
		goto L30
	}
L21:
	;
	v90 = v26 + v55 + v80
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if v74 == v91 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v102 = int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v64&v102)), 0, 1))) = uint8(v74)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+(v64+int32(1))&v102)), 0, 1))) = uint8(v93)
	v112 = int32(300)
	v114 = v64 + int32(2)
	if v114&v102 == v112 {
		v247 = v112
		goto L11
	} else {
		goto L29
	}
L23:
	;
	goto L22
L24:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1, 1))))
	if v93 == v94 {
		goto L23
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v100 = (v80 + int32(2)) & int32(65535)
	if base.Ui32(v100) < base.Ui32(v52) {
		v80 = v100
		goto L21
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v121 = v64
	goto L20
L29:
	;
	v121 = v114
	goto L20
L30:
	;
	goto L19
L31:
	;
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v130 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v131 = int32(4)
	v140 = v32
	v141 = v32
	goto L35
L33:
	;
	goto L34
L34:
	;
	v205 = int32(0)
	goto L48
L35:
	;
	v149 = v140 + (v26 + v131)
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v156 = int32(0)
	goto L38
L36:
	;
	v247 = v196
	goto L11
L37:
	;
	v201 = (v140 + int32(2)) & int32(65535)
	if base.Ui32(v201) < base.Ui32(v127) {
		v140 = v201
		v141 = v196
		goto L35
	} else {
		goto L47
	}
L38:
	;
	v166 = l1 + v131 + v156
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	if v167 == v150 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v178 = int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+v141&v178)), 0, 1))) = uint8(v150)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+(v141+int32(1))&v178)), 0, 1))) = uint8(v169)
	v188 = int32(300)
	v190 = v141 + int32(2)
	if v190&v178 == v188 {
		v247 = v188
		goto L11
	} else {
		goto L46
	}
L40:
	;
	goto L39
L41:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 1, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 1, 1))))
	if v169 == v170 {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v176 = (v156 + int32(2)) & int32(65535)
	if base.Ui32(v176) < base.Ui32(v130) {
		v156 = v176
		goto L38
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	v196 = v141
	goto L37
L46:
	;
	v196 = v190
	goto L37
L47:
	;
	goto L36
L48:
	;
	v221 = (v205 + int32(2)) & int32(65535)
	if base.Ui32(v221) < base.Ui32(v127) {
		v205 = v221
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v247 = v32
	goto L11
L50:
	;
	goto L49
L51:
	;
	v241 = (v225 + int32(2)) & int32(65535)
	if base.Ui32(v241) < base.Ui32(v49) {
		v225 = v241
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v247 = v32
	goto L11
L53:
	;
	goto L52
}
