package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEbTnNSt3__29enable_ifIXsr3std7is_sameIT1_bEE5valueEiE4typeELi0EEET0_SA_S7_RKNS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int64
	_ = v50
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v225 int32
	_ = v225
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v283 int32
	_ = v283
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	v16 = m.G0
	v18 = v16 - int32(96)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	switch v20 & int32(7) {
	case 0, 2:
		goto L2
	default:
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(96)
	return
L2:
	;
	if l1 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	if v20&int32(16384) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = int32(1)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 8))) = v28
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 8))) = v30
	base.Simd_p_fx421(m, v18)
	v39 = F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE(m, l0, v18+int32(16), l2, int32(0))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v42 = v20
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = l1
	v44 = int32(8)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v42)>>(uint(v44)%32))&int32(12))), 16613008, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 4))) = v48
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = v50
	F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE(m, l0, v18+v44, l2)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L10
	}
L7:
	;
	return
L8:
	;
	if v39 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v42 = v41
	goto L6
L10:
	;
	goto L1
L11:
	;
	v58 = int32(4)
	goto L13
L12:
	;
	v58 = int32(5)
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = v58
	if l1 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = int32(8616459)
	goto L16
L15:
	;
	v62 = int32(8625645)
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = v62
	v65 = v18 - int32(-64)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v67 = v66 - v58
	if base.Ui32(v67) <= base.Ui32(v66) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v70 = v67
	goto L19
L18:
	;
	v70 = int32(0)
	goto L19
L19:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v74 = int32(7)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v71)>>(uint(int32(3))%32))&v74)), 16601043, 1))))
	v77 = int32(base.Ui32(v70) >> (uint(v76) % 32))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v85 = v78 + v58 + int32(base.Ui32(v71)>>(uint(int32(15))%32))&v74*v70
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v86) < base.Ui32(v85) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	m.T0[v88].(func(*base.Module, int32, int32))(m, l0, v85)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L7
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v77 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L22
L24:
	;
	v91 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, l0, v77, l2)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L7
	} else {
		goto L27
	}
L25:
	;
	v93 = l0
	goto L26
L26:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v94 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v93 = v91
	goto L26
L28:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v96 = v95 + v94
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v98 = v95
	v101 = v97
	goto L31
L29:
	;
	goto L30
L30:
	;
	if v77 != v70 {
		goto L62
	} else {
		goto L63
	}
L31:
	;
	v113 = v96 - v98
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	if base.Ui32(v114-v101) < base.Ui32(v113) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L30
L33:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	m.T0[v118].(func(*base.Module, int32, int32))(m, v93, v101+v113)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L7
	} else {
		goto L36
	}
L34:
	;
	v127 = v101
	v128 = v113
	goto L35
L35:
	;
	if v128 != 0 {
		goto L40
	} else {
		goto L41
	}
L36:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 8, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v123 = v121 - v122
	if base.Ui32(v113) < base.Ui32(v123) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v125 = v113
	goto L39
L38:
	;
	v125 = v123
	goto L39
L39:
	;
	v127 = v122
	v128 = v125
	goto L35
L40:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v130 = v129 + v127
	v131 = int32(0)
	if base.Ui32(v128) < base.Ui32(int32(16)) {
		v176 = v131
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v299 = v127
	goto L42
L42:
	;
	v300 = v299 + v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4))) = v300
	v302 = v98 + v128
	if v302 != v96 {
		v98 = v302
		v101 = v300
		goto L31
	} else {
		goto L61
	}
L43:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v299 = v283
	goto L42
L44:
	;
	v182 = v128 & int32(3)
	if v182 != 0 {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v98-(v127+v129)) {
		v176 = v131
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v139 = v128 & int32(-16)
	v143 = v98
	v144 = v130
	v148 = v139
	goto L47
L47:
	;
	v155 = int32(0)
	base.Simd_p_fx0(m, v143, v144)
	v159 = int32(16)
	v164 = v148 - v159
	if v164 != 0 {
		v143 = v143 + v159
		v144 = v144 + v159
		v148 = v164
		goto L47
	} else {
		goto L49
	}
L48:
	;
	if v128 == v139 {
		goto L43
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	v176 = v139
	goto L44
L51:
	;
	v186 = v176
	v187 = v182
	goto L54
L52:
	;
	v209 = v176
	goto L53
L53:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v176-v128) {
		goto L43
	} else {
		goto L57
	}
L54:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v186)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+v186)), 0, 1))) = uint8(v200)
	v202 = int32(1)
	v203 = v186 + v202
	v205 = v187 - v202
	if v205 != 0 {
		v186 = v203
		v187 = v205
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v209 = v203
	goto L53
L56:
	;
	goto L55
L57:
	;
	v225 = v130
	v236 = v98
	v238 = v128
	goto L58
L58:
	;
	v239 = v225 + v209
	v240 = v209 + v236
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))) = uint8(v241)
	v243 = int32(1)
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v243)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v243)), 0, 1))) = uint8(v247)
	v249 = int32(2)
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v249)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v249)), 0, 1))) = uint8(v253)
	v255 = int32(3)
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+v255)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v255)), 0, 1))) = uint8(v259)
	v261 = int32(4)
	v266 = v238 - v261
	if v209 != v266 {
		v225 = v225 + v261
		v236 = v236 + v261
		v238 = v266
		goto L58
	} else {
		goto L60
	}
L59:
	;
	goto L43
L60:
	;
	goto L59
L61:
	;
	goto L32
L62:
	;
	v321 = F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m, v93, v70-v77, l2)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L7
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L1
L65:
	;
	goto L64
}
