package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_i2d_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F_wolfSSL_i2d_PublicKey(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F_wolfSSL_i2d_PublicKey(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	v3 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(-1)
	if l0 == v3 {
		v262 = v14
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v262
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	switch v17 - int32(16) {
	case 0:
		goto L4
	default:
		v262 = v14
		goto L1
	case 2:
		goto L3
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v33 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v33
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v37 == v33 {
		v56 = v14
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v20 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v262 = int32(-173)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v25 = F_wolfSSL_RSA_To_Der_ex(m, v20, l1, int32(1))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if int32(0) <= v25 {
		v262 = v25
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v262 = int32(0)
	goto L1
L11:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v242 != 0 {
		goto L92
	} else {
		goto L93
	}
L12:
	;
	v74 = int32(0)
	v76 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L8
	} else {
		goto L29
	}
L13:
	;
	v62 = F_wolfSSL_i2d_ECPrivateKey(m, v32, v12+int32(12))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L8
	} else {
		goto L24
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 2))))
	if v41 < v37 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v44 = v41
	goto L17
L16:
	;
	v44 = int32(0)
	goto L17
L17:
	;
	v45 = v37 - v44
	v46 = F_wolfSSL_Malloc(m, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v46
	if v46 == int32(0) {
		v56 = v14
		goto L13
	} else {
		goto L19
	}
L19:
	;
	if v45 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	base.MemoryCopy(m, v46, v40+v44, v45)
	goto L22
L21:
	;
	goto L22
L22:
	;
	if int32(0) < v45 {
		v69 = v45
		goto L12
	} else {
		goto L23
	}
L23:
	;
	v56 = v45
	goto L13
L24:
	;
	if v62 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v236 = int32(-1)
	v237 = int32(0)
	v238 = v3
	goto L11
L26:
	;
	goto L27
L27:
	;
	if v56 != 0 {
		v236 = v56
		v237 = int32(0)
		v238 = v3
		goto L11
	} else {
		goto L28
	}
L28:
	;
	v69 = v62
	goto L12
L29:
	;
	if v76 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v236 = int32(-1)
	v237 = v74
	v238 = int32(0)
	goto L11
L31:
	;
	goto L32
L32:
	;
	if v76 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v103 != 0 {
		v236 = v103
		v237 = v74
		v238 = v76
		goto L11
	} else {
		goto L40
	}
L34:
	;
	v103 = int32(-173)
	goto L33
L35:
	;
	goto L36
L36:
	;
	v85 = int32(0)
	base.MemoryFill(m, v76, v85, int32(8272))
	v98 = F_sp_init_multi(m, v76+int32(6208), v76+int32(24), v76+int32(2084), v76+int32(4144), v85, v85)
	mBase = m.M
	if v98 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v103 = int32(-125)
	goto L33
L38:
	;
	goto L39
L39:
	;
	v100 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 20, 4))) = v100
	v103 = v100
	goto L33
L40:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	v106 = v12 + int32(8)
	v109 = m.G0
	v111 = v109 - int32(240)
	m.G0 = v111
	v113 = int32(-173)
	if v104 == int32(0) {
		v182 = v113
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v182 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L42:
	;
	m.G0 = v111 + int32(240)
	goto L41
L43:
	;
	if v106 == int32(0) {
		v182 = v113
		goto L42
	} else {
		goto L44
	}
L44:
	;
	if v76 == int32(0) {
		v182 = v113
		goto L42
	} else {
		goto L45
	}
L45:
	;
	if v69 == int32(0) {
		v182 = v113
		goto L42
	} else {
		goto L46
	}
L46:
	;
	v122 = int32(0)
	base.MemoryFill(m, v111, v122, int32(168))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 100, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 68, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 64, 4))) = int32(15937998)
	v131 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 80, 1))) = uint8(v131)
	v136 = F_GetASN_Items(m, int32(15940080), v111, v131, int32(1), v104, v106, v69)
	mBase = m.M
	if v136 == v122 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 25, 1))))
	if v159 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L48:
	;
	v157 = v111 + int32(140)
	v158 = v111 + int32(84)
	goto L47
L49:
	;
	goto L50
