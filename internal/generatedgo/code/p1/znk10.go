package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK10StringPack4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v47)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v51) < base.Ui32(int32(256)) {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v14 = base.I32_div_u_s(v8, v10)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32, int32) int32)(m, v9, l2, l2+v8, v14)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if v8 == int32(0) {
		v47 = v4
		goto L1
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32) int32)(m, v21, l2, v17)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v47 = v24
	goto L1
L8:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 1))))
	v34 = v8
	goto L9
L9:
	;
	v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+(l2-int32(1)))), 0, 1))))
	if v30 != v39 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v47 = v4
	goto L1
L11:
	;
	v47 = v34
	goto L1
L12:
	;
	goto L13
L13:
	;
	v42 = v34 - int32(1)
	if v42 != 0 {
		v34 = v42
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	v61 = l1 + int32(1)
	goto L17
L16:
	;
	v57 = int32(base.Ui32(v47) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v57)
	v61 = l1 + int32(2)
	goto L17
L17:
	;
	if v47 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	base.MemoryCopy(m, v61, l2, v47)
	goto L20
L19:
	;
	goto L20
L20:
	;
	return v61 + v47
}
func F__ZNK10__cxxabiv119__pointer_type_info9can_catchEPKNS_16__shim_type_infoERPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int64
	_ = v209
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v13 == int32(8960152) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 - int32(-64)
	return v261
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v261 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v19&int32(24) != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v76 = int32(0)
	v80 = F___dynamic_cast(m, l1, int32(8959668), int32(8959812), v76)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L9
	} else {
		goto L25
	}
L6:
	;
	v69 = int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v70 == int32(0) {
		v261 = v69
		goto L1
	} else {
		goto L24
	}
L7:
	;
	if l0 == l1 {
		goto L6
	} else {
		goto L14
	}
L8:
	;
	v25 = F___dynamic_cast(m, l1, int32(8959668), int32(8959764), int32(0))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	if v25 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 1))))
	if v31&int32(24) != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v34 == v13 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v42 == int32(0) {
		v65 = v41
		v66 = v42
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v66-v65 != 0 {
		goto L5
	} else {
		goto L23
	}
L16:
	;
	goto L15
L17:
	;
	if v41 != v42 {
		v65 = v41
		v66 = v42
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v46 = int32(1)
	v50 = v38 + v46
	v51 = v13 + v46
	goto L19
L19:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	if v55 == int32(0) {
		v65 = v54
		v66 = v55
		goto L16
	} else {
		goto L21
	}
L20:
	;
	v65 = v54
	v66 = v55
	goto L16
L21:
	;
	v58 = int32(1)
	if v54 == v55 {
		v50 = v50 + v58
		v51 = v51 + v58
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	goto L6
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v73
	v261 = v69
	goto L1
L25:
	;
	if v80 == int32(0) {
		v261 = v76
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v85 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v86
	v88 = v86
	goto L29
L28:
	;
	v88 = int32(0)
	goto L29
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
	if v89&(v19^int32(-1))&int32(7) != 0 {
		v261 = v76
		goto L1
	} else {
		goto L30
	}
L30:
	;
	if v19&(v89^int32(-1))&int32(96) != 0 {
		v261 = v76
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 12, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	if v101 == v103 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v261 = int32(1)
	goto L1
L33:
	;
	goto L34
L34:
	;
	if v101 == int32(8960100) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v111 = F___dynamic_cast(m, v102, int32(8959668), int32(8959860), int32(0))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L9
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v118 = F___dynamic_cast(m, v100, int32(8959668), int32(8959812), int32(0))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L9
	} else {
		goto L39
	}
L38:
	;
	v261 = base.B2i32(v111 == int32(0))
	goto L1
L39:
	;
	if v118 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v19&int32(1) == int32(0) {
		v261 = v76
		goto L1
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v185 = F___dynamic_cast(m, v100, int32(8959668), int32(8959912), int32(0))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L9
	} else {
		goto L59
	}
L43:
	;
	v124 = v118
	v125 = v102
	goto L46
L44:
	;
	v261 = v181
	goto L1
L45:
	;
	v181 = v174
	goto L44
L46:
	;
	v132 = int32(0)
	if v125 == v132 {
		v181 = v132
		goto L44
	} else {
		goto L48
	}
L47:
	;
	v165 = F___dynamic_cast(m, v148, int32(8959668), int32(8959912), int32(0))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L9
	} else {
		goto L56
	}
L48:
	;
	v138 = F___dynamic_cast(m, v125, int32(8959668), int32(8959812), int32(0))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L9
	} else {
		goto L49
	}
L49:
	;
	if v138 == int32(0) {
		v174 = v76
		goto L45
	} else {
		goto L50
	}
L50:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if v142&(v143^int32(-1)) != 0 {
		v174 = v76
		goto L45
	} else {
		goto L51
	}
L51:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 4, 4)))
	if v149 == v151 {
		v181 = int32(1)
		goto L44
	} else {
		goto L52
	}
L52:
	;
	if v143&int32(1) == int32(0) {
		v174 = v76
		goto L45
	} else {
		goto L53
	}
L53:
	;
	v160 = F___dynamic_cast(m, v148, int32(8959668), int32(8959812), int32(0))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L9
	} else {
		goto L54
	}
L54:
	;
	if v160 != 0 {
		v124 = v160
		v125 = v150
		goto L46
	} else {
		goto L55
	}
L55:
	;
	goto L47
L56:
	;
	if v165 == int32(0) {
		v174 = v76
		goto L45
	} else {
		goto L57
	}
L57:
	;
	v169 = F__ZNK10__cxxabiv129__pointer_to_member_type_info16can_catch_nestedEPKNS_16__shim_type_infoE(m, v165, v150)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L9
	} else {
		goto L58
	}
L58:
	;
	v174 = v169
	goto L45
L59:
	;
	if v185 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if v19&int32(1) == int32(0) {
		v261 = v76
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v196 = F___dynamic_cast(m, v100, int32(8959668), int32(8959716), int32(0))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L9
	} else {
		goto L65
	}
L63:
	;
	v191 = F__ZNK10__cxxabiv129__pointer_to_member_type_info16can_catch_nestedEPKNS_16__shim_type_infoE(m, v185, v102)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L9
	} else {
		goto L64
	}
L64:
	;
	v261 = v191
	goto L1
L65:
	;
	if v196 == int32(0) {
		v261 = v76
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v203 = F___dynamic_cast(m, v102, int32(8959668), int32(8959716), int32(0))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L9
	} else {
		goto L67
	}
L67:
	;
	if v203 == int32(0) {
		v261 = v76
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v208 = v9 + int32(-48)
	v209 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 8))) = v209
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(-8))), 0, 8))) = v209
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(-16))), 0, 8))) = v209
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(-24))), 0, 8))) = v209
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(-32))), 0, 8))) = v209
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(-40))), 0, 8))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = v209
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 59, 1))) = uint8(base.B2i32(v88 != int32(0)))
	v238 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 52, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v196
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 28, 4)))
	m.T0[v246].(func(*base.Module, int32, int32, int32, int32))(m, v203, v9+int32(-60), v88, v238)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L9
	} else {
		goto L69
	}
L69:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
	if v249 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	if v88 != 0 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v261 = base.B2i32(v249 == int32(1))
	goto L1
L73:
	;
	v254 = v252
	goto L75
L74:
	;
	v254 = int32(0)
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v254
	goto L72
}
