package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_EC_KEY_print_fp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(2112)
	m.G0 = v12
	if l0 == v4 {
		v344 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(2112)
	return v344
L2:
	;
	if l1 == int32(0) {
		v344 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 < int32(0) {
		v344 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v20 == int32(0) {
		v344 = v4
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v23 < int32(0) {
		v344 = v4
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v27 = v12 + int32(48)
	if v27 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v40 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v40 = int32(-98)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v31 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v31
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 1))) = uint8(v31)
	v37 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2, 2))) = uint16(v37)
	v40 = v31
	goto L7
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45*int32(52)+int32(18537440))), 24, 4)))
	v52 = F_sp_read_radix(m, v12+int32(48), v50, int32(16))
	mBase = m.M
	if v52 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v138 = v40
	goto L13
L13:
	;
	if v138 <= int32(0) {
		v344 = v4
		goto L1
	} else {
		goto L45
	}
L14:
	;
	v56 = v12 + int32(48)
	if v56 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v115 = v52
	goto L16
L16:
	;
	v117 = v12 + int32(48)
	if v117 != 0 {
		goto L39
	} else {
		goto L40
	}
L17:
	;
	v115 = v114
	goto L16
L18:
	;
	v114 = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))))
	if v63 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v114 = int32(0)
	goto L17
L22:
	;
	goto L23
L23:
	;
	v76 = v63<<(uint(int32(2))%32) + v56 + int32(4)
	v78 = v63 << (uint(int32(5)) % 32)
	v79 = v63 + int32(1)
	goto L25
L24:
	;
	if base.Ui32(v80) <= base.Ui32(int32(65535)) {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	if v80 != 0 {
		goto L24
	} else {
		goto L27
	}
L26:
	;
	v114 = int32(0)
	goto L17
L27:
	;
	v86 = v79 - int32(1)
	if int32(2) <= v86 {
		v76 = v76 - int32(4)
		v78 = v78 - int32(32)
		v79 = v86
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v114 = v78 - base.I32_clz(v80)
	goto L17
L30:
	;
	goto L31
L31:
	;
	if int32(0) <= v80 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v97 = v80
	v98 = v78
	goto L35
L33:
	;
	v108 = v78
	goto L34
L34:
	;
	v114 = v108
	goto L17
L35:
	;
	v100 = int32(1)
	v101 = v98 - v100
	v103 = v97 << (uint(v100) % 32)
	if int32(0) <= v103 {
		v97 = v103
		v98 = v101
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v108 = v101
	goto L34
L37:
	;
	goto L36
L38:
	;
	v138 = v115
	goto L13
L39:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))))
	if v119 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	goto L38
L42:
	;
	v131 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 2))) = uint16(v131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v131
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 1))) = uint8(v131)
	goto L41
L43:
	;
	v123 = v119 << (uint(int32(2)) % 32)
	if v123 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	base.MemoryFill(m, v12+int32(56), int32(0), v123)
	goto L42
L45:
	;
	v141 = int32(0)
	if v141 < v138 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v144 = v138
	goto L48
L47:
	;
	v144 = v141
	goto L48
L48:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v145 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = int32(8953159)
	v172 = F_fprintf(m, l0, int32(8951207), v12+int32(32))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	v161 = int32(0)
	v163 = int32(8417017)
	goto L49
L51:
	;
	v148 = int32(1)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	if v150 == int32(0) {
		v161 = v148
		v163 = int32(8417005)
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 2))))
	if v153 == int32(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v161 = v148
	v163 = int32(8417005)
	goto L49
L54:
	;
	return int32(0)
L55:
	;
	if v161 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v190 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L57:
	;
	v186 = int32(0)
	if v172 < v186 {
		v344 = v186
		goto L1
	} else {
		goto L62
	}
L58:
	;
	v178 = int32(0)
	if v172 < v178 {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v183 = F_pk_bn_field_print_fp(m, l0, l2, int32(8423669), v182)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L54
	} else {
		goto L60
	}
L60:
	;
	if v183 != 0 {
		v189 = v178
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v344 = v178
	goto L1
L62:
	;
	v189 = v186
	goto L56
L63:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v237 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L64:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 17, 1))))
	if v193 == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v196 == int32(0) {
		v344 = v189
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v200 = int32(0)
	v203 = F_wolfSSL_EC_POINT_point2oct(m, v196, v190, int32(4), v200, v200, v200)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L54
	} else {
		goto L67
	}
L67:
	;
	if v203 == int32(0) {
		v344 = v189
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v207 = F_wolfSSL_Malloc(m, v203)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L54
	} else {
		goto L69
	}
L69:
	;
	if v207 == int32(0) {
		v344 = v189
		goto L1
	} else {
		goto L70
	}
L70:
	;
	v213 = F_wolfSSL_EC_POINT_point2oct(m, v196, v190, int32(4), v207, v203, int32(0))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L54
	} else {
		goto L71
	}
L71:
	;
	if v213 != v203 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	F_wolfSSL_Free(m, v207)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L54
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v219 = F_wolfSSL_BN_bin2bn(m, v207, v203, int32(0))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L54
	} else {
		goto L76
	}
L75:
	;
	v344 = v189
	goto L1
L76:
	;
	F_wolfSSL_Free(m, v207)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L54
	} else {
		goto L77
	}
L77:
	;
	if v219 == int32(0) {
		v344 = v189
		goto L1
	} else {
		goto L78
	}
L78:
	;
	v226 = F_pk_bn_field_print_fp(m, l0, l2, int32(8707613), v219)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L54
	} else {
		goto L79
	}
L79:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 4)))
	F_wolfSSL_Free(m, v219)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L54
	} else {
		goto L80
	}
L80:
	;
	if v226 == int32(0) {
		v344 = v189
		goto L1
	} else {
		goto L81
	}
L81:
	;
	goto L63
L82:
	;
	v344 = int32(1)
	goto L1
L83:
	;
	goto L84
L84:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 4, 4)))
	if v242 <= int32(0) {
		v344 = int32(1)
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v250 = int32(-2160)
	goto L89
L86:
	;
	v290 = int32(0)
	switch v242 - int32(708) {
	case 0:
		goto L107
	case 1:
		v312 = int32(8821804)
		v313 = v290
		goto L100
	case 2:
		goto L113
	case 3:
		goto L106
	case 4:
		goto L105
	case 5:
		goto L111
	case 6:
		goto L104
	case 7:
		goto L109
	case 8:
		goto L108
	default:
		goto L114
	}
L87:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531592))), 16, 4)))
	v288 = v287
	goto L86
L88:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531572))), 16, 4)))
	v288 = v284
	goto L86
L89:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531552))), 0, 4)))
	if v242 == v257 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531612))), 16, 4)))
	v288 = v281
	goto L86
L91:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531552))), 16, 4)))
	v288 = v261
	goto L86
L92:
	;
	goto L93
L93:
	;
	v262 = int32(0)
	if v250 == v262 {
		v288 = v262
		goto L86
	} else {
		goto L94
	}
L94:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531572))), 0, 4)))
	if v267 == v242 {
		goto L88
	} else {
		goto L95
	}
L95:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531592))), 0, 4)))
	if v271 == v242 {
		goto L87
	} else {
		goto L96
	}
L96:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250+int32(18531612))), 0, 4)))
	if v242 != v275 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v250 = v250 + int32(80)
	goto L89
L98:
	;
	goto L99
L99:
	;
	goto L90
L100:
	;
	if v288 != 0 {
		goto L117
	} else {
		goto L118
	}
