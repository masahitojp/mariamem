package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z9ut_strerr7dberr_t(m *base.Module, l0 int32) int32 {
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	switch l0 {
	case 0:
		v130 = int32(8465879)
		return v130
	case 1, 2, 3, 4, 5, 6, 7, 8, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99:
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701789), int32(429))
		v128 = m.ExcPending
		if v128 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	case 9:
		v130 = int32(8674945)
		return v130
	case 10:
		return int32(8690592)
	case 11:
		return int32(8523586)
	case 12:
		return int32(8673033)
	case 13:
		return int32(8410058)
	case 14:
		return int32(8659673)
	case 15:
		return int32(8451325)
	case 16:
		return int32(8580736)
	case 17:
		return int32(8416518)
	case 18:
		return int32(8673577)
	case 31:
		return int32(8662606)
	case 32:
		return int32(8608401)
	case 33:
		return int32(8433829)
	case 34:
		return int32(8662575)
	case 35:
		return int32(8692874)
	case 36:
		return int32(8445529)
	case 37:
		return int32(8546713)
	case 38:
		return int32(8445506)
	case 39:
		return int32(8460746)
	case 40:
		return int32(8673616)
	case 41:
		return int32(8662622)
	case 42:
		return int32(8574285)
	case 43:
		return int32(8457951)
	case 44:
		return int32(8472790)
	case 45:
		return int32(8670339)
	case 46:
		return int32(8562472)
	case 47:
		return int32(8436638)
	case 48:
		return int32(8589513)
	case 49:
		return int32(8645359)
	case 50:
		return int32(8646517)
	case 51:
		return int32(8608329)
	case 52:
		return int32(8672215)
	case 53:
		return int32(8608381)
	case 54:
		return int32(8551632)
	case 55:
		return int32(8542498)
	case 56:
		return int32(8557246)
	case 57:
		return int32(8599077)
	case 58:
		return int32(8450790)
	case 59:
		return int32(8628580)
	case 60:
		return int32(8456066)
	case 61:
		return int32(8641656)
	case 62:
		return int32(8594286)
	case 63:
		return int32(8853487)
	case 100:
		return int32(8524014)
	case 101:
		return int32(8685371)
	case 102:
		return int32(8672431)
	case 103:
		return int32(8684338)
	case 104:
		return int32(8562261)
	case 105:
		return int32(8840033)
	case 106:
		return int32(8852931)
	default:
		switch l0 - int32(1000) {
		case 0:
			return int32(8691159)
		case 1:
			return int32(8422841)
		case 2:
			return int32(8422850)
		case 3:
			return int32(8691185)
		case 4:
			return int32(8422679)
		default:
			switch l0 - int32(1500) {
			case 0:
				return int32(8662758)
			case 1:
				return int32(8420425)
			case 2:
				return int32(8662765)
			default:
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701789), int32(429))
				v128 = m.ExcPending
				if v128 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__Z9xdes_initRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v107 int32
	_ = v107
	var v112 int64
	_ = v112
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
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v220 int32
	_ = v220
	var v224 int64
	_ = v224
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v252 int32
	_ = v252
	var v255 int64
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v13 = (l1-v8)&int32(65535) + int32(24)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v17) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = int32(16)
	goto L3
L2:
	;
	v25 = int32(base.Ui32(int32(base.Ui32(int32(2097152))>>(uint(v17)%32))+int32(6)) >> (uint(int32(3)) % 32))
	goto L3
L3:
	;
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	base.MemoryFill(m, v8+v13, int32(255), v25)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v33) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v107&int32(1) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L8:
	;
	v36 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v36))
	goto L7