L50:
	;
	base.MemoryFill(m, v111, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 128, 4))) = int32(3)
	v151 = F_GetASN_Items(m, int32(15940048), v111, int32(8), int32(1), v104, v106, v69)
	mBase = m.M
	if v151 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v182 = int32(-140)
	goto L42
L52:
	;
	goto L53
L53:
	;
	v157 = v111 + int32(196)
	v158 = v111 + int32(112)
	goto L47
L54:
	;
	v182 = int32(-140)
	goto L42
L55:
	;
	goto L56
L56:
	;
	v163 = int32(-144)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 20, 4)))
	v165 = int32(0)
	v168 = F_wc_ecc_get_oid(m, v164, v165, v111+int32(236))
	mBase = m.M
	if v168 < v165 {
		v182 = v163
		goto L42
	} else {
		goto L57
	}
L57:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 236, 4)))
	if v171 == int32(0) {
		v182 = v163
		goto L42
	} else {
		goto L58
	}
L58:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4)))
	v178 = F_wc_ecc_import_x963_ex(m, v176, v177, v76, v168)
	mBase = m.M
	if v178 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v179 = int32(-171)
	goto L61
L60:
	;
	v179 = int32(0)
	goto L61
L61:
	;
	v182 = v179
	goto L42
L62:
	;
	v190 = F_wc_ecc_import_x963_ex2(m, v104, v69, v76, int32(0), int32(1))
	mBase = m.M
	goto L65
L63:
	;
	v191 = v182
	goto L64
L64:
	;
	if v191 != 0 {
		v236 = v191
		v237 = v74
		v238 = v76
		goto L11
	} else {
		goto L66
	}
L65:
	;
	v191 = v190
	goto L64
L66:
	;
	v193 = int32(0)
	v196 = F_SetEccPublicKey(m, v193, v76, v193, int32(1), v193)
	mBase = m.M
	goto L67
L67:
	;
	v197 = F_wolfSSL_Malloc(m, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L8
	} else {
		goto L68
	}
L68:
	;
	if v197 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v236 = int32(-1)
	v237 = v196
	v238 = v76
	goto L11
L70:
	;
	goto L71
L71:
	;
	v203 = int32(0)
	v206 = F_SetEccPublicKey(m, v197, v76, v196, int32(1), v203)
	mBase = m.M
	goto L72
L72:
	;
	if v206 <= int32(0) {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v209 = int32(-1)
	goto L75
L74:
	;
	v209 = v203
	goto L75
L75:
	;
	if l1 == int32(0) {
		v232 = v209
		goto L76
	} else {
		goto L77
	}
L76:
	;
	F_wolfSSL_Free(m, v197)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L8
	} else {
		goto L91
	}
L77:
	;
	if v206 <= int32(0) {
		v232 = v209
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v214 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v232 = int32(0)
	goto L76
L80:
	;
	v217 = F_wolfSSL_Malloc(m, v206)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L8
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	if v206 != 0 {
		goto L88
	} else {
		goto L89
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v217
	if v217 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v232 = int32(-1)
	goto L76
L85:
	;
	goto L86
L86:
	;
	if v206 == int32(0) {
		goto L79
	} else {
		goto L87
	}
L87:
	;
	base.MemoryCopy(m, v217, v197, v206)
	goto L79
L88:
	;
	base.MemoryCopy(m, v214, v197, v206)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v227 + v206
	goto L79
L91:
	;
	v236 = v232
	v237 = v206
	v238 = v76
	goto L11
L92:
	;
	F_wolfSSL_Free(m, v242)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L8
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	if v238 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L94
L96:
	;
	if v238 != 0 {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	F_sp_clear(m, v238+int32(24))
	mBase = m.M
	F_sp_clear(m, v238+int32(2084))
	mBase = m.M
	F_sp_clear(m, v238+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v238+int32(6208))
	mBase = m.M
	goto L99
L98:
	;
	goto L99
L99:
	;
	goto L96
L100:
	;
	F_wolfSSL_Free(m, v238)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L8
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	if v236 != 0 {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	goto L102
L104:
	;
	v260 = v236
	goto L106
L105:
	;
	v260 = v237
	goto L106
L106:
	;
	v262 = v260
	goto L1
}
func F_wolfSSL_i2d_X509_PUBKEY(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v8 = F_wolfSSL_i2d_PublicKey(m, v7, l1)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v8
		}
	}
}
