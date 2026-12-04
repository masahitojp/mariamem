package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wildcmp_8bit_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v280 int32
	_ = v280
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v15 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = l1
	v30 = l3
	v38 = int32(-1)
	goto L7
L2:
	;
	v18 = m.T0[v15].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v18 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	return int32(1)
L6:
	;
	return v280
L7:
	;
	if v30 != l4 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v168 = int32(0)
	v170 = v156 + int32(1)
	if v170 == l4 {
		v280 = v168
		goto L6
	} else {
		goto L46
	}
L9:
	;
	if l7 != base.I32_extend8_s(v162) {
		v28 = v154
		v30 = v156
		v38 = v103
		goto L7
	} else {
		goto L45
	}
L10:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	v154 = v111 + int32(1)
	v156 = v113
	v162 = v152
	goto L9
L11:
	;
	v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v42 = base.B2i32(l6 == v41)
	if l7 == v41 {
		v93 = v28
		v95 = v30
		v101 = v41
		v102 = v42
		v103 = v38
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v147 = v28
	goto L13
L13:
	;
	return base.B2i32(v147 != l2)
L14:
	;
	if v102 == int32(0) {
		v154 = v93
		v156 = v95
		v162 = v101
		goto L9
	} else {
		goto L36
	}
L15:
	;
	if l6 == v41 {
		v93 = v28
		v95 = v30
		v101 = v41
		v102 = v42
		v103 = v38
		goto L14
	} else {
		goto L16
	}
L16:
	;
	if v28 == l2 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(1)
L18:
	;
	goto L19
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v50 = v28
	v52 = v30
	v58 = v41
	goto L21
L20:
	;
	v93 = v50 + int32(1)
	v95 = v77
	v101 = v79
	v102 = base.B2i32(l6 == v79)
	v103 = v62
	goto L14
L21:
	;
	v62 = int32(1)
	v64 = v52 + v62
	if l4 != v64 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	return base.B2i32(v50+int32(1) != l2)
L23:
	;
	v66 = v64
	goto L25
L24:
	;
	v66 = v52
	goto L25
L25:
	;
	if l5 == v58 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v68 = v66
	goto L28
L27:
	;
	v68 = v52
	goto L28
L28:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v69)), 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v72)), 0, 1))))
	if v71 != v74 {
		v280 = v62
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v77 = v68 + int32(1)
	if l4 != v77 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v79 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if l7 == v79 {
		goto L20
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L22
L33:
	;
	if l6 == v79 {
		goto L20
	} else {
		goto L34
	}
L34:
	;
	v83 = v50 + int32(1)
	if v83 == l2 {
		v280 = v62
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v50 = v83
	v52 = v77
	v58 = v79
	goto L21
L36:
	;
	if v93 == l2 {
		v280 = v103
		goto L6
	} else {
		goto L37
	}
L37:
	;
	v111 = v93
	v113 = v95 + int32(1)
	goto L38
L38:
	;
	if base.Ui32(l4) <= base.Ui32(v113) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v113 != l4 {
		goto L10
	} else {
		goto L44
	}
L40:
	;
	goto L39
L41:
	;
	v124 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if l6 != v124 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v126 = int32(1)
	v129 = v111 + v126
	if l2 != v129 {
		v111 = v129
		v113 = v113 + v126
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v280 = v103
	goto L6
L44:
	;
	v147 = v111 + int32(1)
	goto L13
L45:
	;
	goto L8
L46:
	;
	v173 = v154
	v175 = v170
	goto L48
L47:
	;
	v280 = int32(-1)
	goto L6
L48:
	;
	v185 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	if v185 != l7 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	if v173 == l2 {
		goto L47
	} else {
		goto L57
	}
L50:
	;
	goto L49
L51:
	;
	if l6 != v185 {
		goto L50
	} else {
		goto L54
	}
L52:
	;
	v191 = v173
	goto L53
L53:
	;
	v193 = v175 + int32(1)
	if v193 != l4 {
		v173 = v191
		v175 = v193
		goto L48
	} else {
		goto L56
	}
L54:
	;
	if v173 == l2 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	v191 = v173 + int32(1)
	goto L53
L56:
	;
	v280 = v168
	goto L6
L57:
	;
	v197 = v185 & int32(255)
	if l5 != v197 {
		v203 = v175
		v204 = v197
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v206 = int32(1)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v204)), 0, 1))))
	v214 = v173
	goto L61
L59:
	;
	v200 = v175 + int32(1)
	if v200 == l4 {
		v203 = v175
		v204 = l5
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	v203 = v200
	v204 = v202
	goto L58
L61:
	;
	if v214 == l2 {
		goto L47
	} else {
		goto L63
	}
L62:
	;
	goto L47
L63:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v229 = v214
	goto L64
L64:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227+v241)), 0, 1))))
	if v212 != v243 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v249 = v229 + int32(1)
	v250 = F_my_wildcmp_8bit_impl(m, l0, v249, l2, v203+v206, l4, l5, l6, l7, l8+v206)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L3
	} else {
		goto L70
	}