L101:
	;
	v312 = int32(8817869)
	v313 = v290
	goto L100
L102:
	;
	v312 = int32(8814553)
	v313 = v290
	goto L100
L103:
	;
	v312 = int32(8812365)
	v313 = v290
	goto L100
L104:
	;
	v312 = int32(8812359)
	v313 = v290
	goto L100
L105:
	;
	v312 = int32(8814964)
	v313 = v290
	goto L100
L106:
	;
	v312 = int32(8817521)
	v313 = v290
	goto L100
L107:
	;
	v312 = int32(8821810)
	v313 = v290
	goto L100
L108:
	;
	v312 = int32(8819772)
	v313 = v290
	goto L100
L109:
	;
	v312 = int32(8814547)
	v313 = v290
	goto L100
L110:
	;
	v312 = int32(8812353)
	v313 = v290
	goto L100
L111:
	;
	v312 = int32(8814958)
	v313 = v290
	goto L100
L112:
	;
	v312 = int32(8817515)
	v313 = v290
	goto L100
L113:
	;
	v312 = int32(8818223)
	v313 = v290
	goto L100
L114:
	;
	switch v242 - int32(927) {
	case 0:
		goto L103
	case 1, 2, 3, 5:
		goto L115
	case 4:
		goto L102
	case 6:
		goto L101
	default:
		goto L116
	}
L115:
	;
	v312 = int32(0)
	v313 = int32(1)
	goto L100
L116:
	;
	switch v242 - int32(409) {
	case 0:
		goto L112
	default:
		goto L115
	case 6:
		goto L110
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v288
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = int32(8953159)
	v321 = F_fprintf(m, l0, int32(8936283), v12+int32(16))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L54
	} else {
		goto L120
	}
L118:
	;
	v328 = int32(1)
	goto L119
L119:
	;
	if v313 != 0 {
		v344 = v328
		goto L1
	} else {
		goto L121
	}
L120:
	;
	v328 = int32(base.Ui32(v321^int32(-1)) >> (uint(int32(31)) % 32))
	goto L119
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(8953159)
	v335 = F_fprintf(m, l0, int32(8936264), v12)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L54
	} else {
		goto L122
	}
L122:
	;
	if int32(0) <= v335 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v339 = v328
	goto L125
L124:
	;
	v339 = int32(0)
	goto L125
L125:
	;
	v344 = v339
	goto L1
}
func F_wolfSSL_EC_KEY_set_public_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v215 int32
	_ = v215
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	v3 = int32(0)
	if l0 == v3 {
		v445 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v445
L2:
	;
	if l1 == int32(0) {
		v445 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v10 == int32(0) {
		v445 = v3
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v13 == int32(0) {
		v445 = v3
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v16&int32(1) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v21 = int32(0)
	v27 = int32(-1)
	if l0 == v21 {
		v131 = v27
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v136 = v13
	goto L8
L8:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v137 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L9:
	;
	if v131 != int32(1) {
		v445 = v3
		goto L1
	} else {
		goto L45
	}
L10:
	;
	goto L9
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v30 == int32(0) {
		v131 = v27
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v33 == int32(0) {
		v131 = v27
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v36 < int32(0) {
		v120 = v27
		v121 = v21
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v125 = v122&int32(254) | v121
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v125)
	v131 = v120
	goto L10
L15:
	;
	v39 = F_wc_ecc_is_valid_idx(m, v36)
	mBase = m.M
	if v39 == int32(0) {
		v120 = v27
		v121 = v21
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v43
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v45*int32(52) + int32(18537440)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v51 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	if v52 == int32(0) {
		v120 = v27
		v121 = v21
		goto L14
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v95 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v55 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v84 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 1))) = uint8(v84)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
	v90 = F_wc_ecc_copy_point(m, v87, v30+int32(24))
	mBase = m.M
	if v90 != 0 {
		v120 = v27
		v121 = v21
		goto L14
	} else {
		goto L36
	}
L22:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 1))) = uint8(v81)
	v120 = v27
	v121 = v21
	goto L14
L23:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v61 != 0 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v59 = F_sp_copy(m, v56, v52)
	mBase = m.M
	if v59 != 0 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	if v62 == int32(0) {
		goto L22
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	if v69 == int32(0) {
		goto L21
	} else {
		goto L33
	}
L31:
	;
	v67 = F_sp_copy(m, v62, v52+int32(2060))
	mBase = m.M
	if v67 != 0 {
		goto L22
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v72 == int32(0) {
		goto L22
	} else {
		goto L34
	}
L34:
	;
	v77 = F_sp_copy(m, v72, v52+int32(4120))
	mBase = m.M
	if v77 == int32(0) {
		goto L21
	} else {
		goto L35
	}
L35:
	;
	goto L22
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(1)
	goto L19
L37:
	;
	v115 = int32(1)
	v120 = v115
	v121 = v115
	goto L14
L38:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	if v98 == int32(0) {
		v120 = v27
		v121 = v21
		goto L14
	} else {
		goto L39
	}
L39:
	;
	v102 = v30 + int32(6208)
	v103 = F_sp_copy(m, v98, v102)
	mBase = m.M
	if v103 != 0 {
		v120 = v27
		v121 = v21
		goto L14
	} else {
		goto L40
	}
L40:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))))
	if v104 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	if v51 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(2)
	goto L37
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = int32(3)
	v111 = int32(1)
	v120 = v111
	v121 = v111
	goto L14
L45:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v136 = v135
	goto L8
L46:
	;
	if v136 == int32(0) {
		v445 = v3
		goto L1
	} else {
		goto L49
	}
L47:
	;
	v291 = v136
	goto L48
L48:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 12, 4)))
	if v293 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L49:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v142 != 0 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	v287 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v287)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v291 = v289
	goto L48
L51:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v282)
	return v282
L52:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 4, 4)))
	if v143 == int32(0) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v186 != 0 {
		goto L73
	} else {
		goto L74
	}
L55:
	;
	v146 = int32(0)
	v155 = base.B2i32(v143 == v146) | base.B2i32(v136 == v146)
	if v155 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v183 != 0 {
		goto L51
	} else {
		goto L72
	}
L57:
	;
	v156 = int32(-98)
	goto L59
L58:
	;
	v156 = v146
	goto L59
L59:
	;
	v158 = base.B2i32(v143 == v136)
	if v143 == v136 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v159 = v156
	goto L62
L61:
	;
	v159 = int32(-98)
	goto L62
L62:
	;
	if v143 == v136 {
		v183 = v159
		goto L63
	} else {
		goto L64
	}
L63:
	;
	goto L56
L64:
	;
	if v155 != 0 {
		v183 = v159
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v161 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))))
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 2, 2))))
	if base.Ui32(v162) < base.Ui32(v161) {
		v183 = int32(-98)
		goto L63
	} else {
		goto L66
	}
