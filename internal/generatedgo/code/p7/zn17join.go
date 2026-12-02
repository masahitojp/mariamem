package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17JOIN_CACHE_HASHED20get_hash_idx_complexEPhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	base.Simd_p_fx328(m, v15)
	goto L1
L1:
	;
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4)))
	v33 = l1
	v36 = v27
	goto L5
L3:
	;
	goto L4
L4:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	m.G0 = v15 + int32(32)
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v215 = base.I32_rem_u_s(v210, v214)
	return v215
L5:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v42 = v33 + v41
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 27, 1))))
	if v43 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L4
L7:
	;
	v198 = v36 + int32(28)
	if base.Ui32(v198) < base.Ui32(v27+v12*int32(28)) {
		v33 = v196
		v36 = v198
		goto L5
	} else {
		goto L37
	}
L8:
	;
	v70 = int32(0)
	v71 = int32(18519724)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 26, 1))))
	switch v72 - int32(1) {
	case 0:
		goto L21
	case 1:
		v177 = v70
		v178 = v41
		v179 = v71
		goto L18
	default:
		goto L22
	case 14, 16:
		goto L20
	case 15, 17:
		v174 = v71
		goto L19
	}
L9:
	;
	v68 = v33
	v69 = v42
	goto L8
L10:
	;
	goto L11
L11:
	;
	v47 = v42 + int32(1)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
	if v48 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v50 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v49<<(uint(v50)%32) | v50 ^ v49
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 26, 1))))
	if base.Ui32((v58-int32(15))&int32(255)) < base.Ui32(int32(4)) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v68 = v33 + int32(1)
	v69 = v47
	goto L8
L15:
	;
	v65 = v42 + int32(3)
	goto L17
L16:
	;
	v65 = v47
	goto L17
L17:
	;
	v196 = v65
	goto L7
L18:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 108, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 36, 4)))
	m.T0[v182].(func(*base.Module, int32, int32, int32, int32))(m, v15, v179, v177+v68, v178)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L33
	} else {
		goto L36
	}
L19:
	;
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 2))))
	v177 = int32(2)
	v178 = v175
	v179 = v174
	goto L18
L20:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 444, 4)))
	v171 = m.T0[v170].(func(*base.Module, int32) int32)(m, v168)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L33
	} else {
		goto L35
	}
L21:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 444, 4)))
	v163 = m.T0[v162].(func(*base.Module, int32) int32)(m, v160)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L33
	} else {
		goto L34
	}
L22:
	;
	if base.Ui32(v69) <= base.Ui32(v68) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v196 = v69
	goto L7
L24:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if (v69-v68)&int32(1) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v69-int32(1) == v68 {
		goto L23
	} else {
		goto L29
	}
L26:
	;
	v98 = v77
	v99 = v76
	v101 = v68
	goto L25
L27:
	;
	goto L28
L28:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	v85 = v76 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v85
	v94 = v83*(v77&int32(63)+v76) + v77<<(uint(int32(8))%32) ^ v77
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v94
	v98 = v94
	v99 = v85
	v101 = v68 + int32(1)
	goto L25
L29:
	;
	v108 = v98
	v109 = v99 + int32(3)
	v111 = v101
	goto L30
L30:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v109
	v119 = int32(63)
	v122 = int32(3)
	v125 = int32(8)
	v128 = v117*(v109+v108&v119-v122) + v108<<(uint(v125)%32) ^ v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v128
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(1))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v109 + v122
	v143 = v132*(v109+v128&v119) + v128<<(uint(v125)%32) ^ v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v143
	v148 = v111 + int32(2)
	if v148 != v69 {
		v108 = v143
		v109 = v109 + int32(6)
		v111 = v148
		goto L30
	} else {
		goto L32
	}
L31:
	;
	goto L23
L32:
	;
	goto L31
L33:
	;
	return int32(0)
L34:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v177 = v70
	v178 = v167
	v179 = v163
	goto L18
L35:
	;
	v174 = v171
	goto L19
L36:
	;
	v196 = v177 + v69
	goto L7
L37:
	;
	goto L6
}
func F__ZN17JOIN_CACHE_HASHED34get_max_key_addon_space_per_recordEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 1))))
	if v7 != 0 {
		v8 = l0 + int32(4)
	} else {
		v8 = v4 + int32(568)
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	return v9 + v10<<(uint(int32(2))%32)
}