L66:
	;
	v246 = v229 + int32(1)
	if v246 != l2 {
		v229 = v246
		goto L64
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	goto L65
L69:
	;
	goto L47
L70:
	;
	if v250 <= int32(0) {
		v280 = v250
		goto L6
	} else {
		goto L71
	}
L71:
	;
	if v249 != l2 {
		v214 = v249
		goto L61
	} else {
		goto L72
	}
L72:
	;
	goto L62
}
func F_my_wildcmp_uca(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_uca_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_utf8mb4_general_as_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v145 int32
	_ = v145
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v244 int32
	_ = v244
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v282 int32
	_ = v282
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v377 int32
	_ = v377
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v415 int32
	_ = v415
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v599 int32
	_ = v599
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v637 int32
	_ = v637
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v734 int32
	_ = v734
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v772 int32
	_ = v772
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v858 int32
	_ = v858
	var v861 int32
	_ = v861
	var v869 int32
	_ = v869
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v907 int32
	_ = v907
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v934 int32
	_ = v934
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v951 int32
	_ = v951
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v1001 int32
	_ = v1001
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1039 int32
	_ = v1039
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1066 int32
	_ = v1066
	var v1074 int32
	_ = v1074
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1095 int32
	_ = v1095
	var v1116 int32
	_ = v1116
	var v1137 int32
	_ = v1137
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1157 int32
	_ = v1157
	var v1161 int32
	_ = v1161
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1187 int32
	_ = v1187
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1212 int32
	_ = v1212
	var v1225 int32
	_ = v1225
	var v1245 int32
	_ = v1245
	var v1247 int32
	_ = v1247
	var v1252 int32
	_ = v1252
	var v1260 int32
	_ = v1260
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1267 int32
	_ = v1267
	var v1273 int32
	_ = v1273
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1292 int32
	_ = v1292
	var v1294 int32
	_ = v1294
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1312 int32
	_ = v1312
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968920, 0, 4)))
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v22 + int32(16)
	return v1312
L2:
	;
	v27 = m.T0[v25].(func(*base.Module, int32) int32)(m, l8)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l3 != l4 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	return int32(0)
L6:
	;
	if v27 != 0 {
		v1312 = int32(1)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	goto L4
L8:
	;
	if v38 == l4 {
		goto L131
	} else {
		goto L132
	}
L9:
	;
	v36 = l1
	v38 = l3
	goto L12
L10:
	;
	v506 = l1
	goto L11
L11:
	;
	v1312 = base.B2i32(v506 != l2)
	goto L1
L12:
	;
	v57 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v38) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v506 = v503
	goto L11
L14:
	;
	if v180 <= int32(0) {
		v1312 = int32(1)
		goto L1
	} else {
		goto L47
	}
L15:
	;
	v180 = int32(-101)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	v65 = v63 & int32(255)
	if int32(0) <= v63 {
		v165 = v65
		v167 = int32(1)
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v180 = v172
	goto L14
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 4))) = v165
	v172 = v167
	goto L18
L20:
	;
	if base.Ui32(v63) < base.Ui32(int32(-62)) {
		v172 = v57
		goto L18
	} else {
		goto L21
	}
L21:
	;
	if base.Ui32(v63) <= base.Ui32(int32(-33)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if base.Ui32(l4) < base.Ui32(v38+int32(2)) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v63) <= base.Ui32(int32(-17)) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v180 = int32(-102)
	goto L14
L26:
	;
	goto L27
L27:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	v81 = (v77 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v81) {
		v172 = v57
		goto L18
	} else {
		goto L28
	}
L28:
	;
	v165 = v65<<(uint(int32(6))%32)&int32(1984) | v81
	v167 = int32(2)
	goto L19
L29:
	;
	if base.Ui32(l4) < base.Ui32(v38+int32(3)) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v63) {
		v172 = v57
		goto L18
	} else {
		goto L38
	}
L32:
	;
	v180 = int32(-103)
	goto L14
L33:
	;
	goto L34
L34:
	;
	v96 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if int32(-65) < v96 {
		v172 = v57
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v99 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if int32(-65) < v99 {
		v172 = v57
		goto L18
	} else {
		goto L36
	}
L36:
	;
	if base.B2i32(v63 == int32(-32))&base.B2i32(base.Ui32(v96) < base.Ui32(int32(-96))) != 0 {
		v172 = v57
		goto L18
	} else {
		goto L37
	}
L37:
	;
	v107 = int32(63)
	v165 = v99&v107 | (v65<<(uint(int32(12))%32)&int32(61440) | v96&v107<<(uint(int32(6))%32))
	v167 = int32(3)
	goto L19
L38:
	;
	if base.Ui32(l4) < base.Ui32(v38+int32(4)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v180 = int32(-104)
	goto L14
L40:
	;
	goto L41
L41:
	;
	v126 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if int32(-65) < v126 {
		v172 = v57
		goto L18
	} else {
		goto L42
	}
L42:
	;
	v129 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if int32(-65) < v129 {
		v172 = v57
		goto L18
	} else {
		goto L43
	}
L43:
	;
	v132 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 3, 1))))
	if int32(-65) < v132 {
		v172 = v57
		goto L18
	} else {
		goto L44
	}
L44:
	;
	if base.B2i32(v63 == int32(-16))&base.B2i32(base.Ui32(v126) < base.Ui32(int32(-112))) != 0 {
		v172 = v57
		goto L18
	} else {
		goto L45
	}
L45:
	;
	if base.B2i32(v63 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v126)) != 0 {
		v172 = v57
		goto L18
	} else {
		goto L46
	}