L66:
	;
	if v161 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))) = uint16(v178)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 1))) = uint8(v180)
	v183 = int32(0)
	goto L63
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 4))) = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v169 = v161 << (uint(int32(2)) % 32)
	if v169 == int32(0) {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v172 = int32(8)
	base.MemoryCopy(m, v136+v172, v143+v172, v169)
	goto L67
L72:
	;
	goto L54
L73:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 4, 4)))
	if v187 == int32(0) {
		goto L51
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v232 == int32(0) {
		goto L50
	} else {
		goto L94
	}
L76:
	;
	v191 = v136 + int32(2060)
	v192 = int32(0)
	v201 = base.B2i32(v187 == v192) | base.B2i32(v191 == v192)
	if v201 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	if v229 != 0 {
		goto L51
	} else {
		goto L93
	}
L78:
	;
	v202 = int32(-98)
	goto L80
L79:
	;
	v202 = v192
	goto L80
L80:
	;
	v204 = base.B2i32(v187 == v191)
	if v187 == v191 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v205 = v202
	goto L83
L82:
	;
	v205 = int32(-98)
	goto L83
L83:
	;
	if v187 == v191 {
		v229 = v205
		goto L84
	} else {
		goto L85
	}
L84:
	;
	goto L77
L85:
	;
	if v201 != 0 {
		v229 = v205
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))))
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 2, 2))))
	if base.Ui32(v208) < base.Ui32(v207) {
		v229 = int32(-98)
		goto L84
	} else {
		goto L87
	}
L87:
	;
	if v207 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v224 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 2))) = uint16(v224)
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 1))) = uint8(v226)
	v229 = int32(0)
	goto L84
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4))) = int32(0)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v215 = v207 << (uint(int32(2)) % 32)
	if v215 == int32(0) {
		goto L88
	} else {
		goto L92
	}
L92:
	;
	base.MemoryCopy(m, v136+int32(2068), v187+int32(8), v215)
	goto L88
L93:
	;
	goto L75
L94:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	if v235 == int32(0) {
		goto L51
	} else {
		goto L95
	}
L95:
	;
	v239 = v136 + int32(4120)
	v240 = int32(0)
	v249 = base.B2i32(v235 == v240) | base.B2i32(v239 == v240)
	if v249 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	if v277 == int32(0) {
		goto L50
	} else {
		goto L112
	}
L97:
	;
	v250 = int32(-98)
	goto L99
L98:
	;
	v250 = v240
	goto L99
L99:
	;
	v252 = base.B2i32(v235 == v239)
	if v235 == v239 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v253 = v250
	goto L102
L101:
	;
	v253 = int32(-98)
	goto L102
L102:
	;
	if v235 == v239 {
		v277 = v253
		goto L103
	} else {
		goto L104
	}
L103:
	;
	goto L96
L104:
	;
	if v249 != 0 {
		v277 = v253
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 2))))
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 2, 2))))
	if base.Ui32(v256) < base.Ui32(v255) {
		v277 = int32(-98)
		goto L103
	} else {
		goto L106
	}
L106:
	;
	if v255 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 2))) = uint16(v272)
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 1))) = uint8(v274)
	v277 = int32(0)
	goto L103
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 8, 4))) = int32(0)
	goto L107
L109:
	;
	goto L110
L110:
	;
	v263 = v255 << (uint(int32(2)) % 32)
	if v263 == int32(0) {
		goto L107
	} else {
		goto L111
	}
L111:
	;
	base.MemoryCopy(m, v136+int32(4128), v235+int32(8), v263)
	goto L107
L112:
	;
	goto L51
L113:
	;
	v296 = F_wc_ecc_new_point(m)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	v304 = v293
	goto L115
L115:
	;
	v306 = int32(-170)
	if v291 == int32(0) {
		v322 = v306
		goto L120
	} else {
		goto L121
	}
L116:
	;
	return int32(0)
L117:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 12, 4))) = v296
	if v296 == int32(0) {
		v445 = v3
		goto L1
	} else {
		goto L118
	}
L118:
	;
	v304 = v296
	goto L115
L119:
	;
	if v322 != 0 {
		v445 = v3
		goto L1
	} else {
		goto L125
	}
L120:
	;
	goto L119
L121:
	;
	if v304 == int32(0) {
		v322 = v306
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v311 = F_sp_copy(m, v291, v304)
	mBase = m.M
	if v311 != 0 {
		v322 = v311
		goto L120
	} else {
		goto L123
	}
L123:
	;
	v312 = int32(2060)
	v316 = F_sp_copy(m, v291+v312, v304+v312)
	mBase = m.M
	if v316 != 0 {
		v322 = v316
		goto L120
	} else {
		goto L124
	}
L124:
	;
	v317 = int32(4120)
	v321 = F_sp_copy(m, v291+v317, v304+v317)
	mBase = m.M
	v322 = v321
	goto L120
L125:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v324 = F_ec_point_external_set(m, v323)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L116
	} else {
		goto L126
	}
L126:
	;
	if v324 != int32(1) {
		v445 = v3
		goto L1
	} else {
		goto L127
	}
L127:
	;
	v328 = int32(0)
	v334 = int32(-1)
	if l0 == v328 {
		v438 = v334
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v445 = base.B2i32(v438 == int32(1))
	goto L1
L129:
	;
	goto L128
L130:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v337 == int32(0) {
		v438 = v334
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v340 == int32(0) {
		v438 = v334
		goto L129
	} else {
		goto L132
	}
L132:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	if v343 < int32(0) {
		v427 = v334
		v428 = v328
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v432 = v429&int32(254) | v428
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v432)
	v438 = v427
	goto L129
L134:
	;
	v346 = F_wc_ecc_is_valid_idx(m, v343)
	mBase = m.M
	if v346 == int32(0) {
		v427 = v334
		v428 = v328
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4))) = v350
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 16, 4))) = v352*int32(52) + int32(18537440)
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v358 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 12, 4)))
	if v359 == int32(0) {
		v427 = v334
		v428 = v328
		goto L133
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v402 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L139:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	if v362 != 0 {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	v391 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 16, 1))) = uint8(v391)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 12, 4)))
	v397 = F_wc_ecc_copy_point(m, v394, v337+int32(24))
	mBase = m.M
	if v397 != 0 {
		v427 = v334
		v428 = v328
		goto L133
	} else {
		goto L155
	}
L141:
	;
	v388 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 16, 1))) = uint8(v388)
	v427 = v334
	v428 = v328
	goto L133
L142:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	if v363 == int32(0) {
		goto L141
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 4, 4)))
	if v368 != 0 {
		goto L147
	} else {
		goto L148
	}
L145:
	;
	v366 = F_sp_copy(m, v363, v359)
	mBase = m.M
	if v366 != 0 {
		goto L141
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 4, 4)))
	if v369 == int32(0) {
		goto L141
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
	if v376 == int32(0) {
		goto L140
	} else {
		goto L152
	}
L150:
	;
	v374 = F_sp_copy(m, v369, v359+int32(2060))
	mBase = m.M
	if v374 != 0 {
		goto L141
	} else {
		goto L151
	}
L151:
	;
	goto L149
L152:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 4, 4)))
	if v379 == int32(0) {
		goto L141
	} else {
		goto L153
	}
L153:
	;
	v384 = F_sp_copy(m, v379, v359+int32(4120))
	mBase = m.M
	if v384 == int32(0) {
		goto L140
	} else {
		goto L154
	}
L154:
	;
	goto L141
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4))) = int32(1)
	goto L138
L156:
	;
	v422 = int32(1)
	v427 = v422
	v428 = v422
	goto L133
L157:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 4, 4)))
	if v405 == int32(0) {
		v427 = v334
		v428 = v328
		goto L133
	} else {
		goto L158
	}
L158:
	;
	v409 = v337 + int32(6208)
	v410 = F_sp_copy(m, v405, v409)
	mBase = m.M
	if v410 != 0 {
		v427 = v334
		v428 = v328
		goto L133
	} else {
		goto L159
	}
L159:
	;
	v411 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 2))))
	if v411 == int32(0) {
		goto L156
	} else {
		goto L160
	}
