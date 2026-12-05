package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RsaPSS_VerifyCheck(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v44 int32
	_ = v44
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	v15 = l6 - int32(1)
	if base.Ui32(v15) <= base.Ui32(int32(19)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v23 < int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15<<(uint(int32(2))%32)+int32(15990320))), 0, 4)))
	v23 = v22
	goto L4
L3:
	;
	v23 = int32(-173)
	goto L4
L4:
	;
	goto L1
L5:
	;
	return v23
L6:
	;
	goto L7
L7:
	;
	v27 = int32(-173)
	if l8 == int32(0) {
		v171 = v27
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return v171
L9:
	;
	if l5 != v23 {
		v171 = v27
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v31 = int32(0)
	v32 = int32(1)
	if l8 == v31 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v95 == int32(1024) {
		goto L32
	} else {
		goto L33
	}
L12:
	;
	v95 = int32(0)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 2))))
	if v44 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v95 = int32(0)
	goto L11
L16:
	;
	goto L17
L17:
	;
	v57 = v44<<(uint(int32(2))%32) + l8 + int32(4)
	v59 = v44 << (uint(int32(5)) % 32)
	v60 = v44 + int32(1)
	goto L19
L18:
	;
	if base.Ui32(v61) <= base.Ui32(int32(65535)) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v61 != 0 {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v95 = int32(0)
	goto L11
L21:
	;
	v67 = v60 - int32(1)
	if int32(2) <= v67 {
		v57 = v57 - int32(4)
		v59 = v59 - int32(32)
		v60 = v67
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v95 = v59 - base.I32_clz(v61)
	goto L11
L24:
	;
	goto L25
L25:
	;
	if int32(0) <= v61 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v78 = v61
	v79 = v59
	goto L29
L27:
	;
	v89 = v59
	goto L28
L28:
	;
	v95 = v89
	goto L11
L29:
	;
	v81 = int32(1)
	v82 = v79 - v81
	v84 = v78 << (uint(v81) % 32)
	if int32(0) <= v84 {
		v78 = v84
		v79 = v82
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v89 = v82
	goto L28
L31:
	;
	goto L30
L32:
	;
	v98 = int32(62)
	goto L34
L33:
	;
	v98 = l5
	goto L34
L34:
	;
	if l5 == int32(64) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v101 = v98
	goto L37
L36:
	;
	v101 = l5
	goto L37
L37:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16500, 4)))
	v103 = F_RsaPrivateDecryptEx(m, l0, l1, l2, l3, v31, l8, v32, v32, int32(2), l6, l7, v31, v31, v101, v102)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return int32(0)
L39:
	;
	if int32(0) < v103 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v111 = m.G0
	v113 = v111 - int32(144)
	m.G0 = v113
	v115 = int32(-173)
	v116 = F_wc_HashGetDigestSize(m, l6)
	mBase = m.M
	if l4 == int32(0) {
		v164 = v115
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	v171 = v103
	goto L8
L43:
	;
	if v164 != 0 {
		v171 = v164
		goto L8
	} else {
		goto L74
	}
L44:
	;
	m.G0 = v113 + int32(144)
	goto L43
L45:
	;
	if l2 == int32(0) {
		v164 = v115
		goto L44
	} else {
		goto L46
	}
L46:
	;
	if v116 < int32(0) {
		v164 = v115
		goto L44
	} else {
		goto L47
	}
L47:
	;
	if l5 != v116 {
		v164 = v115
		goto L44
	} else {
		goto L48
	}
L48:
	;
	if v101 == int32(-1) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v139 = int32(-250)
	if base.Ui32(l5^int32(-1)) < base.Ui32(v137) {
		v164 = v139
		goto L44
	} else {
		goto L61
	}
L50:
	;
	if v95 == int32(1024) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v133 = int32(-250)
	if l5 < v101 {
		v164 = v133
		goto L44
	} else {
		goto L59
	}
L53:
	;
	v129 = int32(62)
	goto L55
L54:
	;
	v129 = l5
	goto L55
L55:
	;
	if l5 == int32(64) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v132 = v129
	goto L58
L57:
	;
	v132 = l5
	goto L58
L58:
	;
	v137 = v132
	goto L49
L59:
	;
	if v101 < int32(-1) {
		v164 = v133
		goto L44
	} else {
		goto L60
	}
L60:
	;
	v137 = v101
	goto L49
L61:
	;
	v143 = l5 + v137
	if v103 != v143 {
		v164 = v139
		goto L44
	} else {
		goto L62
	}
L62:
	;
	v147 = v143 + int32(8)
	if base.Ui32(int32(136)) < base.Ui32(v147) {
		v164 = int32(-132)
		goto L44
	} else {
		goto L63
	}
L63:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8))) = int64(0)
	v153 = v113 | int32(8)
	if l5 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	base.MemoryCopy(m, v153, l4, l5)
	goto L66
L65:
	;
	goto L66
L66:
	;
	if v137 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	base.MemoryCopy(m, l5+v153, l2, v137)
	goto L69
L68:
	;
	goto L69
L69:
	;
	v157 = F_wc_Hash(m, l6, v113, v147, v113, l5)
	mBase = m.M
	if v157 != 0 {
		v164 = v157
		goto L44
	} else {
		goto L70
	}
L70:
	;
	v161 = F_memcmp(m, v113, l2+v137, l5)
	mBase = m.M
	if v161 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v162 = int32(-193)
	goto L73
L72:
	;
	v162 = int32(0)
	goto L73
L73:
	;
	v164 = v162
	goto L44
L74:
	;
	goto L42
}
func F_wc_RsaPSS_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l5 == int32(0) {
		return int32(-173)
	} else {
		v11 = int32(1)
		v14 = int32(0)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16500, 4)))
		v18 = F_RsaPrivateDecryptEx(m, l0, l1, l0, l1, l2, l5, v11, v11, int32(2), l3, l4, v14, v14, int32(-1), v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
func F_wc_RsaPSS_VerifyInline_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	if l6 == int32(0) {
		return int32(-173)
	} else {
		v12 = int32(1)
		v15 = int32(0)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16500, 4)))
		v18 = F_RsaPrivateDecryptEx(m, l0, l1, l0, l1, l2, l6, v12, v12, int32(2), l3, l4, v15, v15, l5, v17)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			return v18
		}
	}
}