L46:
	;
	v145 = int32(63)
	v165 = v132&v145 | (v65<<(uint(int32(18))%32)&int32(1835008) | v126&v145<<(uint(int32(12))%32) | v129&v145<<(uint(int32(6))%32))
	v167 = int32(4)
	goto L19
L47:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v183 == l7 {
		goto L8
	} else {
		goto L48
	}
L48:
	;
	v186 = v38 + v180
	v188 = base.B2i32(l5 != v183) | base.B2i32(base.Ui32(l4) <= base.Ui32(v186))
	if v188 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v194 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v186) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	v321 = v186
	goto L51
L51:
	;
	v324 = int32(1)
	v327 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v36) {
		goto L87
	} else {
		goto L88
	}
L52:
	;
	if v317 <= int32(0) {
		v1312 = int32(1)
		goto L1
	} else {
		goto L85
	}
L53:
	;
	v317 = int32(-101)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v200 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 1))))
	v202 = v200 & int32(255)
	if int32(0) <= v200 {
		v302 = v202
		v304 = int32(1)
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v317 = v309
	goto L52
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 4))) = v302
	v309 = v304
	goto L56
L58:
	;
	if base.Ui32(v200) < base.Ui32(int32(-62)) {
		v309 = v194
		goto L56
	} else {
		goto L59
	}
L59:
	;
	if base.Ui32(v200) <= base.Ui32(int32(-33)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if base.Ui32(l4) < base.Ui32(v186+int32(2)) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v200) <= base.Ui32(int32(-17)) {
		goto L67
	} else {
		goto L68
	}
L63:
	;
	v317 = int32(-102)
	goto L52
L64:
	;
	goto L65
L65:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	v218 = (v214 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v218) {
		v309 = v194
		goto L56
	} else {
		goto L66
	}
L66:
	;
	v302 = v202<<(uint(int32(6))%32)&int32(1984) | v218
	v304 = int32(2)
	goto L57
L67:
	;
	if base.Ui32(l4) < base.Ui32(v186+int32(3)) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v200) {
		v309 = v194
		goto L56
	} else {
		goto L76
	}
L70:
	;
	v317 = int32(-103)
	goto L52
L71:
	;
	goto L72
L72:
	;
	v233 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	if int32(-65) < v233 {
		v309 = v194
		goto L56
	} else {
		goto L73
	}
L73:
	;
	v236 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 2, 1))))
	if int32(-65) < v236 {
		v309 = v194
		goto L56
	} else {
		goto L74
	}
L74:
	;
	if base.B2i32(v200 == int32(-32))&base.B2i32(base.Ui32(v233) < base.Ui32(int32(-96))) != 0 {
		v309 = v194
		goto L56
	} else {
		goto L75
	}
L75:
	;
	v244 = int32(63)
	v302 = v236&v244 | (v202<<(uint(int32(12))%32)&int32(61440) | v233&v244<<(uint(int32(6))%32))
	v304 = int32(3)
	goto L57
L76:
	;
	if base.Ui32(l4) < base.Ui32(v186+int32(4)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v317 = int32(-104)
	goto L52
L78:
	;
	goto L79
L79:
	;
	v263 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 1, 1))))
	if int32(-65) < v263 {
		v309 = v194
		goto L56
	} else {
		goto L80
	}
L80:
	;
	v266 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 2, 1))))
	if int32(-65) < v266 {
		v309 = v194
		goto L56
	} else {
		goto L81
	}
L81:
	;
	v269 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 3, 1))))
	if int32(-65) < v269 {
		v309 = v194
		goto L56
	} else {
		goto L82
	}
L82:
	;
	if base.B2i32(v200 == int32(-16))&base.B2i32(base.Ui32(v263) < base.Ui32(int32(-112))) != 0 {
		v309 = v194
		goto L56
	} else {
		goto L83
	}
L83:
	;
	if base.B2i32(v200 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v263)) != 0 {
		v309 = v194
		goto L56
	} else {
		goto L84
	}
L84:
	;
	v282 = int32(63)
	v302 = v269&v282 | (v202<<(uint(int32(18))%32)&int32(1835008) | v263&v282<<(uint(int32(12))%32) | v266&v282<<(uint(int32(6))%32))
	v304 = int32(4)
	goto L57
L85:
	;
	v321 = v186 + v317
	goto L51
L86:
	;
	if v450 <= int32(0) {
		v1312 = v324
		goto L1
	} else {
		goto L119
	}
L87:
	;
	v450 = int32(-101)
	goto L86
L88:
	;
	goto L89
L89:
	;
	v333 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v335 = v333 & int32(255)
	if int32(0) <= v333 {
		v435 = v335
		v437 = int32(1)
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v450 = v442
	goto L86
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(12))), 0, 4))) = v435
	v442 = v437
	goto L90
L92:
	;
	if base.Ui32(v333) < base.Ui32(int32(-62)) {
		v442 = v327
		goto L90
	} else {
		goto L93
	}