L160:
	;
	if v358 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4))) = int32(2)
	goto L156
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4))) = int32(3)
	v418 = int32(1)
	v427 = v418
	v428 = v418
	goto L133
}
func F_wolfSSL_EC_POINT_get_affine_coordinates_GFp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v375 int32
	_ = v375
	v6 = int32(0)
	if l0 == v6 {
		v375 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v375
L2:
	;
	if l1 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l3 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l2 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v16 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v19 = int32(0)
	if l0 == v19 {
		v62 = v19
		goto L9
	} else {
		goto L10
	}
L7:
	;
	if v70 != 0 {
		v375 = v6
		goto L1
	} else {
		goto L34
	}
L8:
	;
	v64 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v64)
	v70 = v64
	goto L7
L9:
	;
	v70 = v62
	goto L7
L10:
	;
	if l1 == int32(0) {
		v62 = v19
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v24 == int32(0) {
		v62 = v19
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v27 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v54 = v24
	goto L15
L14:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v28 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v55 = F_wc_ecc_point_is_at_infinity(m, v54)
	mBase = m.M
	v56 = int32(0)
	if v56 < v55 {
		goto L31
	} else {
		goto L32
	}
L16:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	if v29 == int32(0) {
		goto L8
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v34 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	v32 = F_sp_copy(m, v29, v24)
	mBase = m.M
	if v32 != 0 {
		goto L8
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	if v35 == int32(0) {
		goto L8
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v42 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v40 = F_sp_copy(m, v35, v24+int32(2060))
	mBase = m.M
	if v40 != 0 {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 == int32(0) {
		goto L8
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v50 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v50)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v54 = v52
	goto L15
L29:
	;
	v48 = F_sp_copy(m, v43, v24+int32(4120))
	mBase = m.M
	if v48 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	v59 = v55
	goto L33
L32:
	;
	v59 = v56
	goto L33
L33:
	;
	v62 = v59
	goto L9
L34:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))))
	if v71 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v74 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v226 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L38:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v77 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v222 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v222)
	goto L37
L40:
	;
	v217 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 1))) = uint8(v217)
	return v217
L41:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	if v78 == int32(0) {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v121 != 0 {
		goto L62
	} else {
		goto L63
	}
L44:
	;
	v81 = int32(0)
	v90 = base.B2i32(v78 == v81) | base.B2i32(v74 == v81)
	if v90 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v118 != 0 {
		goto L40
	} else {
		goto L61
	}
L46:
	;
	v91 = int32(-98)
	goto L48
L47:
	;
	v91 = v81
	goto L48
L48:
	;
	v93 = base.B2i32(v78 == v74)
	if v78 == v74 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v94 = v91
	goto L51
L50:
	;
	v94 = int32(-98)
	goto L51
L51:
	;
	if v78 == v74 {
		v118 = v94
		goto L52
	} else {
		goto L53
	}
L52:
	;
	goto L45
L53:
	;
	if v90 != 0 {
		v118 = v94
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 2, 2))))
	if base.Ui32(v97) < base.Ui32(v96) {
		v118 = int32(-98)
		goto L52
	} else {
		goto L55
	}
L55:
	;
	if v96 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 2))) = uint16(v113)
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v115)
	v118 = int32(0)
	goto L52
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = int32(0)
	goto L56
L58:
	;
	goto L59
L59:
	;
	v104 = v96 << (uint(int32(2)) % 32)
	if v104 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v107 = int32(8)
	base.MemoryCopy(m, v74+v107, v78+v107, v104)
	goto L56
L61:
	;
	goto L43
L62:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v122 == int32(0) {
		goto L40
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v167 == int32(0) {
		goto L39
	} else {
		goto L83
	}
L65:
	;
	v126 = v74 + int32(2060)
	v127 = int32(0)
	v136 = base.B2i32(v122 == v127) | base.B2i32(v126 == v127)
	if v136 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v164 != 0 {
		goto L40
	} else {
		goto L82
	}
L67:
	;
	v137 = int32(-98)
	goto L69
L68:
	;
	v137 = v127
	goto L69
L69:
	;
	v139 = base.B2i32(v122 == v126)
	if v122 == v126 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v140 = v137
	goto L72
L71:
	;
	v140 = int32(-98)
	goto L72
L72:
	;
	if v122 == v126 {
		v164 = v140
		goto L73
	} else {
		goto L74
	}
L73:
	;
	goto L66
L74:
	;
	if v136 != 0 {
		v164 = v140
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 2, 2))))
	if base.Ui32(v143) < base.Ui32(v142) {
		v164 = int32(-98)
		goto L73
	} else {
		goto L76
	}
L76:
	;
	if v142 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v159 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))) = uint16(v159)
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 4, 1))) = uint8(v161)
	v164 = int32(0)
	goto L73
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4))) = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v150 = v142 << (uint(int32(2)) % 32)
	if v150 == int32(0) {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	base.MemoryCopy(m, v74+int32(2068), v122+int32(8), v150)
	goto L77
L82:
	;
	goto L64
L83:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 4, 4)))
	if v170 == int32(0) {
		goto L40
	} else {
		goto L84
	}
L84:
	;
	v174 = v74 + int32(4120)
	v175 = int32(0)
	v184 = base.B2i32(v170 == v175) | base.B2i32(v174 == v175)
	if v184 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v212 == int32(0) {
		goto L39
	} else {
		goto L101
	}
L86:
	;
	v185 = int32(-98)
	goto L88
L87:
	;
	v185 = v175
	goto L88
L88:
	;
	v187 = base.B2i32(v170 == v174)
	if v170 == v174 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v188 = v185
	goto L91
L90:
	;
	v188 = int32(-98)
	goto L91
L91:
	;
	if v170 == v174 {
		v212 = v188
		goto L92
	} else {
		goto L93
	}
L92:
	;
	goto L85
L93:
	;
	if v184 != 0 {
		v212 = v188
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v190 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 2))))
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 2, 2))))
	if base.Ui32(v191) < base.Ui32(v190) {
		v212 = int32(-98)
		goto L92
	} else {
		goto L95
	}
L95:
	;
	if v190 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 2))) = uint16(v207)
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 1))) = uint8(v209)
	v212 = int32(0)
	goto L92
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 4))) = int32(0)
	goto L96
L98:
	;
	goto L99
L99:
	;
	v198 = v190 << (uint(int32(2)) % 32)
	if v198 == int32(0) {
		goto L96
	} else {
		goto L100
	}
L100:
	;
	base.MemoryCopy(m, v74+int32(4128), v170+int32(8), v198)
	goto L96
L101:
	;
	goto L40
L102:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v269 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L127
	}
L103:
	;
	v264 = F_ec_point_convert_to_affine(m, l0, l1)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L124
	} else {
		goto L125
	}
L104:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	if v229 == int32(0) {
		goto L103
	} else {
		goto L105
	}
L105:
	;
	v232 = int32(1)
	v234 = int32(-1)
	if v229 == int32(0) {
		v257 = v234
		goto L107
	} else {
		goto L108
	}
L106:
	;
	if v260 == int32(0) {
		goto L102
	} else {
		goto L123
	}
L107:
	;
	v260 = v257
	goto L106
L108:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 1))))
	if v237 == int32(1) {
		v257 = v234
		goto L107
	} else {
		goto L109
	}
L109:
	;
	v240 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v240) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v260 = int32(1)
	goto L106
L111:
	;
	goto L112
L112:
	;
	if v240 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	goto L116
L114:
	;
	goto L115
