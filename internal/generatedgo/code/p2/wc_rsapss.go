package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RsaPSS_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v9 = int32(2)
	v12 = int32(0)
	v15 = F_RsaPublicEncryptEx(m, l0, l1, l2, l3, l6, v9, int32(1), v9, l4, l5, v12, v12, int32(-1), l7)
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F_wc_RsaPSS_Sign_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	v10 = int32(2)
	v13 = int32(0)
	v15 = F_RsaPublicEncryptEx(m, l0, l1, l2, l3, l7, v10, int32(1), v10, l4, l5, v13, v13, l6, l8)
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		return v15
	}
}
func F_wc_RsaPSS_VerifyCheckInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	v11 = int32(-173)
	v15 = l5 - int32(1)
	if base.Ui32(v15) <= base.Ui32(int32(19)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l7 == int32(0) {
		v169 = v11
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v23 = v22
	goto L4
L3:
	;
	v23 = v11
	goto L4
L4:
	;
	goto L1
L5:
	;
	return v169
L6:
	;
	if v23 < int32(0) {
		v169 = v11
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if l4 != v23 {
		v169 = v11
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v29 = int32(1)
	v32 = int32(0)
	if l7 == v32 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v92 == int32(1024) {
		goto L30
	} else {
		goto L31
	}
L10:
	;
	v92 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 2))))
	if v41 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v92 = int32(0)
	goto L9
L14:
	;
	goto L15
L15:
	;
	v54 = v41<<(uint(int32(2))%32) + l7 + int32(4)
	v56 = v41 << (uint(int32(5)) % 32)
	v57 = v41 + int32(1)
	goto L17
L16:
	;
	if base.Ui32(v58) <= base.Ui32(int32(65535)) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v58 != 0 {
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v92 = int32(0)
	goto L9
L19:
	;
	v64 = v57 - int32(1)
	if int32(2) <= v64 {
		v54 = v54 - int32(4)
		v56 = v56 - int32(32)
		v57 = v64
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v92 = v56 - base.I32_clz(v58)
	goto L9
L22:
	;
	goto L23
L23:
	;
	if int32(0) <= v58 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v75 = v58
	v76 = v56
	goto L27
L25:
	;
	v86 = v56
	goto L26
L26:
	;
	v92 = v86
	goto L9
L27:
	;
	v78 = int32(1)
	v79 = v76 - v78
	v81 = v75 << (uint(v78) % 32)
	if int32(0) <= v81 {
		v75 = v81
		v76 = v79
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v86 = v79
	goto L26
L29:
	;
	goto L28
L30:
	;
	v95 = int32(62)
	goto L32
L31:
	;
	v95 = l4
	goto L32
L32:
	;
	if l4 == int32(64) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v98 = v95
	goto L35
L34:
	;
	v98 = l4
	goto L35
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 16500, 4)))
	v100 = F_RsaPrivateDecryptEx(m, l0, l1, l0, l1, l2, l7, v29, v29, int32(2), l5, l6, v32, v32, v98, v99)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	return int32(0)
L37:
	;
	if int32(0) < v100 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v109 = m.G0
	v111 = v109 - int32(144)
	m.G0 = v111
	v113 = int32(-173)
	v114 = F_wc_HashGetDigestSize(m, l5)
	mBase = m.M
	if l3 == int32(0) {
		v162 = v113
		goto L42
	} else {
		goto L43
	}
L39:
	;
	goto L40
L40:
	;
	v169 = v100
	goto L5
L41:
	;
	if v162 != 0 {
		v169 = v162
		goto L5
	} else {
		goto L72
	}
L42:
	;
	m.G0 = v111 + int32(144)
	goto L41
L43:
	;
	if v106 == int32(0) {
		v162 = v113
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if v114 < int32(0) {
		v162 = v113
		goto L42
	} else {
		goto L45
	}
L45:
	;
	if l4 != v114 {
		v162 = v113
		goto L42
	} else {
		goto L46
	}
L46:
	;
	if v98 == int32(-1) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v137 = int32(-250)
	if base.Ui32(l4^int32(-1)) < base.Ui32(v135) {
		v162 = v137
		goto L42
	} else {
		goto L59
	}
L48:
	;
	if v92 == int32(1024) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v131 = int32(-250)
	if l4 < v98 {
		v162 = v131
		goto L42
	} else {
		goto L57
	}
L51:
	;
	v127 = int32(62)
	goto L53
L52:
	;
	v127 = l4
	goto L53
L53:
	;
	if l4 == int32(64) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v130 = v127
	goto L56
L55:
	;
	v130 = l4
	goto L56
L56:
	;
	v135 = v130
	goto L47
L57:
	;
	if v98 < int32(-1) {
		v162 = v131
		goto L42
	} else {
		goto L58
	}
L58:
	;
	v135 = v98
	goto L47
L59:
	;
	v141 = l4 + v135
	if v100 != v141 {
		v162 = v137
		goto L42
	} else {
		goto L60
	}
L60:
	;
	v145 = v141 + int32(8)
	if base.Ui32(int32(136)) < base.Ui32(v145) {
		v162 = int32(-132)
		goto L42
	} else {
		goto L61
	}
L61:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = int64(0)
	v151 = v111 | int32(8)
	if l4 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	base.MemoryCopy(m, v151, l3, l4)
	goto L64
L63:
	;
	goto L64
L64:
	;
	if v135 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	base.MemoryCopy(m, l4+v151, v106, v135)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v155 = F_wc_Hash(m, l5, v111, v145, v111, l4)
	mBase = m.M
	if v155 != 0 {
		v162 = v155
		goto L42
	} else {
		goto L68
	}
L68:
	;
	v159 = F_memcmp(m, v111, v106+v135, l4)
	mBase = m.M
	if v159 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v160 = int32(-193)
	goto L71
L70:
	;
	v160 = int32(0)
	goto L71
L71:
	;
	v162 = v160
	goto L42
L72:
	;
	goto L40
}