L93:
	;
	if base.Ui32(v333) <= base.Ui32(int32(-33)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	if base.Ui32(l2) < base.Ui32(v36+int32(2)) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(v333) <= base.Ui32(int32(-17)) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	v450 = int32(-102)
	goto L86
L98:
	;
	goto L99
L99:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	v351 = (v347 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v351) {
		v442 = v327
		goto L90
	} else {
		goto L100
	}
L100:
	;
	v435 = v335<<(uint(int32(6))%32)&int32(1984) | v351
	v437 = int32(2)
	goto L91
L101:
	;
	if base.Ui32(l2) < base.Ui32(v36+int32(3)) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v333) {
		v442 = v327
		goto L90
	} else {
		goto L110
	}
L104:
	;
	v450 = int32(-103)
	goto L86
L105:
	;
	goto L106
L106:
	;
	v366 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	if int32(-65) < v366 {
		v442 = v327
		goto L90
	} else {
		goto L107
	}
L107:
	;
	v369 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	if int32(-65) < v369 {
		v442 = v327
		goto L90
	} else {
		goto L108
	}
L108:
	;
	if base.B2i32(v333 == int32(-32))&base.B2i32(base.Ui32(v366) < base.Ui32(int32(-96))) != 0 {
		v442 = v327
		goto L90
	} else {
		goto L109
	}
L109:
	;
	v377 = int32(63)
	v435 = v369&v377 | (v335<<(uint(int32(12))%32)&int32(61440) | v366&v377<<(uint(int32(6))%32))
	v437 = int32(3)
	goto L91
L110:
	;
	if base.Ui32(l2) < base.Ui32(v36+int32(4)) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v450 = int32(-104)
	goto L86
L112:
	;
	goto L113
L113:
	;
	v396 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
	if int32(-65) < v396 {
		v442 = v327
		goto L90
	} else {
		goto L114
	}
L114:
	;
	v399 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
	if int32(-65) < v399 {
		v442 = v327
		goto L90
	} else {
		goto L115
	}
L115:
	;
	v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 3, 1))))
	if int32(-65) < v402 {
		v442 = v327
		goto L90
	} else {
		goto L116
	}
L116:
	;
	if base.B2i32(v333 == int32(-16))&base.B2i32(base.Ui32(v396) < base.Ui32(int32(-112))) != 0 {
		v442 = v327
		goto L90
	} else {
		goto L117
	}
L117:
	;
	if base.B2i32(v333 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v396)) != 0 {
		v442 = v327
		goto L90
	} else {
		goto L118
	}
L118:
	;
	v415 = int32(63)
	v435 = v402&v415 | (v335<<(uint(int32(18))%32)&int32(1835008) | v396&v415<<(uint(int32(12))%32) | v399&v415<<(uint(int32(6))%32))
	v437 = int32(4)
	goto L91
L119:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v188&base.B2i32(v453 == l6) == int32(0) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	if base.Ui32(v460) < base.Ui32(v458) {
		v477 = v458
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	v503 = v36 + v450
	if v321 != l4 {
		v36 = v503
		v38 = v321
		goto L12
	} else {
		goto L130
	}
L123:
	;
	if base.Ui32(v460) < base.Ui32(v453) {
		v495 = v453
		goto L126
	} else {
		goto L127
	}
L124:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 4, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+int32(base.Ui32(v458)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v468 == int32(0) {
		v477 = v458
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468+v458&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v477 = v476
	goto L123
L126:
	;
	if v495 != v477 {
		v1312 = v324
		goto L1
	} else {
		goto L129
	}
L127:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 4, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480+int32(base.Ui32(v453)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v486 == int32(0) {
		v495 = v453
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+v453&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v495 = v494
	goto L126
L129:
	;
	goto L122
L130:
	;
	goto L13
L131:
	;
	v1312 = int32(0)
	goto L1
L132:
	;
	goto L133
L133:
	;
	v528 = v36
	v530 = v38
	goto L135
L134:
	;
	if v528 == l2 {
		goto L211
	} else {
		goto L212
	}
L135:
	;
	v549 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v530) {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v1312 = int32(0)
	goto L1
L137:
	;
	if v672 <= int32(0) {
		v1312 = int32(1)
		goto L1
	} else {
		goto L170
	}
L138:
	;
	v672 = int32(-101)
	goto L137
L139:
	;
	goto L140
L140:
	;
	v555 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	v557 = v555 & int32(255)
	if int32(0) <= v555 {
		v657 = v557
		v659 = int32(1)
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v672 = v664
	goto L137
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 4))) = v657
	v664 = v659
	goto L141
L143:
	;
	if base.Ui32(v555) < base.Ui32(int32(-62)) {
		v664 = v549
		goto L141
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(v555) <= base.Ui32(int32(-33)) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	if base.Ui32(l4) < base.Ui32(v530+int32(2)) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	if base.Ui32(v555) <= base.Ui32(int32(-17)) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	v672 = int32(-102)
	goto L137
L149:
	;
	goto L150
L150:
	;
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	v573 = (v569 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v573) {
		v664 = v549
		goto L141
	} else {
		goto L151
	}
L151:
	;
	v657 = v557<<(uint(int32(6))%32)&int32(1984) | v573
	v659 = int32(2)
	goto L142
L152:
	;
	if base.Ui32(l4) < base.Ui32(v530+int32(3)) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L154
L154:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v555) {
		v664 = v549
		goto L141
	} else {
		goto L161
	}
L155:
	;
	v672 = int32(-103)
	goto L137
L156:
	;
	goto L157
L157:
	;
	v588 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	if int32(-65) < v588 {
		v664 = v549
		goto L141
	} else {
		goto L158
	}
L158:
	;
	v591 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 2, 1))))
	if int32(-65) < v591 {
		v664 = v549
		goto L141
	} else {
		goto L159
	}