L115:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8, 4)))
	if base.Ui32(v232) < base.Ui32(v250) {
		v257 = int32(1)
		goto L107
	} else {
		goto L119
	}
L116:
	;
	goto L118
L118:
	;
	v260 = int32(-1)
	goto L106
L119:
	;
	if base.Ui32(v250) < base.Ui32(v232) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v255 = int32(-1)
	goto L122
L121:
	;
	v255 = int32(0)
	goto L122
L122:
	;
	v257 = v255
	goto L107
L123:
	;
	goto L103
L124:
	;
	return int32(0)
L125:
	;
	if v264 != 0 {
		v375 = v6
		goto L1
	} else {
		goto L126
	}
L126:
	;
	goto L102
L127:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v272 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L128
	}
L128:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 4)))
	if v275 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L129
	}
L129:
	;
	v278 = int32(0)
	v287 = base.B2i32(v275 == v278) | base.B2i32(v272 == v278)
	if v287 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	if v315 != 0 {
		v375 = v6
		goto L1
	} else {
		goto L146
	}
L131:
	;
	v288 = int32(-98)
	goto L133
L132:
	;
	v288 = v278
	goto L133
L133:
	;
	v290 = base.B2i32(v275 == v272)
	if v275 == v272 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v291 = v288
	goto L136
L135:
	;
	v291 = int32(-98)
	goto L136
L136:
	;
	if v275 == v272 {
		v315 = v291
		goto L137
	} else {
		goto L138
	}
L137:
	;
	goto L130
L138:
	;
	if v287 != 0 {
		v315 = v291
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 2))))
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 2, 2))))
	if base.Ui32(v294) < base.Ui32(v293) {
		v315 = int32(-98)
		goto L137
	} else {
		goto L140
	}
L140:
	;
	if v293 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v310 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 2))) = uint16(v310)
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 1))) = uint8(v312)
	v315 = int32(0)
	goto L137
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4))) = int32(0)
	goto L141
L143:
	;
	goto L144
L144:
	;
	v301 = v293 << (uint(int32(2)) % 32)
	if v301 == int32(0) {
		goto L141
	} else {
		goto L145
	}
L145:
	;
	v304 = int32(8)
	base.MemoryCopy(m, v272+v304, v275+v304, v301)
	goto L141
L146:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v317
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v319 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L147
	}
L147:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	if v322 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L148
	}
L148:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	if v325 == int32(0) {
		v375 = v6
		goto L1
	} else {
		goto L149
	}
L149:
	;
	v328 = int32(0)
	v337 = base.B2i32(v325 == v328) | base.B2i32(v322 == v328)
	if v337 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	if v365 != 0 {
		v375 = v6
		goto L1
	} else {
		goto L166
	}
L151:
	;
	v338 = int32(-98)
	goto L153
L152:
	;
	v338 = v328
	goto L153
L153:
	;
	v340 = base.B2i32(v325 == v322)
	if v325 == v322 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v341 = v338
	goto L156
L155:
	;
	v341 = int32(-98)
	goto L156
L156:
	;
	if v325 == v322 {
		v365 = v341
		goto L157
	} else {
		goto L158
	}
L157:
	;
	goto L150
L158:
	;
	if v337 != 0 {
		v365 = v341
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v343 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 2))))
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 2, 2))))
	if base.Ui32(v344) < base.Ui32(v343) {
		v365 = int32(-98)
		goto L157
	} else {
		goto L160
	}
L160:
	;
	if v343 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 2))) = uint16(v360)
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 1))) = uint8(v362)
	v365 = int32(0)
	goto L157
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 4))) = int32(0)
	goto L161
L163:
	;
	goto L164
L164:
	;
	v351 = v343 << (uint(int32(2)) % 32)
	if v351 == int32(0) {
		goto L161
	} else {
		goto L165
	}
L165:
	;
	v354 = int32(8)
	base.MemoryCopy(m, v322+v354, v325+v354, v351)
	goto L161
L166:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v367
	v375 = int32(1)
	goto L1
}
func F_wolfSSL_EC_POINT_hex2point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v340 int32
	_ = v340
	var v357 int32
	_ = v357
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(144)
	m.G0 = v14
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(144)
	return v357
L2:
	;
	v357 = int32(0)
	goto L1
L3:
	;
	if l1 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if l2 != 0 {
		v40 = l2
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v41 = int32(0)
	if l0 == v41 {
		v86 = v41
		goto L15
	} else {
		goto L16
	}
L7:
	;
	v23 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v23 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L10:
	;
	v29 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v29
	v31, v31__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, v29, v31, v31__h)
	v34 = F_wc_ecc_new_point(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v34
	if v34 != 0 {
		v40 = v23
		goto L6
	} else {
		goto L12
	}
L12:
	;
	F_wolfSSL_Free(m, v23)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v357 = v5
	goto L1
L14:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v94 != int32(48) {
		goto L35
	} else {
		goto L36
	}
L15:
	;
	v93 = v86
	goto L14
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v46 - int32(704) {
	case 0, 1:
		goto L28
	case 2, 3:
		goto L27
	case 4, 5, 6:
		goto L22
	case 7:
		goto L21
	case 8, 9:
		goto L20
	case 10:
		goto L23
	case 11:
		goto L18
	case 12:
		goto L25
	default:
		goto L29
	}
L17:
	;
	v93 = int32(512)
	goto L14
L18:
	;
	v93 = int32(384)
	goto L14
L19:
	;
	v93 = int32(320)
	goto L14
L20:
	;
	v93 = int32(224)
	goto L14
L21:
	;
	v93 = int32(192)
	goto L14
L22:
	;
	v93 = int32(160)
	goto L14
L23:
	;
	v93 = int32(256)
	goto L14
L24:
	;
	switch v46 - int32(921) {
	case 0:
		goto L22
	default:
		v86 = v41
		goto L15
	case 2:
		goto L21
	case 4:
		goto L20
	case 6:
		goto L23
	case 8:
		goto L19
	case 10:
		goto L18
	case 12:
		goto L17
	}
L25:
	;
	v86 = int32(521)
	goto L15
L26:
	;
	v93 = int32(239)
	goto L14
L27:
	;
	v93 = int32(128)
	goto L14
L28:
	;
	v93 = int32(112)
	goto L14
L29:
	;
	v50 = v46 - int32(409)
	if base.Ui32(int32(9)) < base.Ui32(v50) {
		goto L24
	} else {
		goto L30
	}
L30:
	;
	v54 = int32(1) << (uint(v50) % 32)
	if v54&int32(7) != 0 {
		goto L21
	} else {
		goto L31
	}
L31:
	;
	if v54&int32(536) != 0 {
		goto L26
	} else {
		goto L32
	}
L32:
	;
	if v50 != int32(6) {
		goto L24
	} else {
		goto L33
	}
L33:
	;
	goto L23
L34:
	;
	F_wolfSSL_EC_POINT_free(m, v40)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L8
	} else {
		goto L112
	}
L35:
	;
	if l2 != 0 {
		goto L2
	} else {
		goto L111
	}
L36:
	;
	v100 = int32(base.Ui32(v93+int32(7)) >> (uint(int32(3)) % 32))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v101 == int32(52) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	F_wolfSSL_Free(m, v310)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L8
	} else {
		goto L110
	}
L38:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	F_wolfSSL_Free(m, v117)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L8
	} else {
		goto L105
	}
L39:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	F_wolfSSL_Free(m, v117)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L8
	} else {
		goto L103
	}