L9:
	;
	goto L10
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v41 = v39 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v41)
	if v39&int32(3) == int32(1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	goto L7
L12:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v47 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v55 = v52
	v56 = v47 << (uint(int32(3)) % 32)
	goto L14
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v59 != l0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L11
L16:
	;
	v91 = int32(8)
	v94 = v56 - v91
	if v94 != 0 {
		v55 = v55 + v91
		v56 = v94
		goto L14
	} else {
		goto L24
	}
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(4))), 0, 4)))
	if v63&int32(6) == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	if v63&int32(16) != 0 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(4))), 0, 4))) = v63 | int32(16)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v75&int32(8) != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v79 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v79) < base.Ui64(int64(2)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v87 = int32(8)
	goto L23
L22:
	;
	v87 = int32(0)
	goto L23
L23:
	;
	v88 = v80&int32(247) | v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v88)
	goto L7
L24:
	;
	goto L15
L25:
	;
	v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui32(v25) < base.Ui32(int32(16512)) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v160 = v107
	goto L27
L27:
	;
	v163 = l1 + int32(23)
	if v160&int32(1) == int32(0) {
		goto L44
	} else {
		goto L45
	}
L28:
	;
	v118 = int32(3)
	goto L30
L29:
	;
	v118 = int32(4)
	goto L30
L30:
	;
	v120 = base.B2i32(base.Ui32(v25) < base.Ui32(int32(128)))
	if base.Ui32(v25) < base.Ui32(int32(128)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v121 = int32(2)
	goto L33
L32:
	;
	v121 = v118
	goto L33
L33:
	;
	v122 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v112, l0, v121, v13)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return
L35:
	;
	if base.Ui32(v25) < base.Ui32(int32(128)) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v149 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 1, 1))) = uint8(v149)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v148)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 516, 4))) = v147 - v152 - int32(6)
	v157 = v25 + v13
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v157)
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v160 = v159
	goto L27
L37:
	;
	v147 = v122
	v148 = v25
	goto L36
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(v25) <= base.Ui32(int32(16511)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v126 = int32(128)
	v127 = v25 - v126
	v131 = int32(base.Ui32(v127)>>(uint(int32(8))%32)) | v126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v131)
	v147 = v122 + int32(1)
	v148 = v127
	goto L36
L41:
	;
	goto L42
L42:
	;
	v136 = v25 - int32(16512)
	v138 = int32(base.Ui32(v136) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 1))) = uint8(v138)
	v143 = int32(base.Ui32(v136)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))) = uint8(v143)
	v147 = v122 + int32(2)
	v148 = v136
	goto L36
L43:
	;
	return
L44:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	if v168 == int32(1) {
		goto L43
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v171 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))) = uint8(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v178) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L46
L48:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v252&int32(1) != 0 {
		goto L43
	} else {
		goto L66
	}
L49:
	;
	v181 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v181))
	goto L48
L50:
	;
	goto L51
L51:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v186 = v184 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v186)
	if v184&int32(3) == int32(1) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	goto L48
L53:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v192 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v200 = v197
	v201 = v192 << (uint(int32(3)) % 32)
	goto L55
L55:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	if v204 != l0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L52
L57:
	;
	v236 = int32(8)
	v239 = v201 - v236
	if v239 != 0 {
		v200 = v200 + v236
		v201 = v239
		goto L55
	} else {
		goto L65
	}
L58:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(4))), 0, 4)))
	if v208&int32(6) == int32(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if v208&int32(16) != 0 {
		goto L52
	} else {
		goto L60
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(4))), 0, 4))) = v208 | int32(16)
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v220&int32(8) != 0 {
		goto L52
	} else {
		goto L61
	}
L61:
	;
	v224 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v224) < base.Ui64(int64(2)) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v232 = int32(8)
	goto L64
L63:
	;
	v232 = int32(0)
	goto L64
L64:
	;
	v233 = v225&int32(247) | v232
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v233)
	goto L48
L65:
	;
	goto L56
L66:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v256 = int32(1)
	v258 = v163 - v173
	v261 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v255, l0, v256, v256, v258&int32(65535))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L34
	} else {
		goto L67
	}
L67:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v263)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 516, 4))) = v261 - v265 - int32(7)
	v271 = v258 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v271)
	goto L43
}