L159:
	;
	if base.B2i32(v555 == int32(-32))&base.B2i32(base.Ui32(v588) < base.Ui32(int32(-96))) != 0 {
		v664 = v549
		goto L141
	} else {
		goto L160
	}
L160:
	;
	v599 = int32(63)
	v657 = v591&v599 | (v557<<(uint(int32(12))%32)&int32(61440) | v588&v599<<(uint(int32(6))%32))
	v659 = int32(3)
	goto L142
L161:
	;
	if base.Ui32(l4) < base.Ui32(v530+int32(4)) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v672 = int32(-104)
	goto L137
L163:
	;
	goto L164
L164:
	;
	v618 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	if int32(-65) < v618 {
		v664 = v549
		goto L141
	} else {
		goto L165
	}
L165:
	;
	v621 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 2, 1))))
	if int32(-65) < v621 {
		v664 = v549
		goto L141
	} else {
		goto L166
	}
L166:
	;
	v624 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 3, 1))))
	if int32(-65) < v624 {
		v664 = v549
		goto L141
	} else {
		goto L167
	}
L167:
	;
	if base.B2i32(v555 == int32(-16))&base.B2i32(base.Ui32(v618) < base.Ui32(int32(-112))) != 0 {
		v664 = v549
		goto L141
	} else {
		goto L168
	}
L168:
	;
	if base.B2i32(v555 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v618)) != 0 {
		v664 = v549
		goto L141
	} else {
		goto L169
	}
L169:
	;
	v637 = int32(63)
	v657 = v624&v637 | (v557<<(uint(int32(18))%32)&int32(1835008) | v618&v637<<(uint(int32(12))%32) | v621&v637<<(uint(int32(6))%32))
	v659 = int32(4)
	goto L142
L170:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if l7 == v675 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v677 = v530 + v672
	if v677 != l4 {
		v530 = v677
		goto L135
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	if l6 != v675 {
		goto L134
	} else {
		goto L175
	}
L174:
	;
	v1312 = int32(0)
	goto L1
L175:
	;
	v684 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v528) {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v807 <= int32(0) {
		v1312 = int32(1)
		goto L1
	} else {
		goto L209
	}
L177:
	;
	v807 = int32(-101)
	goto L176
L178:
	;
	goto L179
L179:
	;
	v690 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 1))))
	v692 = v690 & int32(255)
	if int32(0) <= v690 {
		v792 = v692
		v794 = int32(1)
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v807 = v799
	goto L176
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(12))), 0, 4))) = v792
	v799 = v794
	goto L180
L182:
	;
	if base.Ui32(v690) < base.Ui32(int32(-62)) {
		v799 = v684
		goto L180
	} else {
		goto L183
	}
L183:
	;
	if base.Ui32(v690) <= base.Ui32(int32(-33)) {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	if base.Ui32(l2) < base.Ui32(v528+int32(2)) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	if base.Ui32(v690) <= base.Ui32(int32(-17)) {
		goto L191
	} else {
		goto L192
	}
L187:
	;
	v807 = int32(-102)
	goto L176
L188:
	;
	goto L189
L189:
	;
	v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))))
	v708 = (v704 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v708) {
		v799 = v684
		goto L180
	} else {
		goto L190
	}
L190:
	;
	v792 = v692<<(uint(int32(6))%32)&int32(1984) | v708
	v794 = int32(2)
	goto L181
L191:
	;
	if base.Ui32(l2) < base.Ui32(v528+int32(3)) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	goto L193
L193:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v690) {
		v799 = v684
		goto L180
	} else {
		goto L200
	}
L194:
	;
	v807 = int32(-103)
	goto L176
L195:
	;
	goto L196
L196:
	;
	v723 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))))
	if int32(-65) < v723 {
		v799 = v684
		goto L180
	} else {
		goto L197
	}
L197:
	;
	v726 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 2, 1))))
	if int32(-65) < v726 {
		v799 = v684
		goto L180
	} else {
		goto L198
	}
L198:
	;
	if base.B2i32(v690 == int32(-32))&base.B2i32(base.Ui32(v723) < base.Ui32(int32(-96))) != 0 {
		v799 = v684
		goto L180
	} else {
		goto L199
	}
L199:
	;
	v734 = int32(63)
	v792 = v726&v734 | (v692<<(uint(int32(12))%32)&int32(61440) | v723&v734<<(uint(int32(6))%32))
	v794 = int32(3)
	goto L181
L200:
	;
	if base.Ui32(l2) < base.Ui32(v528+int32(4)) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v807 = int32(-104)
	goto L176
L202:
	;
	goto L203
L203:
	;
	v753 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 1, 1))))
	if int32(-65) < v753 {
		v799 = v684
		goto L180
	} else {
		goto L204
	}
L204:
	;
	v756 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 2, 1))))
	if int32(-65) < v756 {
		v799 = v684
		goto L180
	} else {
		goto L205
	}
L205:
	;
	v759 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 3, 1))))
	if int32(-65) < v759 {
		v799 = v684
		goto L180
	} else {
		goto L206
	}
