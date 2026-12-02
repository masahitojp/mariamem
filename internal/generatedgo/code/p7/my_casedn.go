package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_casedn_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = l1 + l2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v15 = l1
	v18 = l3
	goto L4
L2:
	;
	v85 = l3
	goto L3
L3:
	;
	return v85 - l3
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 88, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32, int32) int32)(m, l0, v15, v10)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v85 = v76
	goto L3
L6:
	;
	if base.Ui32(v79) < base.Ui32(v10) {
		v15 = v79
		v18 = v76
		goto L4
	} else {
		goto L18
	}
L7:
	;
	return int32(0)
L8:
	;
	if int32(2) <= v25 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v68)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v70)
	v72 = int32(1)
	v76 = v18 + v72
	v79 = v15 + v72
	goto L6
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v31)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v62)
	v64 = int32(2)
	v76 = v18 + v64
	v79 = v15 + v64
	goto L6
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v31<<(uint(int32(2))%32))), 0, 4)))
	if v39 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1, 1))))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v42<<(uint(int32(3))%32))), 4, 4)))
	if int32(256) <= v46 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = int32(base.Ui32(v46) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v50)
	v54 = v18 + int32(1)
	goto L17
L16:
	;
	v54 = v18
	goto L17
L17:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v46)
	v76 = v54 + int32(1)
	v79 = v15 + int32(2)
	goto L6
L18:
	;
	goto L5
}
func F_my_casedn_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return l2
L2:
	;
	v21 = l1 + l2
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v27 = l1
	v29 = l3
	goto L3
L3:
	;
	v41 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v16+int32(12), v27, v21)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	if v41 <= int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if base.Ui32(v48) < base.Ui32(v47) {
		v66 = v47
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v68 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v66, v29, l3+l4)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(base.Ui32(v47)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v56 == int32(0) {
		v66 = v47
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v47&int32(255)<<(uint(int32(3))%32))), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v64
	v66 = v64
	goto L8
L11:
	;
	if v68 != v41 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v72 = v27 + v41
	if base.Ui32(v72) < base.Ui32(v21) {
		v27 = v72
		v29 = v29 + v41
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L4
}
func F_my_casedn_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	if l2 == int32(0) {
		v241 = l3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v241 - l3
L2:
	;
	v17 = l3 + l4
	v18 = l1 + l2
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v21 = l1
	v24 = l3
	goto L3
L3:
	;
	v32 = int32(0)
	if base.Ui32(v18) <= base.Ui32(v21) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v241 = v232
	goto L1
L5:
	;
	if v155 <= int32(0) {
		goto L38
	} else {
		goto L39
	}
L6:
	;
	v155 = int32(-101)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v38 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v40 = v38 & int32(255)
	if int32(0) <= v38 {
		v140 = v40
		v142 = int32(1)
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v155 = v147
	goto L5
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(12))), 0, 4))) = v140
	v147 = v142
	goto L9
L11:
	;
	if base.Ui32(v38) < base.Ui32(int32(-62)) {
		v147 = v32
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if base.Ui32(v38) <= base.Ui32(int32(-33)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if base.Ui32(v18) < base.Ui32(v21+int32(2)) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v38) <= base.Ui32(int32(-17)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v155 = int32(-102)
	goto L5
L17:
	;
	goto L18
L18:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	v56 = (v52 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v56) {
		v147 = v32
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v140 = v40<<(uint(int32(6))%32)&int32(1984) | v56
	v142 = int32(2)
	goto L10
L20:
	;
	if base.Ui32(v18) < base.Ui32(v21+int32(3)) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v38) {
		v147 = v32
		goto L9
	} else {
		goto L29
	}
L23:
	;
	v155 = int32(-103)
	goto L5
L24:
	;
	goto L25
L25:
	;
	v71 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v71 {
		v147 = v32
		goto L9
	} else {
		goto L26
	}
L26:
	;
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 1))))
	if int32(-65) < v74 {
		v147 = v32
		goto L9
	} else {
		goto L27
	}
L27:
	;
	if base.B2i32(v38 == int32(-32))&base.B2i32(base.Ui32(v71) < base.Ui32(int32(-96))) != 0 {
		v147 = v32
		goto L9
	} else {
		goto L28
	}