L40:
	;
	v104 = int32(1)
	v105 = v100 << (uint(v104) % 32)
	v107 = v105 | v104
	if v107 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	if v101&int32(254) != int32(50) {
		goto L35
	} else {
		goto L72
	}
L43:
	;
	base.MemoryFill(m, v14, int32(0), v107)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v111 = l1 + int32(2)
	if v105 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	base.MemoryCopy(m, v14, v111, v105)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v113 == int32(0) {
		goto L35
	} else {
		goto L49
	}
L49:
	;
	v117 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L8
	} else {
		goto L50
	}
L50:
	;
	if v117 == int32(0) {
		goto L35
	} else {
		goto L51
	}
L51:
	;
	v121 = int32(0)
	base.MemoryFill(m, v117, v121, int32(2068))
	v125 = v117 + int32(8)
	if v125 == v121 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4))) = v125
	v141 = F_sp_read_radix(m, v125, v14, int32(16))
	mBase = m.M
	if v141 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L52
L54:
	;
	goto L55
L55:
	;
	v129 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))) = uint16(v129)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))) = v129
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 1))) = uint8(v129)
	v135 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 2, 2))) = uint16(v135)
	goto L52
L56:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v310 = v117
	goto L37
L57:
	;
	goto L58
L58:
	;
	v143 = v105 + v111
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	if v144 == int32(0) {
		v301 = v5
		goto L38
	} else {
		goto L59
	}
L59:
	;
	v148 = F_wolfSSL_Malloc(m, int32(2068))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L8
	} else {
		goto L60
	}
L60:
	;
	if v148 == int32(0) {
		v301 = v5
		goto L38
	} else {
		goto L61
	}
L61:
	;
	v152 = int32(0)
	base.MemoryFill(m, v148, v152, int32(2068))
	v156 = v148 + int32(8)
	if v156 == v152 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4))) = v156
	v172 = F_sp_read_radix(m, v156, v143, int32(16))
	mBase = m.M
	if v172 != 0 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	goto L62
L64:
	;
	goto L65
L65:
	;
	v160 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 2))) = uint16(v160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4))) = v160
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 1))) = uint8(v160)
	v166 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 2, 2))) = uint16(v166)
	goto L62
L66:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	F_wolfSSL_Free(m, v148)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L8
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v176 = F_wolfSSL_EC_POINT_set_affine_coordinates_GFp(m, l0, v40, v117, v148, l3)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L8
	} else {
		goto L70
	}
L69:
	;
	v301 = v5
	goto L38
L70:
	;
	if v176 != 0 {
		goto L39
	} else {
		goto L71
	}
L71:
	;
	v301 = v148
	goto L38
L72:
	;
	v184 = F_strlen(m, l1+int32(2))
	mBase = m.M
	v185 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v185)
	v188 = int32(base.Ui32(v184) >> (uint(int32(1)) % 32))
	if v188 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v194 = l1 + int32(3)
	v198 = v14 | int32(1)
	v202 = v188
	goto L76
L74:
	;
	goto L75
L75:
	;
	v288 = F_wolfSSL_ECPoint_d2i(m, v14, v100+int32(1), l0, v40)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L8
	} else {
		goto L97
	}
L76:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194-int32(1))), 0, 1))))
	v208 = v206 - int32(48)
	if base.Ui32(v208&int32(255)) < base.Ui32(int32(10)) {
		v231 = v208
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L75
L78:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))))
	v234 = v232 - int32(48)
	if base.Ui32(v234&int32(255)) < base.Ui32(int32(10)) {
		v257 = v234
		goto L86
	} else {
		goto L87
	}
L79:
	;
	if base.Ui32((v206-int32(65))&int32(255)) <= base.Ui32(int32(5)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v231 = v206 - int32(55)
	goto L78
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(int32(6)) <= base.Ui32((v206-int32(97))&int32(255)) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v230 = int32(-1)
	goto L85
L84:
	;
	v230 = v206 - int32(87)
	goto L85
L85:
	;
	v231 = v230
	goto L78
L86:
	;
	if base.I32_extend8_s(v231) < int32(0) {
		goto L35
	} else {
		goto L94
	}
L87:
	;
	if base.Ui32((v232-int32(65))&int32(255)) <= base.Ui32(int32(5)) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v257 = v232 - int32(55)
	goto L86
L89:
	;
	goto L90
L90:
	;
	if base.Ui32(int32(6)) <= base.Ui32((v232-int32(97))&int32(255)) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v256 = int32(-1)
	goto L93
L92:
	;
	v256 = v232 - int32(87)
	goto L93
L93:
	;
	v257 = v256
	goto L86
L94:
	;
	if base.I32_extend8_s(v257) < int32(0) {
		goto L35
	} else {
		goto L95
	}
L95:
	;
	v266 = v257 + v231<<(uint(int32(4))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v266)
	v270 = int32(1)
	v273 = v202 - v270
	if v273 != 0 {
		v194 = v194 + int32(2)
		v198 = v198 + v270
		v202 = v273
		goto L76
	} else {
		goto L96
	}
L96:
	;
	goto L77
L97:
	;
	if v288 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v290 = v40
	goto L100
L99:
	;
	v290 = int32(0)
	goto L100
L100:
	;
	if l2 != 0 {
		v357 = v290
		goto L1
	} else {
		goto L101
	}
L101:
	;
	if v288 == int32(0) {
		goto L34
	} else {
		goto L102
	}
L102:
	;
	v357 = v290
	goto L1
L103:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	F_wolfSSL_Free(m, v148)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L8
	} else {
		goto L104
	}
L104:
	;
	v357 = v40
	goto L1
L105:
	;
	if v301 == int32(0) {
		goto L35
	} else {
		goto L106
	}
L106:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 4, 4)))
	if v307 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v310 = v301
	goto L37
L108:
	;
	goto L109
L109:
	;
	v310 = v301
	goto L37
L110:
	;
	goto L35
L111:
	;
	goto L34
L112:
	;
	goto L2
}
func F_wolfSSL_EC_POINT_point2hex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v231 int32
	_ = v231
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v566 int32
	_ = v566
	var v583 int32
	_ = v583
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v663 int32
	_ = v663
	var v669 int32
	_ = v669
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v706 int32
	_ = v706
	var v717 int32
	_ = v717
	var v728 int32
	_ = v728
	var v750 int32
	_ = v750
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v788 int32
	_ = v788
	v5 = int32(0)
	if l0 == v5 {
		v758 = v5
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v768 = v53
	v771 = v58 + v53<<(uint(int32(1))%32)
	goto L171
L2:
	;
	return v758
L3:
	;
	if l1 == int32(0) {
		v758 = v5
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v13 < int32(0) {
		v758 = v5
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if base.Ui32(v13) <= base.Ui32(int32(4)) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v27 = int32(-170)
	v29 = v25 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v29) {
		v46 = v27
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13*int32(52)+int32(18537440))), 4, 4)))
	v25 = v24
	goto L9
L8:
	;
	v25 = int32(-1)
	goto L9
L9:
	;
	goto L6
L10:
	;
	if v46 < int32(0) {
		v758 = v5
		goto L2
	} else {
		goto L14
	}
L11:
	;
	goto L10
L12:
	;
	if int32(base.Ui32(int32(7177))>>(uint(v29)%32))&int32(1) == int32(0) {
		v46 = v27
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(15956560))), 0, 1))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40*int32(52)+int32(18537440))), 0, 4)))
	v46 = v45
	goto L11
L14:
	;
	if l2 == int32(4) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v52 = v46
	goto L17
L16:
	;
	v52 = int32(0)
	goto L17