L206:
	;
	if base.B2i32(v690 == int32(-16))&base.B2i32(base.Ui32(v753) < base.Ui32(int32(-112))) != 0 {
		v799 = v684
		goto L180
	} else {
		goto L207
	}
L207:
	;
	if base.B2i32(v690 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v753)) != 0 {
		v799 = v684
		goto L180
	} else {
		goto L208
	}
L208:
	;
	v772 = int32(63)
	v792 = v759&v772 | (v692<<(uint(int32(18))%32)&int32(1835008) | v753&v772<<(uint(int32(12))%32) | v756&v772<<(uint(int32(6))%32))
	v794 = int32(4)
	goto L181
L209:
	;
	v811 = v530 + v672
	if v811 != l4 {
		v528 = v528 + v807
		v530 = v811
		goto L135
	} else {
		goto L210
	}
L210:
	;
	goto L136
L211:
	;
	v1312 = int32(-1)
	goto L1
L212:
	;
	goto L213
L213:
	;
	v816 = int32(1)
	v819 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v530) {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	if v942 <= int32(0) {
		v1312 = v816
		goto L1
	} else {
		goto L247
	}
L215:
	;
	v942 = int32(-101)
	goto L214
L216:
	;
	goto L217
L217:
	;
	v825 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 1))))
	v827 = v825 & int32(255)
	if int32(0) <= v825 {
		v927 = v827
		v929 = int32(1)
		goto L219
	} else {
		goto L220
	}
L218:
	;
	v942 = v934
	goto L214
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 4))) = v927
	v934 = v929
	goto L218
L220:
	;
	if base.Ui32(v825) < base.Ui32(int32(-62)) {
		v934 = v819
		goto L218
	} else {
		goto L221
	}
L221:
	;
	if base.Ui32(v825) <= base.Ui32(int32(-33)) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	if base.Ui32(l4) < base.Ui32(v530+int32(2)) {
		goto L225
	} else {
		goto L226
	}
L223:
	;
	goto L224
L224:
	;
	if base.Ui32(v825) <= base.Ui32(int32(-17)) {
		goto L229
	} else {
		goto L230
	}
L225:
	;
	v942 = int32(-102)
	goto L214
L226:
	;
	goto L227
L227:
	;
	v839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	v843 = (v839 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v843) {
		v934 = v819
		goto L218
	} else {
		goto L228
	}
L228:
	;
	v927 = v827<<(uint(int32(6))%32)&int32(1984) | v843
	v929 = int32(2)
	goto L219
L229:
	;
	if base.Ui32(l4) < base.Ui32(v530+int32(3)) {
		goto L232
	} else {
		goto L233
	}
L230:
	;
	goto L231
L231:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v825) {
		v934 = v819
		goto L218
	} else {
		goto L238
	}
L232:
	;
	v942 = int32(-103)
	goto L214
L233:
	;
	goto L234
L234:
	;
	v858 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	if int32(-65) < v858 {
		v934 = v819
		goto L218
	} else {
		goto L235
	}
L235:
	;
	v861 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 2, 1))))
	if int32(-65) < v861 {
		v934 = v819
		goto L218
	} else {
		goto L236
	}
L236:
	;
	if base.B2i32(v825 == int32(-32))&base.B2i32(base.Ui32(v858) < base.Ui32(int32(-96))) != 0 {
		v934 = v819
		goto L218
	} else {
		goto L237
	}
L237:
	;
	v869 = int32(63)
	v927 = v861&v869 | (v827<<(uint(int32(12))%32)&int32(61440) | v858&v869<<(uint(int32(6))%32))
	v929 = int32(3)
	goto L219
L238:
	;
	if base.Ui32(l4) < base.Ui32(v530+int32(4)) {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v942 = int32(-104)
	goto L214
L240:
	;
	goto L241
L241:
	;
	v888 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 1, 1))))
	if int32(-65) < v888 {
		v934 = v819
		goto L218
	} else {
		goto L242
	}
L242:
	;
	v891 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 2, 1))))
	if int32(-65) < v891 {
		v934 = v819
		goto L218
	} else {
		goto L243
	}
L243:
	;
	v894 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 3, 1))))
	if int32(-65) < v894 {
		v934 = v819
		goto L218
	} else {
		goto L244
	}
L244:
	;
	if base.B2i32(v825 == int32(-16))&base.B2i32(base.Ui32(v888) < base.Ui32(int32(-112))) != 0 {
		v934 = v819
		goto L218
	} else {
		goto L245
	}
L245:
	;
	if base.B2i32(v825 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v888)) != 0 {
		v934 = v819
		goto L218
	} else {
		goto L246
	}
L246:
	;
	v907 = int32(63)
	v927 = v894&v907 | (v827<<(uint(int32(18))%32)&int32(1835008) | v888&v907<<(uint(int32(12))%32) | v891&v907<<(uint(int32(6))%32))
	v929 = int32(4)
	goto L219