L28:
	;
	v82 = int32(63)
	v140 = v74&v82 | (v40<<(uint(int32(12))%32)&int32(61440) | v71&v82<<(uint(int32(6))%32))
	v142 = int32(3)
	goto L10
L29:
	;
	if base.Ui32(v18) < base.Ui32(v21+int32(4)) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v155 = int32(-104)
	goto L5
L31:
	;
	goto L32
L32:
	;
	v101 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1, 1))))
	if int32(-65) < v101 {
		v147 = v32
		goto L9
	} else {
		goto L33
	}
L33:
	;
	v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2, 1))))
	if int32(-65) < v104 {
		v147 = v32
		goto L9
	} else {
		goto L34
	}
L34:
	;
	v107 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3, 1))))
	if int32(-65) < v107 {
		v147 = v32
		goto L9
	} else {
		goto L35
	}
L35:
	;
	if base.B2i32(v38 == int32(-16))&base.B2i32(base.Ui32(v101) < base.Ui32(int32(-112))) != 0 {
		v147 = v32
		goto L9
	} else {
		goto L36
	}
L36:
	;
	if base.B2i32(v38 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v101)) != 0 {
		v147 = v32
		goto L9
	} else {
		goto L37
	}
L37:
	;
	v120 = int32(63)
	v140 = v107&v120 | (v40<<(uint(int32(18))%32)&int32(1835008) | v101&v120<<(uint(int32(12))%32) | v104&v120<<(uint(int32(6))%32))
	v142 = int32(4)
	goto L10
L38:
	;
	v241 = v24
	goto L1
L39:
	;
	goto L40
L40:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if base.Ui32(v159) < base.Ui32(v158) {
		v177 = v158
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if base.Ui32(v17) <= base.Ui32(v24) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+int32(base.Ui32(v158)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v167 == int32(0) {
		v177 = v158
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+v158&int32(255)<<(uint(int32(3))%32))), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v175
	v177 = v175
	goto L41
L44:
	;
	v241 = v24
	goto L1
L45:
	;
	goto L46
L46:
	;
	if base.Ui32(int32(128)) <= base.Ui32(v177) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v231)
	v234 = v155 + v21
	if base.Ui32(v234) < base.Ui32(v18) {
		v21 = v234
		v24 = v232
		goto L3
	} else {
		goto L66
	}
L48:
	;
	v225 = v220&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 1))) = uint8(v225)
	v231 = int32(base.Ui32(v220)>>(uint(int32(6))%32)) | int32(192)
	v232 = v221
	goto L47
L49:
	;
	v214 = v209&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 1))) = uint8(v214)
	v220 = int32(base.Ui32(v209)>>(uint(int32(6))%32)) | int32(2048)
	v221 = v210
	goto L48
L50:
	;
	v203 = v177&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 1))) = uint8(v203)
	v209 = int32(base.Ui32(v177)>>(uint(int32(6))%32)) | int32(65536)
	v210 = v189
	goto L49
L51:
	;
	v198 = v24 + int32(3)
	if base.Ui32(v198) <= base.Ui32(v17) {
		v209 = v177
		v210 = v198
		goto L49
	} else {
		goto L65
	}
L52:
	;
	if base.Ui32(int32(2048)) <= base.Ui32(v177) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v195 = v24 + int32(1)
	if base.Ui32(v195) <= base.Ui32(v17) {
		v231 = v177
		v232 = v195
		goto L47
	} else {
		goto L64
	}
L55:
	;
	if base.Ui32(v177) < base.Ui32(int32(65536)) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v192 = v24 + int32(2)
	if base.Ui32(v192) <= base.Ui32(v17) {
		v220 = v177
		v221 = v192
		goto L48
	} else {
		goto L63
	}
L58:
	;
	if base.Ui32(int32(2097151)) < base.Ui32(v177) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v241 = v24
	goto L1
L60:
	;
	goto L61
L61:
	;
	v189 = v24 + int32(4)
	if base.Ui32(v189) <= base.Ui32(v17) {
		goto L50
	} else {
		goto L62
	}
L62:
	;
	v241 = v24
	goto L1
L63:
	;
	v241 = v24
	goto L1
L64:
	;
	v241 = v24
	goto L1
L65:
	;
	v241 = v24
	goto L1
L66:
	;
	goto L4
}