L17:
	;
	v53 = v46 + v52
	v57 = v53<<(uint(int32(1))%32) + int32(3)
	v58 = F_wolfSSL_Malloc(m, v57)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	if v58 == int32(0) {
		v758 = v5
		goto L2
	} else {
		goto L20
	}
L20:
	;
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	base.MemoryFill(m, v58, int32(0), v57)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	v68 = int32(0)
	if v67 == v68 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	v134 = v58 + (v46 - v128) + int32(1)
	v135 = int32(0)
	v147 = int32(-98)
	if v130 == v135 {
		v376 = v147
		goto L45
	} else {
		goto L46
	}
L25:
	;
	v128 = int32(0)
	goto L24
L26:
	;
	goto L27
L27:
	;
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
	if v74 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v128 = (v118 + int32(7)) >> (uint(int32(3)) % 32)
	goto L24
L29:
	;
	v118 = v68
	goto L28
L30:
	;
	goto L31
L31:
	;
	v86 = v74<<(uint(int32(2))%32) + v67 + int32(4)
	v88 = v74 << (uint(int32(5)) % 32)
	v89 = v74 + int32(1)
	goto L33
L32:
	;
	if base.Ui32(v90) <= base.Ui32(int32(65535)) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if v90 != 0 {
		goto L32
	} else {
		goto L35
	}
L34:
	;
	v118 = int32(0)
	goto L28
L35:
	;
	v96 = v89 - int32(1)
	if int32(2) <= v96 {
		v86 = v86 - int32(4)
		v88 = v88 - int32(32)
		v89 = v96
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v118 = v88 - base.I32_clz(v90)
	goto L28
L38:
	;
	goto L39
L39:
	;
	if v90 < int32(0) {
		v118 = v88
		goto L28
	} else {
		goto L40
	}
L40:
	;
	v107 = v90
	v108 = v88
	goto L41
L41:
	;
	v110 = int32(1)
	v111 = v108 - v110
	v113 = v107 << (uint(v110) % 32)
	if int32(0) <= v113 {
		v107 = v113
		v108 = v111
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v118 = v111
	goto L28
L43:
	;
	goto L42
L44:
	;
	if int32(0) <= v398 {
		goto L92
	} else {
		goto L93
	}
L45:
	;
	v398 = v376
	goto L44
L46:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	if v150 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v134 == int32(0) {
		v376 = v147
		goto L45
	} else {
		goto L63
	}
L48:
	;
	v214 = v135
	goto L47
L49:
	;
	goto L50
L50:
	;
	v164 = v150 << (uint(int32(5)) % 32)
	v165 = v150 + int32(1)
	v166 = v150<<(uint(int32(2))%32) + v130 + int32(4)
	goto L52
L51:
	;
	if base.Ui32(v176) <= base.Ui32(int32(65535)) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	if v176 != 0 {
		goto L51
	} else {
		goto L54
	}
L53:
	;
	v214 = int32(0)
	goto L47
L54:
	;
	v182 = v165 - int32(1)
	if int32(2) <= v182 {
		v164 = v164 - int32(32)
		v165 = v182
		v166 = v166 - int32(4)
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v214 = v164 - base.I32_clz(v176)
	goto L47
L57:
	;
	goto L58
L58:
	;
	if v176 < int32(0) {
		v214 = v164
		goto L47
	} else {
		goto L59
	}
L59:
	;
	v194 = v164
	v197 = v176
	goto L60
L60:
	;
	v206 = int32(1)
	v207 = v194 - v206
	v209 = v197 << (uint(v206) % 32)
	if int32(0) <= v209 {
		v194 = v207
		v197 = v209
		goto L60
	} else {
		goto L62
	}
L61:
	;
	v214 = v207
	goto L47
L62:
	;
	goto L61
L63:
	;
	v231 = (v214 + int32(7)) >> (uint(int32(3)) % 32)
	if v231 < int32(0) {
		v376 = v147
		goto L45
	} else {
		goto L64
	}
L64:
	;
	if v231 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v365 = int32(0)
	if v354 == v365 {
		v376 = v365
		goto L45
	} else {
		goto L91
	}
L66:
	;
	if v231 != 0 {
		v354 = v231
		goto L65
	} else {
		goto L90
	}
L67:
	;
	if v150 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v231-int32(1))), 0, 1))) = uint8(v242)
	v245 = int32(base.Ui32(v242) >> (uint(int32(8)) % 32))
	v246 = int32(2)
	v249 = int32(base.Ui32(v231+v246) >> (uint(v246) % 32))
	if v249 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v341 = int32(-98)
	if v331 != 0 {
		goto L84
	} else {
		goto L85
	}
L70:
	;
	v258 = int32(0)
	v262 = v258
	v264 = v245
	v265 = v242
	v266 = v258
	v268 = int32(-1)
	v269 = v134 - int32(5)
	goto L73
L71:
	;
	v317 = v245
	goto L72
L72:
	;
	v331 = v317
	v333 = v249
	goto L69
L73:
	;
	v274 = v231 + v269
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(3))), 0, 1))) = uint8(v264)
	v279 = int32(base.Ui32(v265) >> (uint(int32(16)) % 32))
	if v262 == v231-int32(2) {
		v331 = v279
		v333 = v266
		goto L69
	} else {
		goto L75
	}
L74:
	;
	v317 = v311
	goto L72
L75:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(2))), 0, 1))) = uint8(v279)
	v285 = int32(base.Ui32(v265) >> (uint(int32(24)) % 32))
	if base.Ui32(v231+v268) < base.Ui32(int32(3)) {
		v331 = v285
		v333 = v266
		goto L69
	} else {
		goto L76
	}
L76:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(1))), 0, 1))) = uint8(v285)
	if v262 == v231-int32(4) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v331 = int32(0)
	v333 = v266
	goto L69
L78:
	;
	goto L79
L79:
	;
	v295 = v266 + int32(1)
	v296 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	if base.Ui32(v296) <= base.Ui32(v295) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v354 = v231 - v262 - int32(4)
	goto L65
L81:
	;
	goto L82
L82:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+(v130+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))) = uint8(v302)
	v304 = int32(4)
	v311 = int32(base.Ui32(v302) >> (uint(int32(8)) % 32))
	if v295 != v249 {
		v262 = v262 + v304
		v264 = v311
		v265 = v302
		v266 = v295
		v268 = v268 - v304
		v269 = v269 - v304
		goto L73
	} else {
		goto L83
	}
L83:
	;
	goto L74
L84:
	;
	v344 = v341
	goto L86
L85:
	;
	v344 = int32(0)
	goto L86
L86:
	;
	v345 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 2))))
	if base.Ui32(v333) < base.Ui32(v345-int32(1)) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v349 = v341
	goto L89
L88:
	;
	v349 = v344
	goto L89
L89:
	;
	v398 = v349
	goto L44
L90:
	;
	v398 = int32(0)
	goto L44
L91:
	;
	base.MemoryFill(m, v134, int32(0), v354)
	v376 = v365
	goto L45
L92:
	;
	v401 = int32(2)
	if l2 == v401 {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	F_wolfSSL_Free(m, v58)
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L18
	} else {
		goto L170
	}
L95:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	v406 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 2))))
	if v406 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v414 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v414)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 4, 4)))
	v418 = int32(0)
	if v417 == v418 {
		goto L102
	} else {
		goto L103
	}
L98:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 8, 1))))
	v412 = v407&int32(1) | int32(2)
	goto L100
L99:
	;
	v412 = v401
	goto L100