L247:
	;
	v945 = v530 + v942
	v946 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	if v946 != l5 {
		v1080 = v946
		v1081 = v945
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v1095 = v528
	goto L285
L249:
	;
	if base.Ui32(l4) <= base.Ui32(v945) {
		v1080 = v946
		v1081 = v945
		goto L248
	} else {
		goto L250
	}
L250:
	;
	v951 = int32(0)
	if base.Ui32(l4) <= base.Ui32(v945) {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	if v1074 <= int32(0) {
		v1312 = v816
		goto L1
	} else {
		goto L284
	}
L252:
	;
	v1074 = int32(-101)
	goto L251
L253:
	;
	goto L254
L254:
	;
	v957 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 0, 1))))
	v959 = v957 & int32(255)
	if int32(0) <= v957 {
		v1059 = v959
		v1061 = int32(1)
		goto L256
	} else {
		goto L257
	}
L255:
	;
	v1074 = v1066
	goto L251
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(8))), 0, 4))) = v1059
	v1066 = v1061
	goto L255
L257:
	;
	if base.Ui32(v957) < base.Ui32(int32(-62)) {
		v1066 = v951
		goto L255
	} else {
		goto L258
	}
L258:
	;
	if base.Ui32(v957) <= base.Ui32(int32(-33)) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	if base.Ui32(l4) < base.Ui32(v945+int32(2)) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	goto L261
L261:
	;
	if base.Ui32(v957) <= base.Ui32(int32(-17)) {
		goto L266
	} else {
		goto L267
	}
L262:
	;
	v1074 = int32(-102)
	goto L251
L263:
	;
	goto L264
L264:
	;
	v971 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 1, 1))))
	v975 = (v971 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v975) {
		v1066 = v951
		goto L255
	} else {
		goto L265
	}
L265:
	;
	v1059 = v959<<(uint(int32(6))%32)&int32(1984) | v975
	v1061 = int32(2)
	goto L256
L266:
	;
	if base.Ui32(l4) < base.Ui32(v945+int32(3)) {
		goto L269
	} else {
		goto L270
	}
L267:
	;
	goto L268
L268:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v957) {
		v1066 = v951
		goto L255
	} else {
		goto L275
	}
L269:
	;
	v1074 = int32(-103)
	goto L251
L270:
	;
	goto L271
L271:
	;
	v990 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 1, 1))))
	if int32(-65) < v990 {
		v1066 = v951
		goto L255
	} else {
		goto L272
	}
L272:
	;
	v993 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 2, 1))))
	if int32(-65) < v993 {
		v1066 = v951
		goto L255
	} else {
		goto L273
	}
L273:
	;
	if base.B2i32(v957 == int32(-32))&base.B2i32(base.Ui32(v990) < base.Ui32(int32(-96))) != 0 {
		v1066 = v951
		goto L255
	} else {
		goto L274
	}
L274:
	;
	v1001 = int32(63)
	v1059 = v993&v1001 | (v959<<(uint(int32(12))%32)&int32(61440) | v990&v1001<<(uint(int32(6))%32))
	v1061 = int32(3)
	goto L256
L275:
	;
	if base.Ui32(l4) < base.Ui32(v945+int32(4)) {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v1074 = int32(-104)
	goto L251
L277:
	;
	goto L278
L278:
	;
	v1020 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 1, 1))))
	if int32(-65) < v1020 {
		v1066 = v951
		goto L255
	} else {
		goto L279
	}
L279:
	;
	v1023 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 2, 1))))
	if int32(-65) < v1023 {
		v1066 = v951
		goto L255
	} else {
		goto L280
	}
L280:
	;
	v1026 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 3, 1))))
	if int32(-65) < v1026 {
		v1066 = v951
		goto L255
	} else {
		goto L281
	}
L281:
	;
	if base.B2i32(v957 == int32(-16))&base.B2i32(base.Ui32(v1020) < base.Ui32(int32(-112))) != 0 {
		v1066 = v951
		goto L255
	} else {
		goto L282
	}
L282:
	;
	if base.B2i32(v957 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v1020)) != 0 {
		v1066 = v951
		goto L255
	} else {
		goto L283
	}
L283:
	;
	v1039 = int32(63)
	v1059 = v1026&v1039 | (v959<<(uint(int32(18))%32)&int32(1835008) | v1020&v1039<<(uint(int32(12))%32) | v1023&v1039<<(uint(int32(6))%32))
	v1061 = int32(4)
	goto L256
L284:
	;
	v1078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v1080 = v1078
	v1081 = v1074 + v945
	goto L248
L285:
	;
	if v1095 == l2 {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	v1312 = v1298
	goto L1
L287:
	;
	v1312 = int32(-1)
	goto L1
L288:
	;
	goto L289
L289:
	;
	v1116 = v1095
	goto L291
L290:
	;
	v1298 = F_my_wildcmp_utf8mb4_general_as_ci_impl(m, l0, v1284, l2, v1081, l4, l5, l6, l7, l8+int32(1))
	mBase = m.M
	v1299 = m.ExcPending
	if v1299 != 0 {
		goto L5
	} else {
		goto L335
	}
L291:
	;
	v1137 = int32(0)
	if base.Ui32(l2) <= base.Ui32(v1116) {
		goto L294
	} else {
		goto L295
	}
L292:
	;
	v1312 = int32(-1)
	goto L1
L293:
	;
	if v1260 <= int32(0) {
		v1312 = int32(1)
		goto L1
	} else {
		goto L326
	}
L294:
	;
	v1260 = int32(-101)
	goto L293
L295:
	;
	goto L296
L296:
	;
	v1143 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 1))))
	v1145 = v1143 & int32(255)
	if int32(0) <= v1143 {
		v1245 = v1145
		v1247 = int32(1)
		goto L298
	} else {
		goto L299
	}
