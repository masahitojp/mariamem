package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_x509_get1_aia_by_method(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v23 int32
	_ = v23
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v241 int32
	_ = v241
	v12 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v241
L2:
	;
	v241 = int32(0)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v12 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(0), v18, v18__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(17179869184)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))))
	if v23&int32(127) != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	if v179 != 0 {
		v241 = v12
		goto L1
	} else {
		goto L58
	}
L7:
	;
	v128 = F_x509_aia_append_string(m, v12, l2, l3)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L3
	} else {
		goto L39
	}
L8:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v82) {
		goto L24
	} else {
		goto L25
	}
L9:
	;
	v33 = l0 + int32(216)
	v34 = int32(0)
	v35 = v23
	goto L12
L10:
	;
	v75 = int32(0)
	goto L11
L11:
	;
	if l3 <= int32(0) {
		v179 = v75
		goto L6
	} else {
		goto L21
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(8))), 0, 4)))
	if v40 != l1 {
		v53 = v35
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v75 = v63
	goto L11
L14:
	;
	v59 = v34 + int32(1)
	if base.Ui32(v59) < base.Ui32(v53&int32(127)) {
		v33 = v33 + int32(12)
		v34 = v59
		v35 = v53
		goto L12
	} else {
		goto L20
	}
L15:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(4))), 0, 4)))
	if v44 == int32(0) {
		v53 = v35
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v47 == int32(0) {
		v53 = v35
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v50 = F_x509_aia_append_string(m, v12, v44, v47)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L3
	} else {
		goto L18
	}
L18:
	;
	if v50 != 0 {
		goto L8
	} else {
		goto L19
	}
L19:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 1))))
	v53 = v52
	goto L14
L20:
	;
	goto L13
L21:
	;
	if l2 == int32(0) {
		v179 = v75
		goto L6
	} else {
		goto L22
	}
L22:
	;
	if v75 == int32(0) {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v179 = v75
	goto L6
L24:
	;
	v119 = v12
	goto L35
L25:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v82)%32))&int32(1) == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v100 = v12
	goto L27
L27:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 16, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 20, 4)))
	if v107 != int32(5) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L2
L29:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	m.T0[v95].(func(*base.Module, int32))(m, v110)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L3
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	F_wolfSSL_Free(m, v100)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L3
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	if v106 != 0 {
		v100 = v106
		goto L27
	} else {
		goto L34
	}
L34:
	;
	goto L28
L35:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	F_wolfSSL_Free(m, v119)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L3
	} else {
		goto L37
	}
L36:
	;
	goto L2
L37:
	;
	if v125 != 0 {
		v119 = v125
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	if v128 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v179 = v132
	goto L6
L41:
	;
	goto L42
L42:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v133) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v170 = v12
	goto L54
L44:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v133)%32))&int32(1) == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v151 = v12
	goto L46
L46:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 20, 4)))
	if v158 != int32(5) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L2
L48:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	m.T0[v146].(func(*base.Module, int32))(m, v161)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L3
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	F_wolfSSL_Free(m, v151)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L3
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	if v157 != 0 {
		v151 = v157
		goto L46
	} else {
		goto L53
	}
L53:
	;
	goto L47
L54:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 16, 4)))
	F_wolfSSL_Free(m, v170)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L3
	} else {
		goto L56
	}
L55:
	;
	goto L2
L56:
	;
	if v176 != 0 {
		v170 = v176
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v180) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v217 = v12
	goto L70
L60:
	;
	if int32(base.Ui32(int32(1802911))>>(uint(v180)%32))&int32(1) == int32(0) {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180<<(uint(int32(2))%32)+int32(18534308))), 0, 4)))
	v198 = v12
	goto L62
L62:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 16, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 20, 4)))
	if v205 != int32(5) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L2
L64:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 4, 4)))
	m.T0[v193].(func(*base.Module, int32))(m, v208)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L3
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	F_wolfSSL_Free(m, v198)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L3
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	if v204 != 0 {
		v198 = v204
		goto L62
	} else {
		goto L69
	}
L69:
	;
	goto L63
L70:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 16, 4)))
	F_wolfSSL_Free(m, v217)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L3
	} else {
		goto L72
	}
L71:
	;
	goto L2
L72:
	;
	if v223 != 0 {
		v217 = v223
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
}