L100:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))) = uint8(v412)
	goto L1
L101:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 4, 4)))
	v481 = int32(1)
	v486 = v58 + (v46<<(uint(v481)%32) | v481 - v478)
	v487 = int32(0)
	v499 = int32(-98)
	if v480 == v487 {
		v728 = v499
		goto L122
	} else {
		goto L123
	}
L102:
	;
	v478 = int32(0)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v424 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 2))))
	if v424 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v478 = (v468 + int32(7)) >> (uint(int32(3)) % 32)
	goto L101
L106:
	;
	v468 = v418
	goto L105
L107:
	;
	goto L108
L108:
	;
	v436 = v424<<(uint(int32(2))%32) + v417 + int32(4)
	v438 = v424 << (uint(int32(5)) % 32)
	v439 = v424 + int32(1)
	goto L110
L109:
	;
	if base.Ui32(v440) <= base.Ui32(int32(65535)) {
		goto L114
	} else {
		goto L115
	}
L110:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if v440 != 0 {
		goto L109
	} else {
		goto L112
	}
L111:
	;
	v468 = int32(0)
	goto L105
L112:
	;
	v446 = v439 - int32(1)
	if int32(2) <= v446 {
		v436 = v436 - int32(4)
		v438 = v438 - int32(32)
		v439 = v446
		goto L110
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	v468 = v438 - base.I32_clz(v440)
	goto L105
L115:
	;
	goto L116
L116:
	;
	if v440 < int32(0) {
		v468 = v438
		goto L105
	} else {
		goto L117
	}
L117:
	;
	v457 = v440
	v458 = v438
	goto L118
L118:
	;
	v460 = int32(1)
	v461 = v458 - v460
	v463 = v457 << (uint(v460) % 32)
	if int32(0) <= v463 {
		v457 = v463
		v458 = v461
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v468 = v461
	goto L105
L120:
	;
	goto L119
L121:
	;
	if int32(0) <= v750 {
		goto L1
	} else {
		goto L169
	}
L122:
	;
	v750 = v728
	goto L121
L123:
	;
	v502 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 2))))
	if v502 == int32(0) {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v486 == int32(0) {
		v728 = v499
		goto L122
	} else {
		goto L140
	}
L125:
	;
	v566 = v487
	goto L124
L126:
	;
	goto L127
L127:
	;
	v516 = v502 << (uint(int32(5)) % 32)
	v517 = v502 + int32(1)
	v518 = v502<<(uint(int32(2))%32) + v480 + int32(4)
	goto L129
L128:
	;
	if base.Ui32(v528) <= base.Ui32(int32(65535)) {
		goto L133
	} else {
		goto L134
	}
L129:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4)))
	if v528 != 0 {
		goto L128
	} else {
		goto L131
	}
L130:
	;
	v566 = int32(0)
	goto L124
L131:
	;
	v534 = v517 - int32(1)
	if int32(2) <= v534 {
		v516 = v516 - int32(32)
		v517 = v534
		v518 = v518 - int32(4)
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	v566 = v516 - base.I32_clz(v528)
	goto L124
L134:
	;
	goto L135
L135:
	;
	if v528 < int32(0) {
		v566 = v516
		goto L124
	} else {
		goto L136
	}
L136:
	;
	v546 = v516
	v549 = v528
	goto L137
L137:
	;
	v558 = int32(1)
	v559 = v546 - v558
	v561 = v549 << (uint(v558) % 32)
	if int32(0) <= v561 {
		v546 = v559
		v549 = v561
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v566 = v559
	goto L124
L139:
	;
	goto L138
L140:
	;
	v583 = (v566 + int32(7)) >> (uint(int32(3)) % 32)
	if v583 < int32(0) {
		v728 = v499
		goto L122
	} else {
		goto L141
	}
L141:
	;
	if v583 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v717 = int32(0)
	if v706 == v717 {
		v728 = v717
		goto L122
	} else {
		goto L168
	}
L143:
	;
	if v583 != 0 {
		v706 = v583
		goto L142
	} else {
		goto L167
	}
L144:
	;
	if v502 == int32(0) {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+v583-int32(1))), 0, 1))) = uint8(v594)
	v597 = int32(base.Ui32(v594) >> (uint(int32(8)) % 32))
	v598 = int32(2)
	v601 = int32(base.Ui32(v583+v598) >> (uint(v598) % 32))
	if v601 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v693 = int32(-98)
	if v683 != 0 {
		goto L161
	} else {
		goto L162
	}
L147:
	;
	v610 = int32(0)
	v614 = v610
	v616 = v597
	v617 = v594
	v618 = v610
	v620 = int32(-1)
	v621 = v486 - int32(5)
	goto L150
L148:
	;
	v669 = v597
	goto L149
L149:
	;
	v683 = v669
	v685 = v601
	goto L146
L150:
	;
	v626 = v583 + v621
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626+int32(3))), 0, 1))) = uint8(v616)
	v631 = int32(base.Ui32(v617) >> (uint(int32(16)) % 32))
	if v614 == v583-int32(2) {
		v683 = v631
		v685 = v618
		goto L146
	} else {
		goto L152
	}
L151:
	;
	v669 = v663
	goto L149
L152:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626+int32(2))), 0, 1))) = uint8(v631)
	v637 = int32(base.Ui32(v617) >> (uint(int32(24)) % 32))
	if base.Ui32(v583+v620) < base.Ui32(int32(3)) {
		v683 = v637
		v685 = v618
		goto L146
	} else {
		goto L153
	}
L153:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626+int32(1))), 0, 1))) = uint8(v637)
	if v614 == v583-int32(4) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v683 = int32(0)
	v685 = v618
	goto L146
L155:
	;
	goto L156
L156:
	;
	v647 = v618 + int32(1)
	v648 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 2))))
	if base.Ui32(v648) <= base.Ui32(v647) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v706 = v583 - v614 - int32(4)
	goto L142
L158:
	;
	goto L159
L159:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+(v480+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 0, 1))) = uint8(v654)
	v656 = int32(4)
	v663 = int32(base.Ui32(v654) >> (uint(int32(8)) % 32))
	if v647 != v601 {
		v614 = v614 + v656
		v616 = v663
		v617 = v654
		v618 = v647
		v620 = v620 - v656
		v621 = v621 - v656
		goto L150
	} else {
		goto L160
	}
L160:
	;
	goto L151
L161:
	;
	v696 = v693
	goto L163
L162:
	;
	v696 = int32(0)
	goto L163
L163:
	;
	v697 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 2))))
	if base.Ui32(v685) < base.Ui32(v697-int32(1)) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v701 = v693
	goto L166
L165:
	;
	v701 = v696
	goto L166
L166:
	;
	v750 = v701
	goto L121
L167:
	;
	v750 = int32(0)
	goto L121
L168:
	;
	base.MemoryFill(m, v486, int32(0), v706)
	v728 = v717
	goto L122
L169:
	;
	goto L94
L170:
	;
	v758 = int32(0)
	goto L2
L171:
	;
	v775 = int32(8770093)
	v777 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768+v58)), 0, 1))))
	v781 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+int32(base.Ui32(v777)>>(uint(int32(4))%32)))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v781)
	v783 = int32(1)
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+v777&int32(15))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771+v783)), 0, 1))) = uint8(v788)
	if base.Ui32(v783) < base.Ui32(v768+v783) {
		v768 = v768 - v783
		v771 = v771 - int32(2)
		goto L171
	} else {
		goto L173
	}
L172:
	;
	return v58
L173:
	;
	goto L172
}