L297:
	;
	v1260 = v1252
	goto L293
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(12))), 0, 4))) = v1245
	v1252 = v1247
	goto L297
L299:
	;
	if base.Ui32(v1143) < base.Ui32(int32(-62)) {
		v1252 = v1137
		goto L297
	} else {
		goto L300
	}
L300:
	;
	if base.Ui32(v1143) <= base.Ui32(int32(-33)) {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	if base.Ui32(l2) < base.Ui32(v1116+int32(2)) {
		goto L304
	} else {
		goto L305
	}
L302:
	;
	goto L303
L303:
	;
	if base.Ui32(v1143) <= base.Ui32(int32(-17)) {
		goto L308
	} else {
		goto L309
	}
L304:
	;
	v1260 = int32(-102)
	goto L293
L305:
	;
	goto L306
L306:
	;
	v1157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 1, 1))))
	v1161 = (v1157 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v1161) {
		v1252 = v1137
		goto L297
	} else {
		goto L307
	}
L307:
	;
	v1245 = v1145<<(uint(int32(6))%32)&int32(1984) | v1161
	v1247 = int32(2)
	goto L298
L308:
	;
	if base.Ui32(l2) < base.Ui32(v1116+int32(3)) {
		goto L311
	} else {
		goto L312
	}
L309:
	;
	goto L310
L310:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v1143) {
		v1252 = v1137
		goto L297
	} else {
		goto L317
	}
L311:
	;
	v1260 = int32(-103)
	goto L293
L312:
	;
	goto L313
L313:
	;
	v1176 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 1, 1))))
	if int32(-65) < v1176 {
		v1252 = v1137
		goto L297
	} else {
		goto L314
	}
L314:
	;
	v1179 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 2, 1))))
	if int32(-65) < v1179 {
		v1252 = v1137
		goto L297
	} else {
		goto L315
	}
L315:
	;
	if base.B2i32(v1143 == int32(-32))&base.B2i32(base.Ui32(v1176) < base.Ui32(int32(-96))) != 0 {
		v1252 = v1137
		goto L297
	} else {
		goto L316
	}
L316:
	;
	v1187 = int32(63)
	v1245 = v1179&v1187 | (v1145<<(uint(int32(12))%32)&int32(61440) | v1176&v1187<<(uint(int32(6))%32))
	v1247 = int32(3)
	goto L298
L317:
	;
	if base.Ui32(l2) < base.Ui32(v1116+int32(4)) {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1260 = int32(-104)
	goto L293
L319:
	;
	goto L320
L320:
	;
	v1206 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 1, 1))))
	if int32(-65) < v1206 {
		v1252 = v1137
		goto L297
	} else {
		goto L321
	}
L321:
	;
	v1209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 2, 1))))
	if int32(-65) < v1209 {
		v1252 = v1137
		goto L297
	} else {
		goto L322
	}
L322:
	;
	v1212 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 3, 1))))
	if int32(-65) < v1212 {
		v1252 = v1137
		goto L297
	} else {
		goto L323
	}
L323:
	;
	if base.B2i32(v1143 == int32(-16))&base.B2i32(base.Ui32(v1206) < base.Ui32(int32(-112))) != 0 {
		v1252 = v1137
		goto L297
	} else {
		goto L324
	}
L324:
	;
	if base.B2i32(v1143 == int32(-12))&base.B2i32(base.Ui32(int32(-113)) < base.Ui32(v1206)) != 0 {
		v1252 = v1137
		goto L297
	} else {
		goto L325
	}
L325:
	;
	v1225 = int32(63)
	v1245 = v1212&v1225 | (v1145<<(uint(int32(18))%32)&int32(1835008) | v1206&v1225<<(uint(int32(12))%32) | v1209&v1225<<(uint(int32(6))%32))
	v1247 = int32(4)
	goto L298
L326:
	;
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(68))), 0, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 4)))
	if base.Ui32(v1265) < base.Ui32(v1263) {
		v1282 = v1263
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1284 = v1116 + v1260
	if base.Ui32(v1265) < base.Ui32(v1080) {
		v1294 = v1080
		goto L330
	} else {
		goto L331
	}
L328:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 4, 4)))
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1267+int32(base.Ui32(v1263)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v1273 == int32(0) {
		v1282 = v1263
		goto L327
	} else {
		goto L329
	}
L329:
	;
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273+v1263&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v1282 = v1281
	goto L327
L330:
	;
	if v1294 == v1282 {
		goto L290
	} else {
		goto L333
	}
L331:
	;
	v1286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 4, 4)))
	v1288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286+int32(base.Ui32(v1080)>>(uint(int32(8))%32))<<(uint(int32(2))%32))), 0, 4)))
	if v1288 == int32(0) {
		v1294 = v1080
		goto L330
	} else {
		goto L332
	}
L332:
	;
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288+v1080&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	v1294 = v1292
	goto L330
L333:
	;
	if v1284 != l2 {
		v1116 = v1284
		goto L291
	} else {
		goto L334
	}
L334:
	;
	goto L292
L335:
	;
	if int32(0) < v1298 {
		v1095 = v1284
		goto L285
	} else {
		goto L336
	}
L336:
	;
	goto L286
}
