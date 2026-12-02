package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int64
	_ = v81
	var v84 int64
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v155 int32
	_ = v155
	var v158 int64
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v235 int64
	_ = v235
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v10 = v8 + int32(66)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = int64(56)
	v14 = int64(65280)
	v16 = int64(40)
	v19 = int64(16711680)
	v21 = int64(24)
	v23 = int64(4278190080)
	v25 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = l1<<(uint(v12)%64) | l1&v14<<(uint(v16)%64) | (l1&v19<<(uint(v21)%64) | l1&v23<<(uint(v25)%64)) | (int64(base.Ui64(l1)>>(uint(v25)%64))&v23 | int64(base.Ui64(l1)>>(uint(v21)%64))&v19 | (int64(base.Ui64(l1)>>(uint(v16)%64))&v14 | int64(base.Ui64(l1)>>(uint(v12)%64))))
	F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m, l0, l2, int32(0), int64(0), l3)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if l2 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	return
L5:
	;
	return
L6:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v290 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l3, l0, v286-int32(-64), int32(0))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L4
	} else {
		goto L59
	}
L7:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4)))
	F__Z11page_createP11buf_block_tP5mtr_tb(m, l0, l3, v53&int32(1))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	F__Z11page_createP11buf_block_tP5mtr_tb(m, l0, l3, int32(0))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L58
	}
L10:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v58&int32(16) == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v65 = v63 + int32(25)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v66&int32(1) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 26, 8)))
	if v180 == int64(0) {
		goto L6
	} else {
		goto L37
	}
L13:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v71 == int32(190) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v74 = int32(190)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v74)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v81) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L15
L17:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v155&int32(1) != 0 {
		goto L12
	} else {
		goto L35
	}
L18:
	;
	v84 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v84))
	goto L17
L19:
	;
	goto L20
L20:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v89 = v87 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v89)
	if v87&int32(3) == int32(1) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	goto L17
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v95 == int32(0) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v103 = v100
	v104 = v95 << (uint(int32(3)) % 32)
	goto L24
L24:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if v107 != l0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L21
L26:
	;
	v139 = int32(8)
	v142 = v104 - v139
	if v142 != 0 {
		v103 = v103 + v139
		v104 = v142
		goto L24
	} else {
		goto L34
	}
L27:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(4))), 0, 4)))
	if v111&int32(6) == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	if v111&int32(16) != 0 {
		goto L21
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(4))), 0, 4))) = v111 | int32(16)
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v123&int32(8) != 0 {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	v127 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v127) < base.Ui64(int64(2)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v135 = int32(8)
	goto L33
L32:
	;
	v135 = int32(0)
	goto L33
L33:
	;
	v136 = v128&int32(247) | v135
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v136)
	goto L17
L34:
	;
	goto L25
L35:
	;
	v158 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v159 = int32(1)
	v161 = v65 - v76
	v164 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v158, l0, v159, v159, v161&int32(65535))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v166)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 516, 4))) = v164 - v168 - int32(7)
	v174 = v161 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v174)
	goto L12
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 26, 8))) = int64(0)
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v189) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v263&int32(1) != 0 {
		goto L6
	} else {
		goto L56
	}
L39:
	;
	v192 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v192))
	goto L38
L40:
	;
	goto L41
L41:
	;
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v197 = v195 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v197)
	if v195&int32(3) == int32(1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	goto L38
L43:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v203 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v211 = v208
	v212 = v203 << (uint(int32(3)) % 32)
	goto L45
L45:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	if v215 != l0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L42
L47:
	;
	v247 = int32(8)
	v250 = v212 - v247
	if v250 != 0 {
		v211 = v211 + v247
		v212 = v250
		goto L45
	} else {
		goto L55
	}
L48:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4)))
	if v219&int32(6) == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	if v219&int32(16) != 0 {
		goto L42
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4))) = v219 | int32(16)
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if v231&int32(8) != 0 {
		goto L42
	} else {
		goto L51
	}
L51:
	;
	v235 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v235) < base.Ui64(int64(2)) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v243 = int32(8)
	goto L54
L53:
	;
	v243 = int32(0)
	goto L54
L54:
	;
	v244 = v236&int32(247) | v243
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v244)
	goto L38
L55:
	;
	goto L46
L56:
	;
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v269 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l3, v266, l0, int32(2), int32(26))
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L4
	} else {
		goto L57
	}
L57:
	;
	v271 = int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 2))) = uint16(v271)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 516, 4))) = v269 - v273 - int32(6)
	v278 = int32(34)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v278)
	goto L6
L58:
	;
	goto L6
L59:
	;
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l3, l0, v10, l1)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L4
	} else {
		goto L60
	}
L60:
	;
	return
}
func F__ZL18field_store_stringP5FieldPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if l1 == int32(0) {
		v7 = int32(0)
		if v4 == v7 {
			v31 = v7
			return v31
		} else {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
			v12 = v10 | v11
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))) = uint8(v12)
			return int32(0)
		}
	} else {
		if v4 != 0 {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
			v20 = v16 & (v17 ^ int32(-1))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))) = uint8(v20)
		} else {
		}
		v22 = F_strlen(m, l1)
		mBase = m.M
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, v22, v24)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = v27
			return v31
		}
	}
}
func F__ZL18insert_bulk_paramsP18Prepared_statementPPhS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v149 int32
	_ = v149
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	if v16 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v149
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v28 = v17
	goto L5
L3:
	;
	goto L4
L4:
	;
	v149 = int32(0)
	goto L1
L5:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if l3 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	F__ZN10Item_param5resetEv(m, v32)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
	if v37 == int32(3) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L9
L12:
	;
	v149 = int32(1)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v41 = int32(1)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42 + v41
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 272, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if base.Ui32(l2) < base.Ui32(v48) {
		v149 = v41
		goto L1
	} else {
		goto L15
	}
L15:
	;
	switch v46 {
	case 0:
		goto L20
	case 1:
		goto L19
	case 2:
		goto L18
	case 3:
		goto L17
	default:
		v149 = v41
		goto L1
	}
L16:
	;
	F__ZN10Item_param11sync_clonesEv(m, v32)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L10
	} else {
		goto L38
	}
L17:
	;
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 280, 1))) = uint8(v112)
	v117 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))) = uint8(v117)
	goto L36
L18:
	;
	v94 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 280, 1))) = uint8(v94)
	v98 = F__current_thd(m)
	mBase = m.M
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4058, 4))) = v100 | int32(262144)
	v104 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))) = uint8(v104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = int32(4)
	goto L32
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = int32(18519724)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	if v73&int32(4096) != 0 {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	if base.Ui32(l2) <= base.Ui32(v48) {
		v149 = v41
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 4))) = v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 460, 4)))
	m.T0[v55].(func(*base.Module, int32, int32, int32, int32))(m, v51, v32, l1, l2-v48)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4)))
	if v58 == int32(0) {
		v149 = v41
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v62 = F__ZN10Item_param17convert_str_valueEP3THD(m, v32, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	if v62 == int32(0) {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v149 = v41
	goto L1
L26:
	;
	v76 = int32(223)
	goto L28
L27:
	;
	v76 = int32(255)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v76
	v79 = v14 + int32(4)
	v80 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 2))) = uint16(v80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v80
	v84 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))) = uint8(v84)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 8))) = v86
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 120, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 108, 4))) = v84
	goto L29
L29:
	;
	goto L16
L30:
	;
	goto L16
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	goto L16
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	v127 = v28 + int32(4)
	if base.Ui32(v127) < base.Ui32(v17+v16<<(uint(int32(2))%32)) {
		v28 = v127
		goto L5
	} else {
		goto L39
	}
L39:
	;
	goto L6
}
func F__ZL18is_character_fieldP16Binlog_type_infoP5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v3 = int32(0)
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 2))))
	v7 = l0 + v4*int32(24)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	if v8 == v3 {
		v15 = v3
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		if v11 != 0 {
			v15 = v3
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			v15 = base.B2i32(v12 == int32(0))
		}
	}
	return v15
}
func F__ZL18log_checkpoint_lowyy(m *base.Module, l0 int64, l1 int64) {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v17 int64
	_ = v17
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v147 int64
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int64
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v327 int32
	_ = v327
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v364 int64
	_ = v364
	var v366 int64
	_ = v366
	var v368 int64
	_ = v368
	var v371 int64
	_ = v371
	var v373 int64
	_ = v373
	var v375 int64
	_ = v375
	var v377 int64
	_ = v377
	var v443 int64
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int64
	_ = v460
	var v461 int32
	_ = v461
	var v463 int64
	_ = v463
	var v470 int64
	_ = v470
	var v473 int64
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int64
	_ = v481
	var v487 int32
	_ = v487
	var v490 int64
	_ = v490
	var v493 int64
	_ = v493
	var v494 int64
	_ = v494
	var v498 int32
	_ = v498
	var v500 int64
	_ = v500
	var v501 int64
	_ = v501
	var v503 int64
	_ = v503
	var v508 int64
	_ = v508
	var v515 int64
	_ = v515
	var v516 int64
	_ = v516
	var v521 int64
	_ = v521
	var v528 int64
	_ = v528
	var v529 int64
	_ = v529
	var v534 int64
	_ = v534
	var v541 int64
	_ = v541
	var v542 int64
	_ = v542
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int64
	_ = v549
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v661 int32
	_ = v661
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v679 int64
	_ = v679
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v753 int32
	_ = v753
	var v754 int64
	_ = v754
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v766 int64
	_ = v766
	var v767 int32
	_ = v767
	var v769 int64
	_ = v769
	var v776 int64
	_ = v776
	var v779 int64
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int64
	_ = v787
	var v793 int32
	_ = v793
	var v796 int64
	_ = v796
	var v799 int64
	_ = v799
	var v800 int64
	_ = v800
	var v804 int32
	_ = v804
	var v806 int64
	_ = v806
	var v807 int64
	_ = v807
	var v809 int64
	_ = v809
	var v814 int64
	_ = v814
	var v821 int64
	_ = v821
	var v822 int64
	_ = v822
	var v827 int64
	_ = v827
	var v834 int64
	_ = v834
	var v835 int64
	_ = v835
	var v840 int64
	_ = v840
	var v847 int64
	_ = v847
	var v848 int64
	_ = v848
	var v850 int32
	_ = v850
	var v855 int64
	_ = v855
	var v860 int32
	_ = v860
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v909 int32
	_ = v909
	var v912 int64
	_ = v912
	var v916 int32
	_ = v916
	var v923 int32
	_ = v923
	var v929 int32
	_ = v929
	var v936 int32
	_ = v936
	var v939 int32
	_ = v939
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v953 int32
	_ = v953
	var v956, v956__h uint64
	_, _ = v956, v956__h
	var v957 int32
	_ = v957
	var v961, v961__h uint64
	_, _ = v961, v961__h
	var v964 int64
	_ = v964
	var v966 int64
	_ = v966
	var v968 int64
	_ = v968
	var v971 int64
	_ = v971
	var v973 int64
	_ = v973
	var v975 int64
	_ = v975
	var v977 int64
	_ = v977
	var v1005 int32
	_ = v1005
	var v1012 int32
	_ = v1012
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1031, v1031__h uint64
	_, _ = v1031, v1031__h
	var v1035 int32
	_ = v1035
	var v1044 int64
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1061 int64
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1064 int64
	_ = v1064
	var v1071 int64
	_ = v1071
	var v1074 int64
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1082 int64
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1091 int64
	_ = v1091
	var v1094 int64
	_ = v1094
	var v1095 int64
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1101 int64
	_ = v1101
	var v1102 int64
	_ = v1102
	var v1104 int64
	_ = v1104
	var v1109 int64
	_ = v1109
	var v1116 int64
	_ = v1116
	var v1117 int64
	_ = v1117
	var v1122 int64
	_ = v1122
	var v1129 int64
	_ = v1129
	var v1130 int64
	_ = v1130
	var v1135 int64
	_ = v1135
	var v1142 int64
	_ = v1142
	var v1143 int64
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1149 int32
	_ = v1149
	var v1150 int64
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1162 int32
	_ = v1162
	var v1166 int32
	_ = v1166
	var v1169 int32
	_ = v1169
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1198 int32
	_ = v1198
	var v1203 int32
	_ = v1203
	var v1208 int32
	_ = v1208
	var v1214 int32
	_ = v1214
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1227 int32
	_ = v1227
	var v1232 int32
	_ = v1232
	var v1238 int32
	_ = v1238
	var v1244 int32
	_ = v1244
	var v1246 int32
	_ = v1246
	var v1251 int32
	_ = v1251
	var v1256 int32
	_ = v1256
	var v1262 int32
	_ = v1262
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1273 int32
	_ = v1273
	var v1279 int32
	_ = v1279
	var v1280 int64
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1287 int32
	_ = v1287
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1319 int32
	_ = v1319
	var v1321 int32
	_ = v1321
	var v1326 int32
	_ = v1326
	var v1331 int32
	_ = v1331
	var v1337 int32
	_ = v1337
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1354 int32
	_ = v1354
	var v1355 int64
	_ = v1355
	var v1361 int32
	_ = v1361
	var v1364 int32
	_ = v1364
	var v1367 int64
	_ = v1367
	var v1368 int32
	_ = v1368
	var v1370 int64
	_ = v1370
	var v1377 int64
	_ = v1377
	var v1380 int64
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1388 int64
	_ = v1388
	var v1394 int32
	_ = v1394
	var v1397 int64
	_ = v1397
	var v1400 int64
	_ = v1400
	var v1401 int64
	_ = v1401
	var v1405 int32
	_ = v1405
	var v1407 int64
	_ = v1407
	var v1408 int64
	_ = v1408
	var v1410 int64
	_ = v1410
	var v1415 int64
	_ = v1415
	var v1422 int64
	_ = v1422
	var v1423 int64
	_ = v1423
	var v1428 int64
	_ = v1428
	var v1435 int64
	_ = v1435
	var v1436 int64
	_ = v1436
	var v1441 int64
	_ = v1441
	var v1448 int64
	_ = v1448
	var v1449 int64
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1456 int64
	_ = v1456
	var v1461 int32
	_ = v1461
	var v1470 int32
	_ = v1470
	var v1479 int32
	_ = v1479
	var v1486 int32
	_ = v1486
	var v1490 int32
	_ = v1490
	var v1494 int32
	_ = v1494
	var v1497 int64
	_ = v1497
	var v1505 int32
	_ = v1505
	var v1507 int32
	_ = v1507
	var v1508 int32
	_ = v1508
	var v1509 int32
	_ = v1509
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1536 int32
	_ = v1536
	var v1538 int32
	_ = v1538
	var v1544 int32
	_ = v1544
	var v1550 int32
	_ = v1550
	var v1554 int32
	_ = v1554
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1578 int32
	_ = v1578
	var v1588 int32
	_ = v1588
	var v1589 int64
	_ = v1589
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1594 int32
	_ = v1594
	var v1601 int64
	_ = v1601
	var v1608 int32
	_ = v1608
	var v1613 int32
	_ = v1613
	var v1616 int32
	_ = v1616
	var v1620 int32
	_ = v1620
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1631 int32
	_ = v1631
	var v1633 int32
	_ = v1633
	var v1636 int32
	_ = v1636
	var v1638 int32
	_ = v1638
	var v1640 int32
	_ = v1640
	var v1642 int32
	_ = v1642
	var v1645 int32
	_ = v1645
	var v1647 int32
	_ = v1647
	var v1650 int32
	_ = v1650
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1656 int64
	_ = v1656
	var v1661 int32
	_ = v1661
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1673 int32
	_ = v1673
	var v1675 int32
	_ = v1675
	var v1677 int32
	_ = v1677
	var v1682 int32
	_ = v1682
	var v1686 int32
	_ = v1686
	var v1690 int64
	_ = v1690
	var v1692 int32
	_ = v1692
	var v1697 int64
	_ = v1697
	var v1699 int64
	_ = v1699
	var v1700 int64
	_ = v1700
	var v1701 int64
	_ = v1701
	var v1702 int64
	_ = v1702
	var v1707 int32
	_ = v1707
	var v1710 int64
	_ = v1710
	var v1712 int64
	_ = v1712
	var v1713 int64
	_ = v1713
	var v1722 int64
	_ = v1722
	var v1724, v1724__h uint64
	_, _ = v1724, v1724__h
	var v1725 int32
	_ = v1725
	var v1728 int64
	_ = v1728
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1752 int64
	_ = v1752
	var v1756 int32
	_ = v1756
	var v1760 int32
	_ = v1760
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1772 int32
	_ = v1772
	var v1773 int32
	_ = v1773
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1788 int32
	_ = v1788
	var v1801 int32
	_ = v1801
	var v1806 int32
	_ = v1806
	var v1808 int32
	_ = v1808
	v1 = l0
	v17 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	if v17 != v1 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return
L2:
	;
	v75 = m.G0
	v77 = v75 - int32(720)
	m.G0 = v77
	goto L29
L3:
	;
	if v1 != l1 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L12
L6:
	;
	v22 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744208), int32(0), 8)))))
	if v22 != int64(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v26 = int32(0)
	v27 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8)))))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	if v31 < v26 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v34 = int64(8)
	goto L10
L9:
	;
	v34 = int64(0)
	goto L10
L10:
	;
	if v1 != v27+v34+int64(16) {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	goto L5
L12:
	;
	v39 = int32(27744040)
	goto L16
L15:
	;
	goto L1
L16:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v51 = int32(1)
	v55 = v50 & int32(2147483647)
	if v55 != v51 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v62 != 0 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v58 = v50 - v51
	goto L20
L19:
	;
	v58 = int32(0)
	goto L20
L20:
	;
	if v55 != int32(2147483647) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v62 = v58
	goto L23
L22:
	;
	v62 = int32(0)
	goto L23
L23:
	;
	v64 = base.AtomicRmwCmpxchg32(m, v39, int32(0), v50, v62)
	if v64 != v50 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	goto L17
L25:
	;
	goto L15
L26:
	;
	v66 = int32(0)
	if base.B2i32(v49 == v66)&base.B2i32(v66 <= v50) != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	F___wasilibc_futex_wake_wasix(m, v39, v55)
	mBase = m.M
	goto L25
L28:
	;
	goto L55
L29:
	;
	v79 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 688, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 160, 4))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4))) = v77 + int32(32)
	v94 = v77 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 176, 4))) = v94
	v97 = v77 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 168, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 164, 4))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 172, 4))) = v94
	goto L32
L31:
	;
	m.ExcPending = 0
	m.G0 = v77
	F__ZSt9terminatev(m)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L53
	} else {
		goto L54
	}
L32:
	;
	v101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 688, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 160, 4))) = v101
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 2))) = uint16(v101)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v101
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = v101
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 712, 4))) = v101
	v118 = v77 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 176, 4))) = v118
	v121 = v77 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 168, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 164, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 172, 4))) = v118
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 6, 1))))
	v127 = v125 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 6, 1))) = uint8(v127)
	goto L33
L33:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739488, 0, 4)))
	v134 = v130
	v138 = int32(1048568)
	goto L34
L34:
	;
	if v134 == int32(18739488) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v147 = F__ZN5mtr_t12commit_filesEy(m, v77, v1)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L31
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 28, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v156 = F_strlen(m, v155)
	mBase = m.M
	if base.Ui32(v138) <= base.Ui32(v156) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	F__ZN5mtr_tD2Ev(m, v77)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L31
	} else {
		goto L40
	}
L40:
	;
	m.G0 = v77 + int32(720)
	goto L28
L41:
	;
	v159 = F__ZN5mtr_t12commit_filesEy(m, v77, int64(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L31
	} else {
		goto L44
	}
L42:
	;
	v190 = v138
	goto L43
L43:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v134 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v162 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 688, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 160, 4))) = v162
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 2))) = uint16(v162)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 712, 4))) = v162
	v179 = v77 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 176, 4))) = v179
	v182 = v77 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 168, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 164, 4))) = v182
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 172, 4))) = v179
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 6, 1))))
	v188 = v186 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 6, 1))) = uint8(v188)
	goto L45
L45:
	;
	v190 = int32(1048568)
	goto L43
L46:
	;
	v195 = v134 - int32(24)
	goto L48
L47:
	;
	v195 = int32(0)
	goto L48
L48:
	;
	v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 40, 8)))
	if base.Ui64(v196) <= base.Ui64(v1) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 40, 8))) = int64(0)
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4))) = v200
	goto L51
L50:
	;
	goto L51
L51:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 8, 4)))
	v209 = F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m, v77, int32(176), v207, v155, int32(0))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L31
	} else {
		goto L52
	}
L52:
	;
	v134 = v191
	v138 = v190 - v209
	goto L34
L53:
	;
	return
L54:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L55:
	;
	v224 = int32(27744040)
	goto L59
L56:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v147, int32(1), int32(0))
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L53
	} else {
		goto L71
	}
L58:
	;
	goto L56
L59:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v236 = int32(1)
	v240 = v235 & int32(2147483647)
	if v240 != v236 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v247 != 0 {
		goto L68
	} else {
		goto L69
	}
L61:
	;
	v243 = v235 - v236
	goto L63
L62:
	;
	v243 = int32(0)
	goto L63
L63:
	;
	if v240 != int32(2147483647) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v247 = v243
	goto L66
L65:
	;
	v247 = int32(0)
	goto L66
L66:
	;
	v249 = base.AtomicRmwCmpxchg32(m, v224, int32(0), v235, v247)
	if v249 != v235 {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	goto L60
L68:
	;
	goto L58
L69:
	;
	v251 = int32(0)
	if base.B2i32(v234 == v251)&base.B2i32(v251 <= v235) != 0 {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	F___wasilibc_futex_wake_wasix(m, v224, v240)
	mBase = m.M
	goto L68
L71:
	;
	goto L72
L72:
	;
	v264 = int32(27744040)
	v267 = F___pthread_rwlock_trywrlock(m, v264)
	mBase = m.M
	if v267 != int32(10) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v336 = m.G0
	v338 = v336 - int32(208)
	m.G0 = v338
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744264, 0, 4)))
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744029, 0, 1))))
	if v345&int32(1) != 0 {
		goto L100
	} else {
		goto L101
	}
L75:
	;
	goto L73
L76:
	;
	goto L75
L77:
	;
	v272 = int32(-100)
	goto L78
L78:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v274 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v287 = F___pthread_rwlock_trywrlock(m, v264)
	mBase = m.M
	if v287 != int32(10) {
		goto L76
	} else {
		goto L86
	}
L80:
	;
	goto L79
L81:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v277 != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v278 = base.AtomicFence(m)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v279 == int32(0) {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v282 != 0 {
		goto L80
	} else {
		goto L84
	}
L84:
	;
	v283 = base.AtomicFence(m)
	v285 = v272 + int32(2)
	if v285 != 0 {
		v272 = v285
		goto L78
	} else {
		goto L85
	}
L85:
	;
	goto L80
L86:
	;
	goto L87
L87:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v293 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L76
L89:
	;
	v327 = F___pthread_rwlock_trywrlock(m, v264)
	mBase = m.M
	if v327 == int32(10) {
		goto L87
	} else {
		goto L99
	}
L90:
	;
	goto L91
L91:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v303 = base.AtomicRmwCmpxchg32(m, v264, int32(4), v299, v299+int32(1))
	if v299 != v303 {
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v306 = v293 | int32(-2147483648)
	v308 = base.AtomicRmwCmpxchg32(m, v264, int32(0), v293, v306)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v310 = F___timedwait(m, v264, v306)
	mBase = m.M
	goto L94
L93:
	;
	goto L92
L94:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v318 = base.AtomicRmwCmpxchg32(m, v264, int32(4), v314, v314-int32(1))
	if v314 != v318 {
		goto L94
	} else {
		goto L96
	}
L95:
	;
	if v310 == int32(0) {
		goto L89
	} else {
		goto L97
	}
L96:
	;
	goto L95
L97:
	;
	if v310 != int32(27) {
		goto L76
	} else {
		goto L98
	}
L98:
	;
	goto L89
L99:
	;
	goto L88
L100:
	;
	v348 = int32(8192)
	goto L102
L101:
	;
	v348 = int32(4096)
	goto L102
L102:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
	if v353 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v354 = v341
	goto L105
L104:
	;
	v354 = v348 + v350
	goto L105
L105:
	;
	v355, v355__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v354, int32(48), v355, v355__h)
	base.Simd_p_v128_store(m, v354, int32(32), v355, v355__h)
	base.Simd_p_v128_store(m, v354, int32(16), v355, v355__h)
	v364 = int64(56)
	v366 = int64(65280)
	v368 = int64(40)
	v371 = int64(16711680)
	v373 = int64(24)
	v375 = int64(4278190080)
	v377 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 8, 8))) = l1<<(uint(v364)%64) | l1&v366<<(uint(v368)%64) | (l1&v371<<(uint(v373)%64) | l1&v375<<(uint(v377)%64)) | (int64(base.Ui64(l1)>>(uint(v377)%64))&v375 | int64(base.Ui64(l1)>>(uint(v373)%64))&v371 | (int64(base.Ui64(l1)>>(uint(v368)%64))&v366 | int64(base.Ui64(l1)>>(uint(v364)%64))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 8))) = v1<<(uint(v364)%64) | v1&v366<<(uint(v368)%64) | (v1&v371<<(uint(v373)%64) | v1&v375<<(uint(v377)%64)) | (int64(base.Ui64(v1)>>(uint(v377)%64))&v375 | int64(base.Ui64(v1)>>(uint(v373)%64))&v371 | (int64(base.Ui64(v1)>>(uint(v368)%64))&v366 | int64(base.Ui64(v1)>>(uint(v364)%64))))
	goto L109
L106:
	;
	m.G0 = v338 + int32(208)
	goto L1
L107:
	;
	F__ZN2ib4infoD2Ev(m, v1766)
	mBase = m.M
	v1808 = m.ExcPending
	if v1808 != 0 {
		goto L53
	} else {
		goto L315
	}
L108:
	;
	F__Z15buf_flush_aheadyb(m, l1+int64(1), int32(0))
	mBase = m.M
	v1806 = m.ExcPending
	if v1806 != 0 {
		goto L53
	} else {
		goto L314
	}
L109:
	;
	v443 = base.I64_extend_i32_u(int32(-1))
	v444 = v354 + int32(60)
	v448 = (v354 + int32(15)) & int32(-16)
	if base.Ui32(v444) < base.Ui32(v448) {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	m.ExcPending = 0
	m.G0 = v338
	F__ZSt9terminatev(m)
	mBase = m.M
	v1801 = m.ExcPending
	if v1801 != 0 {
		goto L53
	} else {
		goto L313
	}
L112:
	;
	v866 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 60, 4))) = int32(base.Ui32((base.I32_rotr(v860, int32(16))^v860)&int32(-16711936))>>(uint(v866)%32)) ^ base.I32_rotr(v860, v866)
	goto L156
L113:
	;
	v552 = v444 - v548
	if int32(16) <= v552 {
		goto L131
	} else {
		goto L132
	}
L114:
	;
	v548 = v354
	v549 = v443
	goto L113
L115:
	;
	goto L116
L116:
	;
	if v354 == v448 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v548 = v354
	v549 = v443
	goto L113
L118:
	;
	goto L119
L119:
	;
	v451 = int32(0)
	v454 = (v451 - v354) & int32(3)
	if v454 == v451 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v354-v448) {
		v548 = v448
		v549 = v481
		goto L113
	} else {
		goto L127
	}
L121:
	;
	v478 = v354
	v481 = v443
	goto L120
L122:
	;
	goto L123
L123:
	;
	v457 = v354
	v460 = v443
	v461 = v454
	goto L124
L124:
	;
	v463 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	v470 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v463^v460&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v473 = v470 ^ int64(base.Ui64(v460)>>(uint(int64(8))%64))
	v474 = int32(1)
	v475 = v457 + v474
	v477 = v461 - v474
	if v477 != 0 {
		v457 = v475
		v460 = v473
		v461 = v477
		goto L124
	} else {
		goto L126
	}
L125:
	;
	v478 = v475
	v481 = v473
	goto L120
L126:
	;
	goto L125
L127:
	;
	v487 = v478
	v490 = v481
	goto L128
L128:
	;
	v493 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	v494 = int64(255)
	v498 = int32(2)
	v500 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v493^v490&v494)<<(uint(v498)%32))), 16320896, 4))))
	v501 = int64(8)
	v503 = v500 ^ int64(base.Ui64(v490)>>(uint(v501)%64))
	v508 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+int32(1))), 0, 1))))
	v515 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v508^v503&v494)<<(uint(v498)%32))), 16320896, 4))))
	v516 = int64(base.Ui64(v503)>>(uint(v501)%64)) ^ v515
	v521 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+v498)), 0, 1))))
	v528 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v521^v516&v494)<<(uint(v498)%32))), 16320896, 4))))
	v529 = int64(base.Ui64(v516)>>(uint(v501)%64)) ^ v528
	v534 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487+int32(3))), 0, 1))))
	v541 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v534^v529&v494)<<(uint(v498)%32))), 16320896, 4))))
	v542 = int64(base.Ui64(v529)>>(uint(v501)%64)) ^ v541
	v544 = v487 + int32(4)
	if v544 != v448 {
		v487 = v544
		v490 = v542
		goto L128
	} else {
		goto L130
	}
L129:
	;
	v548 = v448
	v549 = v542
	goto L113
L130:
	;
	goto L129
L131:
	;
	v557 = base.I32_wrap_i64(v549)
	v559 = v548
	v561 = v444 - v548
	goto L134
L132:
	;
	v678 = v548
	v679 = v549
	v680 = v552
	goto L133
L133:
	;
	if int32(8) <= v680 {
		goto L137
	} else {
		goto L138
	}
L134:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+int32(12))), 0, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+int32(8))), 0, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559+int32(4))), 0, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v573 = v572 ^ v557
	v574 = int32(6)
	v576 = int32(1020)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v573)>>(uint(v574)%32))&v576)), 16322944, 4)))
	v579 = int32(255)
	v581 = int32(2)
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573&v579<<(uint(v581)%32))), 16321920, 4)))
	v585 = int32(14)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v573)>>(uint(v585)%32))&v576)), 16323968, 4)))
	v591 = int32(22)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v573)>>(uint(v591)%32))&v576)), 16320896, 4)))
	v597 = v571 ^ (v578 ^ v583 ^ v589 ^ v595)
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v597)>>(uint(v574)%32))&v576)), 16322944, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597&v579<<(uint(v581)%32))), 16321920, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v597)>>(uint(v585)%32))&v576)), 16323968, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v597)>>(uint(v591)%32))&v576)), 16320896, 4)))
	v621 = v568 ^ (v602 ^ v607 ^ v613 ^ v619)
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v621)>>(uint(v574)%32))&v576)), 16322944, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621&v579<<(uint(v581)%32))), 16321920, 4)))
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v621)>>(uint(v585)%32))&v576)), 16323968, 4)))
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v621)>>(uint(v591)%32))&v576)), 16320896, 4)))
	v645 = v565 ^ (v626 ^ v631 ^ v637 ^ v643)
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v645)>>(uint(v574)%32))&v576)), 16322944, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645&v579<<(uint(v581)%32))), 16321920, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v645)>>(uint(v585)%32))&v576)), 16323968, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v645)>>(uint(v591)%32))&v576)), 16320896, 4)))
	v668 = v650 ^ v655 ^ v661 ^ v667
	v669 = int32(16)
	v670 = v559 + v669
	v672 = v561 - v669
	if int32(15) < v672 {
		v557 = v668
		v559 = v670
		v561 = v672
		goto L134
	} else {
		goto L136
	}
L135:
	;
	v678 = v670
	v679 = base.I64_extend_i32_u(v668)
	v680 = v672
	goto L133
L136:
	;
	goto L135
L137:
	;
	v686 = base.I32_wrap_i64(v679)
	v688 = v678
	v690 = v444 - v678
	goto L140
L138:
	;
	v753 = v678
	v754 = v679
	goto L139
L139:
	;
	if v753 == v444 {
		v855 = v754
		goto L143
	} else {
		goto L144
	}
L140:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+int32(4))), 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v696 = v695 ^ v686
	v697 = int32(6)
	v699 = int32(1020)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v696)>>(uint(v697)%32))&v699)), 16322944, 4)))
	v702 = int32(255)
	v704 = int32(2)
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696&v702<<(uint(v704)%32))), 16321920, 4)))
	v708 = int32(14)
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v696)>>(uint(v708)%32))&v699)), 16323968, 4)))
	v714 = int32(22)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v696)>>(uint(v714)%32))&v699)), 16320896, 4)))
	v720 = v694 ^ (v701 ^ v706 ^ v712 ^ v718)
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v720)>>(uint(v697)%32))&v699)), 16322944, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720&v702<<(uint(v704)%32))), 16321920, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v720)>>(uint(v708)%32))&v699)), 16323968, 4)))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v720)>>(uint(v714)%32))&v699)), 16320896, 4)))
	v743 = v725 ^ v730 ^ v736 ^ v742
	v744 = int32(8)
	v745 = v688 + v744
	v747 = v690 - v744
	if int32(7) < v747 {
		v686 = v743
		v688 = v745
		v690 = v747
		goto L140
	} else {
		goto L142
	}
L141:
	;
	v753 = v745
	v754 = base.I64_extend_i32_u(v743)
	goto L139
L142:
	;
	goto L141
L143:
	;
	v860 = base.I32_wrap_i64(v855) ^ int32(-1)
	goto L112
L144:
	;
	v760 = (v444 - v753) & int32(3)
	if v760 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v753-v444) {
		v855 = v787
		goto L143
	} else {
		goto L152
	}
L146:
	;
	v784 = v753
	v787 = v754
	goto L145
L147:
	;
	goto L148
L148:
	;
	v763 = v753
	v766 = v754
	v767 = v760
	goto L149
L149:
	;
	v769 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 1))))
	v776 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v769^v766&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v779 = v776 ^ int64(base.Ui64(v766)>>(uint(int64(8))%64))
	v780 = int32(1)
	v781 = v763 + v780
	v783 = v767 - v780
	if v783 != 0 {
		v763 = v781
		v766 = v779
		v767 = v783
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v784 = v781
	v787 = v779
	goto L145
L151:
	;
	goto L150
L152:
	;
	v793 = v784
	v796 = v787
	goto L153
L153:
	;
	v799 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 1))))
	v800 = int64(255)
	v804 = int32(2)
	v806 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v799^v796&v800)<<(uint(v804)%32))), 16320896, 4))))
	v807 = int64(8)
	v809 = v806 ^ int64(base.Ui64(v796)>>(uint(v807)%64))
	v814 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+int32(1))), 0, 1))))
	v821 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v814^v809&v800)<<(uint(v804)%32))), 16320896, 4))))
	v822 = int64(base.Ui64(v809)>>(uint(v807)%64)) ^ v821
	v827 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v804)), 0, 1))))
	v834 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v827^v822&v800)<<(uint(v804)%32))), 16320896, 4))))
	v835 = int64(base.Ui64(v822)>>(uint(v807)%64)) ^ v834
	v840 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+int32(3))), 0, 1))))
	v847 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v840^v835&v800)<<(uint(v804)%32))), 16320896, 4))))
	v848 = int64(base.Ui64(v835)>>(uint(v807)%64)) ^ v847
	v850 = v793 + int32(4)
	if v850 != v444 {
		v793 = v850
		v796 = v848
		goto L153
	} else {
		goto L155
	}
L154:
	;
	v855 = v848
	goto L143
L155:
	;
	goto L154
L156:
	;
	v872 = int32(27744040)
	goto L160
L157:
	;
	F__Z27log_write_and_flush_preparev(m)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L111
	} else {
		goto L172
	}
L159:
	;
	goto L157
L160:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v884 = int32(1)
	v888 = v883 & int32(2147483647)
	if v888 != v884 {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	if v895 != 0 {
		goto L169
	} else {
		goto L170
	}
L162:
	;
	v891 = v883 - v884
	goto L164
L163:
	;
	v891 = int32(0)
	goto L164
L164:
	;
	if v888 != int32(2147483647) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v895 = v891
	goto L167
L166:
	;
	v895 = int32(0)
	goto L167
L167:
	;
	v897 = base.AtomicRmwCmpxchg32(m, v872, int32(0), v883, v895)
	if v897 != v883 {
		goto L160
	} else {
		goto L168
	}
L168:
	;
	goto L161
L169:
	;
	goto L159
L170:
	;
	v899 = int32(0)
	if base.B2i32(v882 == v899)&base.B2i32(v899 <= v883) != 0 {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	F___wasilibc_futex_wake_wasix(m, v872, v888)
	mBase = m.M
	goto L169
L172:
	;
	v912 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744208), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 192, 8))) = v912
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 184, 4))) = v354
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 188, 4))) = v916
	F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744180), base.I64_extend_i32_u(v348), v338+int32(184))
	mBase = m.M
	v923 = m.ExcPending
	if v923 != 0 {
		goto L111
	} else {
		goto L173
	}
L173:
	;
	if base.Ui64(v912) < base.Ui64(int64(2)) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v1505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744233, 0, 1))))
	if v1505 != 0 {
		goto L238
	} else {
		goto L239
	}
L175:
	;
	if base.Ui64(v1) < base.Ui64(v912) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 176, 4))) = v354
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 180, 4))) = v929
	F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744184), int64(4096), v338+int32(176))
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		goto L111
	} else {
		goto L177
	}
L177:
	;
	v939 = int32(4096)
	v941 = F___wrap_posix_memalign(m, v338+int32(28), v939, v939)
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L111
	} else {
		goto L178
	}
L178:
	;
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 28, 4)))
	v944 = int32(0)
	base.MemoryFill(m, v943, v944, int32(4096))
	v947 = int32(27744228)
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	v953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
	v957 = int32(16)
	base.Simd_p_fx677(m, v943)
	v964 = int64(56)
	v966 = int64(65280)
	v968 = int64(40)
	v971 = int64(16711680)
	v973 = int64(24)
	v975 = int64(4278190080)
	v977 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 8, 8))) = v912<<(uint(v964)%64) | v912&v966<<(uint(v968)%64) | (v912&v971<<(uint(v973)%64) | v912&v975<<(uint(v977)%64)) | (int64(base.Ui64(v912)>>(uint(v977)%64))&v975 | int64(base.Ui64(v912)>>(uint(v973)%64))&v971 | (int64(base.Ui64(v912)>>(uint(v968)%64))&v966 | int64(base.Ui64(v912)>>(uint(v964)%64))))
	v1005 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 0, 4))) = int32(base.Ui32((v953^base.I32_rotr(v953, v957))&int32(-16711936))>>(uint(v1005)%32)) ^ base.I32_rotr(v953, v1005)
	goto L179
L179:
	;
	if int32(base.Ui32(v948)>>(uint(int32(31))%32)) != 0 {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	v1470 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v943)), 508, 4))) = int32(base.Ui32((v1461^base.I32_rotr(v1461, int32(16)))&int32(-16711936))>>(uint(v1470)%32)) ^ base.I32_rotr(v1461, v1470)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 172, 4))) = int32(4096)
	if v941 != 0 {
		goto L230
	} else {
		goto L231
	}
L182:
	;
	v1012 = v943 + int32(48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 4))) = int32(16777216)
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547908, 0, 4)))
	v1023 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 4, 4))) = int32(base.Ui32((v1017^base.I32_rotr(v1017, int32(16)))&int32(-16711936))>>(uint(v1023)%32)) ^ base.I32_rotr(v1017, v1023)
	base.Simd_p_fx678(m, v1012)
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547944, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 24, 4))) = v1035
	goto L185
L183:
	;
	goto L184
L184:
	;
	v1044 = base.I64_extend_i32_u(int32(-1))
	v1045 = v943 + int32(508)
	v1049 = (v943 + int32(15)) & int32(-16)
	if base.Ui32(v1045) < base.Ui32(v1049) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	goto L184
L186:
	;
	goto L180
L187:
	;
	v1153 = v1045 - v1149
	if int32(16) <= v1153 {
		goto L205
	} else {
		goto L206
	}
L188:
	;
	v1149 = v943
	v1150 = v1044
	goto L187
L189:
	;
	goto L190
L190:
	;
	if v943 == v1049 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v1149 = v943
	v1150 = v1044
	goto L187
L192:
	;
	goto L193
L193:
	;
	v1052 = int32(0)
	v1055 = (v1052 - v943) & int32(3)
	if v1055 == v1052 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v943-v1049) {
		v1149 = v1049
		v1150 = v1082
		goto L187
	} else {
		goto L201
	}
L195:
	;
	v1079 = v943
	v1082 = v1044
	goto L194
L196:
	;
	goto L197
L197:
	;
	v1058 = v943
	v1061 = v1044
	v1062 = v1055
	goto L198
L198:
	;
	v1064 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 0, 1))))
	v1071 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1064^v1061&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1074 = v1071 ^ int64(base.Ui64(v1061)>>(uint(int64(8))%64))
	v1075 = int32(1)
	v1076 = v1058 + v1075
	v1078 = v1062 - v1075
	if v1078 != 0 {
		v1058 = v1076
		v1061 = v1074
		v1062 = v1078
		goto L198
	} else {
		goto L200
	}
L199:
	;
	v1079 = v1076
	v1082 = v1074
	goto L194
L200:
	;
	goto L199
L201:
	;
	v1088 = v1079
	v1091 = v1082
	goto L202
L202:
	;
	v1094 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 1))))
	v1095 = int64(255)
	v1099 = int32(2)
	v1101 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1094^v1091&v1095)<<(uint(v1099)%32))), 16320896, 4))))
	v1102 = int64(8)
	v1104 = v1101 ^ int64(base.Ui64(v1091)>>(uint(v1102)%64))
	v1109 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088+int32(1))), 0, 1))))
	v1116 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1109^v1104&v1095)<<(uint(v1099)%32))), 16320896, 4))))
	v1117 = int64(base.Ui64(v1104)>>(uint(v1102)%64)) ^ v1116
	v1122 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088+v1099)), 0, 1))))
	v1129 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1122^v1117&v1095)<<(uint(v1099)%32))), 16320896, 4))))
	v1130 = int64(base.Ui64(v1117)>>(uint(v1102)%64)) ^ v1129
	v1135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088+int32(3))), 0, 1))))
	v1142 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1135^v1130&v1095)<<(uint(v1099)%32))), 16320896, 4))))
	v1143 = int64(base.Ui64(v1130)>>(uint(v1102)%64)) ^ v1142
	v1145 = v1088 + int32(4)
	if v1145 != v1049 {
		v1088 = v1145
		v1091 = v1143
		goto L202
	} else {
		goto L204
	}
L203:
	;
	v1149 = v1049
	v1150 = v1143
	goto L187
L204:
	;
	goto L203
L205:
	;
	v1158 = base.I32_wrap_i64(v1150)
	v1160 = v1149
	v1162 = v1045 - v1149
	goto L208
L206:
	;
	v1279 = v1149
	v1280 = v1150
	v1281 = v1153
	goto L207
L207:
	;
	if int32(8) <= v1281 {
		goto L211
	} else {
		goto L212
	}
L208:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160+int32(12))), 0, 4)))
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160+int32(8))), 0, 4)))
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160+int32(4))), 0, 4)))
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 0, 4)))
	v1174 = v1173 ^ v1158
	v1175 = int32(6)
	v1177 = int32(1020)
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1174)>>(uint(v1175)%32))&v1177)), 16322944, 4)))
	v1180 = int32(255)
	v1182 = int32(2)
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174&v1180<<(uint(v1182)%32))), 16321920, 4)))
	v1186 = int32(14)
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1174)>>(uint(v1186)%32))&v1177)), 16323968, 4)))
	v1192 = int32(22)
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1174)>>(uint(v1192)%32))&v1177)), 16320896, 4)))
	v1198 = v1172 ^ (v1179 ^ v1184 ^ v1190 ^ v1196)
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1198)>>(uint(v1175)%32))&v1177)), 16322944, 4)))
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198&v1180<<(uint(v1182)%32))), 16321920, 4)))
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1198)>>(uint(v1186)%32))&v1177)), 16323968, 4)))
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1198)>>(uint(v1192)%32))&v1177)), 16320896, 4)))
	v1222 = v1169 ^ (v1203 ^ v1208 ^ v1214 ^ v1220)
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1222)>>(uint(v1175)%32))&v1177)), 16322944, 4)))
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222&v1180<<(uint(v1182)%32))), 16321920, 4)))
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1222)>>(uint(v1186)%32))&v1177)), 16323968, 4)))
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1222)>>(uint(v1192)%32))&v1177)), 16320896, 4)))
	v1246 = v1166 ^ (v1227 ^ v1232 ^ v1238 ^ v1244)
	v1251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1246)>>(uint(v1175)%32))&v1177)), 16322944, 4)))
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1246&v1180<<(uint(v1182)%32))), 16321920, 4)))
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1246)>>(uint(v1186)%32))&v1177)), 16323968, 4)))
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1246)>>(uint(v1192)%32))&v1177)), 16320896, 4)))
	v1269 = v1251 ^ v1256 ^ v1262 ^ v1268
	v1270 = int32(16)
	v1271 = v1160 + v1270
	v1273 = v1162 - v1270
	if int32(15) < v1273 {
		v1158 = v1269
		v1160 = v1271
		v1162 = v1273
		goto L208
	} else {
		goto L210
	}
L209:
	;
	v1279 = v1271
	v1280 = base.I64_extend_i32_u(v1269)
	v1281 = v1273
	goto L207
L210:
	;
	goto L209
L211:
	;
	v1287 = base.I32_wrap_i64(v1280)
	v1289 = v1279
	v1291 = v1045 - v1279
	goto L214
L212:
	;
	v1354 = v1279
	v1355 = v1280
	goto L213
L213:
	;
	if v1354 == v1045 {
		v1456 = v1355
		goto L217
	} else {
		goto L218
	}
L214:
	;
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289+int32(4))), 0, 4)))
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1289)), 0, 4)))
	v1297 = v1296 ^ v1287
	v1298 = int32(6)
	v1300 = int32(1020)
	v1302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1297)>>(uint(v1298)%32))&v1300)), 16322944, 4)))
	v1303 = int32(255)
	v1305 = int32(2)
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1297&v1303<<(uint(v1305)%32))), 16321920, 4)))
	v1309 = int32(14)
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1297)>>(uint(v1309)%32))&v1300)), 16323968, 4)))
	v1315 = int32(22)
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1297)>>(uint(v1315)%32))&v1300)), 16320896, 4)))
	v1321 = v1295 ^ (v1302 ^ v1307 ^ v1313 ^ v1319)
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1321)>>(uint(v1298)%32))&v1300)), 16322944, 4)))
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321&v1303<<(uint(v1305)%32))), 16321920, 4)))
	v1337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1321)>>(uint(v1309)%32))&v1300)), 16323968, 4)))
	v1343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1321)>>(uint(v1315)%32))&v1300)), 16320896, 4)))
	v1344 = v1326 ^ v1331 ^ v1337 ^ v1343
	v1345 = int32(8)
	v1346 = v1289 + v1345
	v1348 = v1291 - v1345
	if int32(7) < v1348 {
		v1287 = v1344
		v1289 = v1346
		v1291 = v1348
		goto L214
	} else {
		goto L216
	}
L215:
	;
	v1354 = v1346
	v1355 = base.I64_extend_i32_u(v1344)
	goto L213
L216:
	;
	goto L215
L217:
	;
	v1461 = base.I32_wrap_i64(v1456) ^ int32(-1)
	goto L186
L218:
	;
	v1361 = (v1045 - v1354) & int32(3)
	if v1361 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1354-v1045) {
		v1456 = v1388
		goto L217
	} else {
		goto L226
	}
L220:
	;
	v1385 = v1354
	v1388 = v1355
	goto L219
L221:
	;
	goto L222
L222:
	;
	v1364 = v1354
	v1367 = v1355
	v1368 = v1361
	goto L223
L223:
	;
	v1370 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 1))))
	v1377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1370^v1367&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1380 = v1377 ^ int64(base.Ui64(v1367)>>(uint(int64(8))%64))
	v1381 = int32(1)
	v1382 = v1364 + v1381
	v1384 = v1368 - v1381
	if v1384 != 0 {
		v1364 = v1382
		v1367 = v1380
		v1368 = v1384
		goto L223
	} else {
		goto L225
	}
L224:
	;
	v1385 = v1382
	v1388 = v1380
	goto L219
L225:
	;
	goto L224
L226:
	;
	v1394 = v1385
	v1397 = v1388
	goto L227
L227:
	;
	v1400 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 0, 1))))
	v1401 = int64(255)
	v1405 = int32(2)
	v1407 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1400^v1397&v1401)<<(uint(v1405)%32))), 16320896, 4))))
	v1408 = int64(8)
	v1410 = v1407 ^ int64(base.Ui64(v1397)>>(uint(v1408)%64))
	v1415 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394+int32(1))), 0, 1))))
	v1422 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1415^v1410&v1401)<<(uint(v1405)%32))), 16320896, 4))))
	v1423 = int64(base.Ui64(v1410)>>(uint(v1408)%64)) ^ v1422
	v1428 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394+v1405)), 0, 1))))
	v1435 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1428^v1423&v1401)<<(uint(v1405)%32))), 16320896, 4))))
	v1436 = int64(base.Ui64(v1423)>>(uint(v1408)%64)) ^ v1435
	v1441 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394+int32(3))), 0, 1))))
	v1448 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1441^v1436&v1401)<<(uint(v1405)%32))), 16320896, 4))))
	v1449 = int64(base.Ui64(v1436)>>(uint(v1408)%64)) ^ v1448
	v1451 = v1394 + int32(4)
	if v1451 != v1045 {
		v1394 = v1451
		v1397 = v1449
		goto L227
	} else {
		goto L229
	}
L228:
	;
	v1456 = v1449
	goto L217
L229:
	;
	goto L228
L230:
	;
	v1479 = int32(0)
	goto L232
L231:
	;
	v1479 = v943
	goto L232
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 168, 4))) = v1479
	F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744184), int64(0), v338+int32(168))
	mBase = m.M
	v1486 = m.ExcPending
	if v1486 != 0 {
		goto L111
	} else {
		goto L233
	}
L233:
	;
	if v1479 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L234:
	;
	goto L174
L235:
	;
	F_dlfree(m, v1479)
	mBase = m.M
	goto L234
L236:
	;
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1490 == int32(0) {
		goto L235
	} else {
		goto L237
	}
L237:
	;
	v1494 = F_malloc_usable_size(m, v1479)
	mBase = m.M
	v1497 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1494))
	goto L235
L238:
	;
	goto L243
L239:
	;
	v1507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744180, 0, 4)))
	v1508 = F__Z18os_file_flush_funci(m, v1507)
	mBase = m.M
	v1509 = m.ExcPending
	if v1509 != 0 {
		goto L111
	} else {
		goto L240
	}
L240:
	;
	if v1508 != 0 {
		goto L238
	} else {
		goto L241
	}
L241:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893274), int32(8701699), int32(1920))
	mBase = m.M
	v1514 = m.ExcPending
	if v1514 != 0 {
		goto L111
	} else {
		goto L242
	}
L242:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L243:
	;
	v1515 = int32(27744040)
	v1518 = F___pthread_rwlock_trywrlock(m, v1515)
	mBase = m.M
	if v1518 != int32(10) {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	v1588 = int32(0)
	v1589 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744208), int32(0), 8)))))
	v1590 = int32(27744029)
	v1592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744029, 0, 1))))
	v1594 = v1592 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744029, 0, 1))) = uint8(v1594)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 192, 8))) = v1589
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8))), uint64(v1))
	v1601 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744160, 0, 8)))
	if v1601 != int64(0) {
		goto L271
	} else {
		goto L272
	}
L246:
	;
	goto L244
L247:
	;
	goto L246
L248:
	;
	v1523 = int32(-100)
	goto L249
L249:
	;
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1525 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v1538 = F___pthread_rwlock_trywrlock(m, v1515)
	mBase = m.M
	if v1538 != int32(10) {
		goto L247
	} else {
		goto L257
	}
L251:
	;
	goto L250
L252:
	;
	v1528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1528 != 0 {
		goto L251
	} else {
		goto L253
	}
L253:
	;
	v1529 = base.AtomicFence(m)
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1530 == int32(0) {
		goto L251
	} else {
		goto L254
	}
L254:
	;
	v1533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v1533 != 0 {
		goto L251
	} else {
		goto L255
	}
L255:
	;
	v1534 = base.AtomicFence(m)
	v1536 = v1523 + int32(2)
	if v1536 != 0 {
		v1523 = v1536
		goto L249
	} else {
		goto L256
	}
L256:
	;
	goto L251
L257:
	;
	goto L258
L258:
	;
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v1544 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	goto L247
L260:
	;
	v1578 = F___pthread_rwlock_trywrlock(m, v1515)
	mBase = m.M
	if v1578 == int32(10) {
		goto L258
	} else {
		goto L270
	}
L261:
	;
	goto L262
L262:
	;
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1554 = base.AtomicRmwCmpxchg32(m, v1515, int32(4), v1550, v1550+int32(1))
	if v1550 != v1554 {
		goto L262
	} else {
		goto L264
	}
L263:
	;
	v1557 = v1544 | int32(-2147483648)
	v1559 = base.AtomicRmwCmpxchg32(m, v1515, int32(0), v1544, v1557)
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v1561 = F___timedwait(m, v1515, v1557)
	mBase = m.M
	goto L265
L264:
	;
	goto L263
L265:
	;
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v1569 = base.AtomicRmwCmpxchg32(m, v1515, int32(4), v1565, v1565-int32(1))
	if v1565 != v1569 {
		goto L265
	} else {
		goto L267
	}
L266:
	;
	if v1561 == int32(0) {
		goto L260
	} else {
		goto L268
	}
L267:
	;
	goto L266
L268:
	;
	if v1561 != int32(27) {
		goto L247
	} else {
		goto L269
	}
L269:
	;
	goto L260
L270:
	;
	goto L259
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 8, 8))) = v1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 8))) = v1601
	F__Z21sql_print_informationPKcz(m, int32(8828513), v338)
	mBase = m.M
	v1608 = m.ExcPending
	if v1608 != 0 {
		goto L111
	} else {
		goto L274
	}
L272:
	;
	goto L273
L273:
	;
	v1613 = base.B2i32(base.Ui64(v1589) < base.Ui64(int64(2)))
	if base.Ui64(v1589) < base.Ui64(int64(2)) {
		goto L276
	} else {
		goto L277
	}
L274:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744160, 0, 8))) = int64(0)
	goto L273
L275:
	;
	if base.Ui64(v1) < base.Ui64(v1589) {
		goto L303
	} else {
		goto L304
	}
L276:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v1748 = m.ExcPending
	if v1748 != 0 {
		goto L111
	} else {
		goto L301
	}
L277:
	;
	if base.Ui64(v1) < base.Ui64(v1589) {
		goto L276
	} else {
		goto L278
	}
L278:
	;
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
	if v1616 == int32(0) {
		goto L279
	} else {
		goto L280
	}
L279:
	;
	v1630 = F__ZN5log_t13resize_renameEv(m)
	mBase = m.M
	v1631 = m.ExcPending
	if v1631 != 0 {
		goto L111
	} else {
		goto L286
	}
L280:
	;
	v1620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744233, 0, 1))))
	if v1620 != 0 {
		goto L279
	} else {
		goto L281
	}
L281:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744184, 0, 4)))
	v1623 = F__Z18os_file_flush_funci(m, v1622)
	mBase = m.M
	v1624 = m.ExcPending
	if v1624 != 0 {
		goto L111
	} else {
		goto L282
	}
L282:
	;
	if v1623 != 0 {
		goto L279
	} else {
		goto L283
	}
L283:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8893267), int32(8701699), int32(1949))
	mBase = m.M
	v1629 = m.ExcPending
	if v1629 != 0 {
		goto L111
	} else {
		goto L284
	}
L284:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L285:
	;
	v1724, v1724__h = 0x0, 0x0
	v1725 = int32(0)
	base.Simd_p_v128_store(m, int32(27744192), v1725, v1724, v1724__h)
	v1728 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744208), int32(0), 8))), uint64(v1728))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744268), int32(0), 4))), uint32(v1725))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744176, 0, 4))) = int32(12555)
	goto L296
L286:
	;
	if v1630 != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744200, 0, 4)))
	v1636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	v1638 = base.AtomicRmwSub32(m, int32(0), int32(27547716), v1636)
	F_my_large_free(m, v1633, v1636)
	mBase = m.M
	v1640 = m.ExcPending
	if v1640 != 0 {
		goto L111
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	F__ZN10log_file_t5closeEv(m, int32(27744180))
	mBase = m.M
	v1653 = m.ExcPending
	if v1653 != 0 {
		goto L111
	} else {
		goto L292
	}
L290:
	;
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744204, 0, 4)))
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	v1647 = base.AtomicRmwSub32(m, int32(0), int32(27547716), v1645)
	F_my_large_free(m, v1642, v1645)
	mBase = m.M
	v1650 = m.ExcPending
	if v1650 != 0 {
		goto L111
	} else {
		goto L291
	}
L291:
	;
	v1722 = int64(0)
	goto L285
L292:
	;
	v1654 = int32(27744180)
	v1656 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744180, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744180, 0, 8))) = base.I64_rotl(v1656, int64(32))
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	v1666 = base.AtomicRmwSub32(m, int32(0), int32(27547716), v1664)
	F_my_large_free(m, v1661, v1664)
	mBase = m.M
	v1668 = m.ExcPending
	if v1668 != 0 {
		goto L111
	} else {
		goto L293
	}
L293:
	;
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
	v1675 = base.AtomicRmwSub32(m, int32(0), int32(27547716), v1673)
	F_my_large_free(m, v1670, v1673)
	mBase = m.M
	v1677 = m.ExcPending
	if v1677 != 0 {
		goto L111
	} else {
		goto L294
	}
L294:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8))) = v1589
	v1682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744200, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = v1682
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744204, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4))) = v1686
	v1690 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744192, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8))) = v1690
	v1692 = int32(27619088)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619088, 0, 8))) = v1690
	v1697 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619088, 0, 8)))
	v1699 = v1697 - int64(12288)
	v1700 = int64(10)
	v1701 = base.I64_div_u_s(v1699, v1700)
	v1702 = v1699 - v1701
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744240, 0, 8))) = v1702
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v1710 = v1702 - base.I64_extend_i32_s(int32(48)<<(uint(v1707)%32))
	v1712 = base.I64_div_u_s(v1710, v1700)
	v1713 = v1710 - v1712
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744256, 0, 8))) = v1713
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744248, 0, 8))) = v1713 - int64(base.Ui64(v1713)>>(uint(int64(3))%64))
	goto L295
L295:
	;
	v1722 = v1690
	goto L285
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616808, 0, 4))) = int32(12524)
	goto L299
L297:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v1746 = m.ExcPending
	if v1746 != 0 {
		goto L111
	} else {
		goto L300
	}
L299:
	;
	goto L297
L300:
	;
	v1752 = v1722
	goto L275
L301:
	;
	if base.Ui64(v1589) < base.Ui64(int64(2)) {
		goto L106
	} else {
		goto L302
	}
L302:
	;
	v1752 = int64(0)
	goto L275
L303:
	;
	F__Z15buf_flush_aheadyb(m, v1589, int32(0))
	mBase = m.M
	v1756 = m.ExcPending
	if v1756 != 0 {
		goto L111
	} else {
		goto L306
	}
L304:
	;
	goto L305
L305:
	;
	if v1752 == int64(0) {
		goto L108
	} else {
		goto L307
	}
L306:
	;
	goto L106
L307:
	;
	v1760 = v338 + int32(28)
	base.MemoryFill(m, v1760, int32(0), int32(140))
	v1766 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1760)
	mBase = m.M
	v1767 = m.ExcPending
	if v1767 != 0 {
		goto L111
	} else {
		goto L308
	}
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 4))) = int32(8919317)
	v1772 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1766, v338+int32(16))
	mBase = m.M
	v1773 = m.ExcPending
	if v1773 != 0 {
		goto L111
	} else {
		goto L309
	}
L309:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16, 8))) = v1752
	v1777 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v1772, v338+int32(16))
	mBase = m.M
	v1778 = m.ExcPending
	if v1778 != 0 {
		goto L111
	} else {
		goto L310
	}
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 204, 4))) = int32(8801936)
	v1783 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1777, v338+int32(204))
	mBase = m.M
	v1784 = m.ExcPending
	if v1784 != 0 {
		goto L111
	} else {
		goto L311
	}
L311:
	;
	v1787 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v1783, v338+int32(192))
	mBase = m.M
	v1788 = m.ExcPending
	if v1788 != 0 {
		goto L111
	} else {
		goto L312
	}
L312:
	;
	goto L107
L313:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L314:
	;
	goto L106
L315:
	;
	goto L106
}
func F__ZL18page_zip_apply_logPKhmPPhmmmmP12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v429 int32
	_ = v429
	var v446 int32
	_ = v446
	var v447, v447__h uint64
	_, _ = v447, v447__h
	var v450, v450__h uint64
	_, _ = v450, v450__h
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v646 int32
	_ = v646
	var v665 int32
	_ = v665
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v757 int32
	_ = v757
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v884 int32
	_ = v884
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1024 int32
	_ = v1024
	var v1046 int32
	_ = v1046
	var v1069 int32
	_ = v1069
	v29 = m.G0
	v31 = v29 - int32(16)
	m.G0 = v31
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v33 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v31 + int32(16)
	return v1069
L2:
	;
	v1069 = l0
	goto L1
L3:
	;
	goto L4
L4:
	;
	v36 = l0 + l1
	v38 = l8 + int32(4)
	v40 = l5 << (uint(int32(1)) % 32)
	v45 = l0
	v51 = l6
	v54 = v33
	goto L5
L5:
	;
	v74 = v54 & int32(255)
	if int32(0) <= base.I32_extend8_s(v54) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v1069 = v1018
	goto L1
L7:
	;
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1018)), 0, 1))))
	if v1046 != 0 {
		v45 = v1018
		v51 = v1024
		v54 = v1046
		goto L5
	} else {
		goto L170
	}
L8:
	;
	v195 = int32(0)
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 2))))
	v199 = v51 & int32(1)
	if v199 != 0 {
		goto L35
	} else {
		goto L36
	}
L9:
	;
	v1069 = int32(0)
	goto L1
L10:
	;
	v90 = v74
	v91 = v45 + int32(1)
	goto L12
L11:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1, 1))))
	v85 = v80 | v74<<(uint(int32(8))%32)&int32(32512)
	if v85 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L12:
	;
	v92 = int32(0)
	if base.Ui32(v36) <= base.Ui32(v91) {
		v1069 = v92
		goto L1
	} else {
		goto L14
	}
L13:
	;
	v90 = v85
	v91 = v45 + int32(2)
	goto L12
L14:
	;
	v95 = int32(base.Ui32(v90) >> (uint(int32(1)) % 32))
	if base.Ui32(l3) < base.Ui32(v95) {
		v1069 = v92
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v103 = v51&int32(7) | v95<<(uint(int32(3))%32) + int32(8)
	if base.Ui32(v51) < base.Ui32(v103) {
		v1069 = v92
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v95<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v112 = v90 & int32(1)
	if v51 == v103 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v112 != 0 {
		v1069 = v92
		goto L1
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v128 = int32(8)
	v134 = v103<<(uint(v128)%32) | int32(base.Ui32(v103&int32(65280))>>(uint(v128)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(4))), 0, 2))) = uint16(v134)
	if v112 == int32(0) {
		v194 = v51
		goto L8
	} else {
		goto L21
	}
L20:
	;
	v116 = int32(8)
	v122 = v103<<(uint(v116)%32) | int32(base.Ui32(v103&int32(65280))>>(uint(v116)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110-int32(4))), 0, 2))) = uint16(v122)
	v194 = v51 + v116
	goto L8
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4))) = int32(0)
	v143 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v110, l7, l8, l4, int32(-1), v31+int32(12))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	return int32(0)
L23:
	;
	v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 2, 2))))
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v147<<(uint(int32(1))%32))), 4, 2))))
	v153 = v151 & int32(16383)
	if v153 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryFill(m, v110, int32(0), v153)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v156 == int32(0) {
		v1018 = v91
		v1024 = v51
		goto L7
	} else {
		goto L27
	}
L27:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 8, 4)))
	if v159 == int32(0) {
		v1018 = v91
		v1024 = v51
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v163 = v159
	goto L29
L29:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v156, v163)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L22
	} else {
		goto L31
	}
L30:
	;
	v1018 = v91
	v1024 = v51
	goto L7
L31:
	;
	if v190 != 0 {
		v163 = v190
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v395 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	v397 = v395 & int32(8191)
	if v397 == int32(5) {
		goto L72
	} else {
		goto L73
	}
L34:
	;
	if base.Ui32(v230+int32(3)) <= base.Ui32(v197) {
		goto L45
	} else {
		goto L46
	}
L35:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 24, 4)))
	if v201&int32(4096) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(32))), 0, 4)))
	v228 = int32(-1)
	v230 = v225 & int32(1023)
	goto L34
L38:
	;
	if v201&int32(64) != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v219 = int32(1)
	goto L40
L40:
	;
	v228 = v219
	v230 = v219 + int32(1)
	goto L34
L41:
	;
	v219 = v216 & int32(1023)
	goto L40
L42:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(28))), 0, 4)))
	v216 = int32(base.Ui32(v210) >> (uint(int32(10)) % 32))
	goto L41
L43:
	;
	goto L44
L44:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+int32(32))), 0, 4)))
	v216 = v215
	goto L41
L45:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))) = uint16(v230)
	v237 = int32(1)
	if base.Ui32(v230) <= base.Ui32(v237) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8887959), int32(8705966), int32(978))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L22
	} else {
		goto L70
	}
L48:
	;
	v240 = v237
	goto L50
L49:
	;
	v240 = v230
	goto L50
L50:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 32, 4)))
	v261 = v91
	v264 = int32(1)
	v265 = int32(0)
	v269 = v91 + int32(base.Ui32(int32(base.Ui32(v243)>>(uint(int32(10))%32))&int32(1023)+int32(7))>>(uint(int32(3))%32))
	v270 = v195
	v271 = v228
	v273 = l8 + int32(6)
	v275 = v195
	goto L51
L51:
	;
	if v271 == int32(0) {
		v361 = v261
		v362 = v264
		v364 = v269
		v366 = v270 + int32(4)
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v388 = v373 | (v371 - v91 + int32(5)) | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 2))) = uint16(v388)
	goto L33
L53:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 2))) = uint16(v370)
	v381 = v265 + int32(12)
	if v240*int32(12) != v381 {
		v261 = v368
		v264 = v369
		v265 = v381
		v269 = v371
		v270 = v372
		v271 = v271 - int32(1)
		v273 = v273 + int32(2)
		v275 = v373
		goto L51
	} else {
		goto L69
	}
L54:
	;
	v368 = v361
	v369 = v362
	v370 = v366
	v371 = v364
	v372 = v366
	v373 = v275
	goto L53
L55:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 40, 4)))
	v288 = v287 + v265
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 1, 1))))
	if v290&int32(1) != 0 {
		v311 = v261
		v312 = v264
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(8))), 0, 2))))
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288+int32(10))), 0, 1))))
	v325 = int32(base.Ui32(v315|v318<<(uint(int32(16))%32))>>(uint(int32(12))%32)) & int32(1023)
	if v325 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	if v264&int32(255) != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v298 = v261
	v299 = v264
	goto L60
L59:
	;
	v295 = int32(1)
	v298 = v261 + v295
	v299 = v295
	goto L60
L60:
	;
	v301 = v299 << (uint(int32(1)) % 32)
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 1))))
	if v299&v302 == int32(0) {
		v311 = v298
		v312 = v301
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v368 = v298
	v369 = v301
	v370 = v270&int32(16383) | int32(-32768)
	v371 = v269
	v372 = v270
	v373 = v275
	goto L53
L62:
	;
	v328 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	if int32(0) <= v328 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	goto L64
L64:
	;
	v361 = v311
	v362 = v312
	v364 = v269
	v366 = v325 + v270
	goto L54
L65:
	;
	v361 = v311
	v362 = v312
	v364 = v269 + int32(1)
	v366 = v270 + v328&int32(255)
	goto L54
L66:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4)))
	if v331&int32(16711680) != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1, 1))))
	v342 = v328 & int32(127) << (uint(int32(8)) % 32)
	v346 = v338 | v342&int32(16128) + v270
	v348 = v342 & int32(16384)
	v368 = v311
	v369 = v312
	v370 = v346 | v348
	v371 = v269 + int32(2)
	v372 = v346
	v373 = v348 | v275
	goto L53
L68:
	;
	switch v331&int32(255) - int32(5) {
	case 0, 9:
		goto L67
	default:
		goto L65
	}
L69:
	;
	goto L52
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	if v672&int32(16384) != 0 {
		goto L97
	} else {
		goto L98
	}
L72:
	;
	v672 = v395
	v675 = v91
	goto L71
L73:
	;
	goto L74
L74:
	;
	v400 = v110 - v397
	v401 = int32(5)
	v402 = v110 - v401
	v404 = v397 - v401
	if base.Ui32(v404) < base.Ui32(int32(16)) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v665 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))))
	v672 = v665
	v675 = v646
	goto L71
L76:
	;
	v489 = v466 + v397 - v110
	v493 = v489 & int32(7)
	if v493 != 0 {
		goto L87
	} else {
		goto L88
	}
L77:
	;
	v466 = v402
	v469 = v91
	goto L76
L78:
	;
	goto L79
L79:
	;
	if base.Ui32(v91+v397-int32(5)) <= base.Ui32(v400) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v415 = v404 & int32(-16)
	v417 = v91 + v415
	v418 = v91
	v419 = v110 - int32(21)
	v429 = v415
	goto L83
L81:
	;
	if base.Ui32(v402) <= base.Ui32(v91) {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v466 = v402
	v469 = v91
	goto L76
L83:
	;
	v446 = int32(0)
	base.Simd_p_fx196(m, v418, v419, 0x0, 0x0)
	v453 = int32(16)
	v458 = v429 - v453
	if v458 != 0 {
		v418 = v418 + v453
		v419 = v419 - v453
		v429 = v458
		goto L83
	} else {
		goto L85
	}
L84:
	;
	if v415 == v404 {
		v646 = v417
		goto L75
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v466 = v402 - v415
	v469 = v417
	goto L76
L87:
	;
	v494 = v493
	v500 = v466
	v503 = v469
	goto L90
L88:
	;
	v536 = v466
	v539 = v469
	goto L89
L89:
	;
	if base.Ui32(v489-int32(1)) < base.Ui32(int32(7)) {
		v646 = v539
		goto L75
	} else {
		goto L93
	}
L90:
	;
	v522 = int32(1)
	v523 = v500 - v522
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 1))) = uint8(v524)
	v527 = v503 + v522
	v529 = v494 - v522
	if v529 != 0 {
		v494 = v529
		v500 = v523
		v503 = v527
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v536 = v523
	v539 = v527
	goto L89
L92:
	;
	goto L91
L93:
	;
	v566 = v536
	v569 = v539
	goto L94
L94:
	;
	v588 = int32(1)
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v588)), 0, 1))) = uint8(v590)
	v592 = int32(2)
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v588)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v592)), 0, 1))) = uint8(v596)
	v598 = int32(3)
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v592)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v598)), 0, 1))) = uint8(v602)
	v604 = int32(4)
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v598)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v604)), 0, 1))) = uint8(v608)
	v610 = int32(5)
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v604)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v610)), 0, 1))) = uint8(v614)
	v616 = int32(6)
	v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v610)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v616)), 0, 1))) = uint8(v620)
	v622 = int32(7)
	v626 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v616)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566-v622)), 0, 1))) = uint8(v626)
	v628 = int32(8)
	v629 = v566 - v628
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569+v622)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 1))) = uint8(v632)
	v635 = v569 + v628
	if v629 != v400 {
		v566 = v629
		v569 = v635
		goto L94
	} else {
		goto L96
	}
L95:
	;
	v646 = v635
	goto L75
L96:
	;
	goto L95
L97:
	;
	if v199 != 0 {
		v1069 = v92
		goto L1
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	if v199 != 0 {
		goto L147
	} else {
		goto L148
	}
L100:
	;
	v696 = int32(0)
	v698 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	if v698 == v696 {
		v861 = v675
		v862 = v696
		v864 = v110
		goto L103
	} else {
		goto L104
	}
L101:
	;
	if v948 != 0 {
		v1018 = v948
		v1024 = v194
		goto L7
	} else {
		goto L145
	}
L102:
	;
	v948 = v893
	goto L101
L103:
	;
	v884 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+v862<<(uint(int32(1))%32))), 4, 2))))
	v888 = v110 + v884&int32(16383) - v864
	v889 = v861 + v888
	if base.Ui32(v36) <= base.Ui32(v889) {
		v893 = int32(0)
		goto L102
	} else {
		goto L141
	}
L104:
	;
	v702 = l8 + int32(6)
	v703 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 2))))
	v705 = v703 & int32(-16384)
	if l5 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v745 = v742 & int32(65535)
	if base.Ui32(v745) < base.Ui32(int32(2)) {
		v861 = v740
		v862 = v745
		v864 = v743
		goto L103
	} else {
		goto L119
	}
L106:
	;
	if v705&int32(65535) != int32(16384) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	v720 = int32(16384)
	v722 = int32(65535)
	if v705&v722 == v720 {
		v893 = v696
		goto L102
	} else {
		goto L116
	}
L109:
	;
	v740 = v675
	v742 = v698
	v743 = v110
	goto L105
L110:
	;
	goto L111
L111:
	;
	v712 = v703 & int32(16383)
	v714 = v712 - int32(20)
	v715 = v675 + v714
	if base.Ui32(v36) <= base.Ui32(v715) {
		v948 = int32(0)
		goto L101
	} else {
		goto L112
	}
L112:
	;
	if v714 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	base.MemoryCopy(m, v110, v675, v714)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v718 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	v740 = v715
	v742 = v718
	v743 = v110 + v712
	goto L105
L116:
	;
	if v36-v675 <= int32(0) {
		v893 = v696
		goto L102
	} else {
		goto L117
	}
L117:
	;
	if base.B2i32((v705|v720)&v722 != int32(49152))&base.B2i32(base.Ui32(v703&int32(16383)) < base.Ui32(int32(13))) != 0 {
		v893 = v696
		goto L102
	} else {
		goto L118
	}
L118:
	;
	v740 = v675
	v742 = v698
	v743 = v110 + int32(13)
	goto L105
L119:
	;
	v750 = int32(1)
	v751 = l5 << (uint(v750) % 32)
	v757 = l8 + int32(8)
	v766 = v740
	v769 = v743
	v770 = v750
	goto L120
L120:
	;
	if l5 == v770 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v861 = v840
	v862 = v850
	v864 = v842
	goto L103
L122:
	;
	v849 = v770 + int32(1)
	v850 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	if base.Ui32(v849) < base.Ui32(v850) {
		v757 = v757 + int32(2)
		v766 = v840
		v769 = v842
		v770 = v849
		goto L120
	} else {
		goto L140
	}
L123:
	;
	v786 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(4)+v751)), 0, 2))))
	v788 = v786 & int32(16383)
	v789 = int32(0)
	v791 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v751)), 0, 2))))
	v792 = int32(49152)
	v793 = v791 & v792
	if v793|int32(16384) != v792 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	v814 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 2))))
	if v814&int32(49152) != int32(16384) {
		v840 = v766
		v842 = v769
		goto L122
	} else {
		goto L135
	}
L126:
	;
	v803 = base.B2i32(base.Ui32(v791&int32(16383)-v788) < base.Ui32(int32(13)))
	goto L128
L127:
	;
	v803 = v789
	goto L128
L128:
	;
	if v793 == int32(16384) {
		v893 = v789
		goto L102
	} else {
		goto L129
	}
L129:
	;
	v806 = v788 + v110
	v807 = v806 - v769
	if v36-v766 <= v807 {
		v893 = v789
		goto L102
	} else {
		goto L130
	}
L130:
	;
	if v803 != 0 {
		v893 = v789
		goto L102
	} else {
		goto L131
	}
L131:
	;
	if v807 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	base.MemoryCopy(m, v769, v766, v807)
	goto L134
L133:
	;
	goto L134
L134:
	;
	v840 = v766 + v807
	v842 = v806 + int32(13)
	goto L122
L135:
	;
	v822 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757-int32(2))), 0, 2))))
	v823 = int32(16383)
	v824 = v822 & v823
	v832 = v110 + v824 - v769 + (v814&v823 - v824) - int32(20)
	v833 = v766 + v832
	if base.Ui32(v36) <= base.Ui32(v833) {
		v948 = int32(0)
		goto L101
	} else {
		goto L136
	}
L136:
	;
	if v832 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	base.MemoryCopy(m, v769, v766, v832)
	goto L139
L138:
	;
	goto L139
L139:
	;
	v840 = v833
	v842 = v832 + v769 + int32(20)
	goto L122
L140:
	;
	goto L121
L141:
	;
	if v888 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	base.MemoryCopy(m, v864, v861, v888)
	goto L144
L143:
	;
	goto L144
L144:
	;
	v893 = v889
	goto L102
L145:
	;
	v1069 = v92
	goto L1
L146:
	;
	v1018 = v1014
	v1024 = v194
	goto L7
L147:
	;
	v949 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	v953 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v949<<(uint(int32(1))%32))), 0, 2))))
	v957 = v953&int32(16383) - int32(4)
	v958 = v675 + v957
	if base.Ui32(v36) <= base.Ui32(v958) {
		v1069 = v92
		goto L1
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	if l5 != int32(-1) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	if v957 == int32(0) {
		v1014 = v958
		goto L146
	} else {
		goto L151
	}
L151:
	;
	base.MemoryCopy(m, v110, v675, v957)
	v1014 = v958
	goto L146
L152:
	;
	if l5 != 0 {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L154
L154:
	;
	v1002 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	v1006 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v1002<<(uint(int32(1))%32))), 0, 2))))
	v1008 = v1006 & int32(16383)
	v1009 = v675 + v1008
	if base.Ui32(v36) <= base.Ui32(v1009) {
		v1069 = v92
		goto L1
	} else {
		goto L168
	}
L155:
	;
	v965 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v40)), 0, 2))))
	v968 = v965 & int32(16383)
	goto L157
L156:
	;
	v968 = l5
	goto L157
L157:
	;
	v970 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+l8+int32(6))), 0, 2))))
	if v970&int32(32768)|int32(16384) != int32(49152) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v982 = base.B2i32(base.Ui32(v970&int32(16383)-v968) < base.Ui32(int32(13)))
	goto L160
L159:
	;
	v982 = int32(0)
	goto L160
L160:
	;
	v983 = v968 + v675
	if base.Ui32(v36) <= base.Ui32(v983) {
		v1069 = v92
		goto L1
	} else {
		goto L161
	}
L161:
	;
	if v982 != 0 {
		v1069 = v92
		goto L1
	} else {
		goto L162
	}
L162:
	;
	if v968 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	base.MemoryCopy(m, v110, v675, v968)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v986 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	v990 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v986<<(uint(int32(1))%32))), 0, 2))))
	v994 = v968 + int32(13)
	v995 = v990&int32(16383) - v994
	v996 = v983 + v995
	if base.Ui32(v36) <= base.Ui32(v996) {
		v1069 = v92
		goto L1
	} else {
		goto L166
	}
L166:
	;
	if v995 == int32(0) {
		v1014 = v996
		goto L146
	} else {
		goto L167
	}
L167:
	;
	base.MemoryCopy(m, v994+v110, v983, v995)
	v1014 = v996
	goto L146
L168:
	;
	if v1008 == int32(0) {
		v1014 = v1009
		goto L146
	} else {
		goto L169
	}
L169:
	;
	base.MemoryCopy(m, v110, v675, v1008)
	v1014 = v1009
	goto L146
L170:
	;
	goto L6
}
func F__ZL18revise_cache_usageP13st_join_table(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var __phi7 int32
	_ = __phi7
	var v11 int32
	_ = v11
	var __phi11 int32
	_ = __phi11
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return
L2:
	;
	__phi7 = l0
	__phi11 = v6
	v7 = __phi7
	v11 = __phi11
	goto L5
L3:
	;
	goto L4
L4:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 4)))
	if v123 != 0 {
		goto L37
	} else {
		goto L38
	}
L5:
	;
	if base.Ui32(v11) <= base.Ui32(v7) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v15 = v7 - int32(804)
	goto L10
L8:
	;
	goto L9
L9:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 4)))
	if v122 != 0 {
		__phi7 = v11
		__phi11 = v122
		v7 = __phi7
		v11 = __phi11
		goto L5
	} else {
		goto L36
	}
L10:
	;
	v21 = v15 + int32(1452)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v22 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4)))
	if v23 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	v43 = v15 + int32(1446)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	if v44 == int32(1) {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 176, 4))) = int32(0)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v27 = v26
	goto L17
L16:
	;
	v27 = v22
	goto L17
L17:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 176, 4)))
	if v28 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 172, 4))) = int32(0)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v32 = v31
	goto L20
L19:
	;
	v32 = v27
	goto L20
L20:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4)))
	F_my_free(m, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return
L22:
	;
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 88, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v36
	goto L14
L23:
	;
	v47 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1448))), 0, 4))) = v47
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v47)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(80))), 0, 4))) = int32(11388)
	v59 = v15 + int32(804)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(644))), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4)))
	if v59 != v63+v64*int32(824) {
		v85 = v47
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	if base.Ui32(v11) <= base.Ui32(v15-int32(20)) {
		v15 = v15 - int32(824)
		goto L10
	} else {
		goto L35
	}
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(525))), 0, 1))) = uint8(v85)
	v90 = v15 + int32(1336)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v91 != int32(4) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(512))), 0, 4)))
	if base.Ui32(v71-int32(1)) < base.Ui32(int32(3)) {
		v85 = v47
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v76 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v85 = int32(1)
	goto L26
L30:
	;
	goto L31
L31:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 70, 1))))
	v85 = base.B2i32(v80&int32(16) == int32(0))
	goto L26
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1468))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 820, 4))) = v59
	goto L25
L33:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1376))), 0, 4)))
	if v96 != int32(64) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(1368))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(6)
	goto L32
L35:
	;
	goto L11
L36:
	;
	goto L1
L37:
	;
	if base.Ui32(l0) < base.Ui32(v123) {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	if v229 != 0 {
		goto L66
	} else {
		goto L67
	}
L40:
	;
	v127 = l0 - int32(804)
	goto L41
L41:
	;
	v133 = v127 + int32(1452)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	if v134 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L1
L43:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 172, 4)))
	if v135 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	v155 = v127 + int32(1446)
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v156 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 176, 4))) = int32(0)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v139 = v138
	goto L48
L47:
	;
	v139 = v134
	goto L48
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 176, 4)))
	if v140 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 172, 4))) = int32(0)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v144 = v143
	goto L51
L50:
	;
	v144 = v139
	goto L51
L51:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 88, 4)))
	F_my_free(m, v145)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L21
	} else {
		goto L52
	}
L52:
	;
	v148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 88, 4))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4))) = v148
	goto L45
L53:
	;
	v159 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(1448))), 0, 4))) = v159
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v159)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(80))), 0, 4))) = int32(11388)
	v171 = v127 + int32(804)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(644))), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 48, 4)))
	if v171 != v175+v176*int32(824) {
		v197 = v159
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(v123) <= base.Ui32(v127-int32(20)) {
		v127 = v127 - int32(824)
		goto L41
	} else {
		goto L65
	}
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(525))), 0, 1))) = uint8(v197)
	v202 = v127 + int32(1336)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	if v203 != int32(4) {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(512))), 0, 4)))
	if base.Ui32(v183-int32(1)) < base.Ui32(int32(3)) {
		v197 = v159
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v188 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v197 = int32(1)
	goto L56
L60:
	;
	goto L61
L61:
	;
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 70, 1))))
	v197 = base.B2i32(v192&int32(16) == int32(0))
	goto L56
L62:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(1468))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 820, 4))) = v171
	goto L55
L63:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(1376))), 0, 4)))
	if v208 != int32(64) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(1368))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = int32(6)
	goto L62
L65:
	;
	goto L42
L66:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 172, 4)))
	if v230 != 0 {
		goto L69
	} else {
		goto L70
	}
L67:
	;
	goto L68
L68:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 642, 1))))
	if v249 != int32(1) {
		goto L1
	} else {
		goto L76
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 176, 4))) = int32(0)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	v234 = v233
	goto L71
L70:
	;
	v234 = v229
	goto L71
L71:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 176, 4)))
	if v235 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 172, 4))) = int32(0)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4)))
	v239 = v238
	goto L74
L73:
	;
	v239 = v234
	goto L74
L74:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4)))
	F_my_free(m, v240)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L21
	} else {
		goto L75
	}
L75:
	;
	v243 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 88, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v243
	goto L68
L76:
	;
	v252 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v252
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 642, 1))) = uint8(v252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(724))), 0, 4))) = int32(11388)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(160))), 0, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 48, 4)))
	if v264+v265*int32(824) != l0 {
		v288 = v252
		goto L77
	} else {
		goto L78
	}
L77:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(279))), 0, 1))) = uint8(v288)
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4)))
	if v292 != int32(4) {
		goto L83
	} else {
		goto L84
	}
L78:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(292))), 0, 4)))
	if base.Ui32(v272-int32(1)) < base.Ui32(int32(3)) {
		v288 = v252
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(804))), 0, 4)))
	if v279 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v288 = int32(1)
	goto L77
L81:
	;
	goto L82
L82:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 70, 1))))
	v288 = base.B2i32(v283&int32(16) == int32(0))
	goto L77
L83:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 664, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 820, 4))) = l0
	goto L1
L84:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 572, 4)))
	if v295 != int32(64) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 532, 4))) = int32(6)
	goto L83
}
func F__ZL18srv_init_abort_lowb7dberr_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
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
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	v5 = m.G0
	v7 = v5 - int32(144)
	m.G0 = v7
	if l0 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v67 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4))) = v67
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))))
	if v70 == v67 {
		goto L25
	} else {
		goto L26
	}
L2:
	;
	F__ZN2ib5errorD2Ev(m, v12)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L6
	} else {
		goto L24
	}
L3:
	;
	base.MemoryFill(m, v7, int32(0), int32(140))
	v12 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742784, 0, 4)))
	if v39 != 0 {
		goto L1
	} else {
		goto L15
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8917732)
	goto L8
L8:
	;
	v20 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v12, v7+int32(140))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v31 = int32(m.ExcTag)
	v32 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib5errorD2Ev(m, v12)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L14
	}
L11:
	;
	v22 = F__ZN2ib6loggerlsE7dberr_t(m, v20, l1)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8840970)
	v28 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v22, v7+int32(140))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L2
L14:
	;
	{
		m.ExcTag = uint32(v31)
		m.ExcVals[0] = uint64(v32)
		m.ExcPending = 1
	}
	goto L6
L15:
	;
	base.MemoryFill(m, v7, int32(0), int32(140))
	v43 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8917774)
	goto L17
L17:
	;
	v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v7+int32(140))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	F__ZN2ib5errorD2Ev(m, v43)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L23
	}
L19:
	;
	v53 = int32(m.ExcTag)
	v54 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	F__ZN2ib5errorD2Ev(m, v43)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L6
	} else {
		goto L22
	}
L20:
	;
	v51 = F__ZN2ib6loggerlsE7dberr_t(m, v49, l1)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	{
		m.ExcTag = uint32(v53)
		m.ExcVals[0] = uint64(v54)
		m.ExcPending = 1
	}
	goto L6
L23:
	;
	goto L1
L24:
	;
	goto L1
L25:
	;
	F__Z21fts_optimize_shutdownv(m)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v80 = int32(27744392)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744392, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744392, 0, 4))) = int32(0)
	if v81 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	F__Z19dict_stats_shutdownv(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744383, 0, 1))) = uint8(v78)
	goto L27
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	m.T0[v86].(func(*base.Module, int32))(m, v81)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v89 = int32(27744396)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744396, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744396, 0, 4))) = int32(0)
	if v90 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L32
L34:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 12, 4)))
	m.T0[v95].(func(*base.Module, int32))(m, v90)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L6
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v100 = base.AtomicLoad32_8u(m, int32(27584905), int32(0))
	if v100 == int32(1) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	F__Z18srv_purge_shutdownv(m)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L6
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586852, 0, 4)))
	if v106 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	F__Z24fil_crypt_set_thread_cntj(m, int32(0))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L6
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	m.G0 = v7 + int32(144)
	return l1
L45:
	;
	goto L44
}
func F__ZL18trx_undo_log_v_idxP11buf_block_tPK12dict_table_tmPhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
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
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v227 int64
	_ = v227
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v249 int32
	_ = v249
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v366 int32
	_ = v366
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v471 int32
	_ = v471
	v6 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v18 = v14 + (l0 - l3) - int32(18)
	if l4 != 0 {
		v21 = int32(3)
	} else {
		v21 = int32(2)
	}
	if v18 < v21+int32(5) {
		v471 = v6
	} else {
		v25 = int32(0)
		if v25 < v18 {
			v28 = v18
		} else {
			v28 = v25
		}
		v31 = l1 + l2<<(uint(int32(5))%32)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
		if v32 == int32(0) {
			v35 = int32(1)
			v125 = v35
			v128 = v21
			v130 = v6
			v135 = v35
		} else {
			v37 = v32
			v42 = v21
			v44 = v6
			for {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
				v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
				if base.Ui64(int64(4294967296)) <= base.Ui64(v50) {
					if base.Ui64(v50) < base.Ui64(int64(549755813888)) {
						v67 = int32(2)
					} else {
						if base.Ui64(v50) < base.Ui64(int64(70368744177664)) {
							v67 = int32(3)
						} else {
							if base.Ui64(v50) < base.Ui64(int64(9007199254740992)) {
								v67 = int32(4)
							} else {
								if base.Ui64(v50) < base.Ui64(int64(1152921504606846976)) {
									v66 = int32(5)
								} else {
									v66 = int32(6)
								}
								v67 = v66
							}
						}
					}
					v69 = v67 + v42
				} else {
					v69 = v42
				}
				v70 = int32(1)
				v72 = base.I32_wrap_i64(v50)
				if base.Ui32(v72) < base.Ui32(int32(128)) {
					v86 = v70
				} else {
					if base.Ui32(v72) < base.Ui32(int32(16384)) {
						v86 = int32(2)
					} else {
						if base.Ui32(v72) < base.Ui32(int32(2097152)) {
							v86 = int32(3)
						} else {
							if base.Ui32(v72) < base.Ui32(int32(268435456)) {
								v85 = int32(4)
							} else {
								v85 = int32(5)
							}
							v86 = v85
						}
					}
				}
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = v70
				} else {
					if base.Ui32(v88) < base.Ui32(int32(16384)) {
						v102 = int32(2)
					} else {
						if base.Ui32(v88) < base.Ui32(int32(2097152)) {
							v102 = int32(3)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(268435456)) {
								v101 = int32(4)
							} else {
								v101 = int32(5)
							}
							v102 = v101
						}
					}
				}
				v104 = v44 + int32(1)
				v105 = v102 + (v86 + v69)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
				if v106 != 0 {
					v37 = v106
					v42 = v105
					v44 = v104
					continue
				} else {
					break
				}
				break
			}
			v107 = int32(1)
			if base.Ui32(v104) < base.Ui32(int32(128)) {
				v125 = v107
				v128 = v105
				v130 = v104
				v135 = v107
			} else {
				v111 = int32(0)
				if base.Ui32(v104) < base.Ui32(int32(16384)) {
					v125 = v111
					v128 = v105
					v130 = v104
					v135 = int32(2)
				} else {
					if base.Ui32(v104) < base.Ui32(int32(2097152)) {
						v125 = v111
						v128 = v105
						v130 = v104
						v135 = int32(3)
					} else {
						if base.Ui32(v104) < base.Ui32(int32(268435456)) {
							v122 = int32(4)
						} else {
							v122 = int32(5)
						}
						v125 = v111
						v128 = v105
						v130 = v104
						v135 = v122
					}
				}
			}
		}
		if base.Ui32(v28) < base.Ui32(v135+v128+int32(5)) {
			v471 = v6
		} else {
			if l4 != 0 {
				v140 = int32(241)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v140)
				v144 = l3 + int32(1)
			} else {
				v144 = l3
			}
			v146 = v144 + int32(2)
			if v125 != 0 {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))) = uint8(v130)
				v209 = int32(1)
			} else {
				if base.Ui32(v130) <= base.Ui32(int32(16383)) {
					v151 = int32(8)
					v159 = v130<<(uint(v151)%32) | int32(base.Ui32((v130|int32(32768))&int32(65280))>>(uint(v151)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 2))) = uint16(v159)
					v209 = int32(2)
				} else {
					if base.Ui32(v130) <= base.Ui32(int32(2097151)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 1))) = uint8(v130)
						v165 = int32(65280)
						v167 = int32(8)
						v175 = v130&v165 | int32(base.Ui32((int32(base.Ui32(v130)>>(uint(v167)%32))|int32(49152))&v165)>>(uint(v167)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 2, 2))) = uint16(v175)
						v209 = int32(3)
					} else {
						if base.Ui32(v130) <= base.Ui32(int32(268435455)) {
							v181 = v130 | int32(-536870912)
							v187 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = int32(base.Ui32((v181^base.I32_rotr(v181, int32(16)))&int32(-16711936))>>(uint(v187)%32)) ^ base.I32_rotr(v181, v187)
							v209 = int32(4)
						} else {
							v194 = int32(240)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 2, 1))) = uint8(v194)
							v201 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 3, 4))) = int32(base.Ui32((v130^base.I32_rotr(v130, int32(16)))&int32(-16711936))>>(uint(v201)%32)) ^ base.I32_rotr(v130, v201)
							v209 = int32(5)
						}
					}
				}
			}
			v210 = v146 + v209
			v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
			if v211 != 0 {
				v212 = v211
				v218 = v210
				for {
					v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
					v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
					v227 = int64(base.Ui64(v225) >> (uint(int64(32)) % 64))
					if v227 != int64(0) {
						v230 = int32(255)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))) = uint8(v230)
						v233 = v218 + int32(1)
						if base.Ui64(v225) <= base.Ui64(int64(549755813887)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))) = uint8(v227)
							v301 = int32(1)
						} else {
							v238 = base.I32_wrap_i64(v227)
							if base.Ui64(v225) <= base.Ui64(int64(70368744177663)) {
								v241 = int32(8)
								v249 = v238<<(uint(v241)%32) | int32(base.Ui32((v238|int32(32768))&int32(65280))>>(uint(v241)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 2))) = uint16(v249)
								v301 = int32(2)
							} else {
								if base.Ui64(v225) <= base.Ui64(int64(9007199254740991)) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 3, 1))) = uint8(v227)
									v257 = base.I32_wrap_i64(int64(base.Ui64(v225) >> (uint(int64(40)) % 64)))
									v258 = int32(8)
									v266 = v257<<(uint(v258)%32) | int32(base.Ui32((v257|int32(49152))&int32(65280))>>(uint(v258)%32))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1, 2))) = uint16(v266)
									v301 = int32(3)
								} else {
									if base.Ui64(v225) <= base.Ui64(int64(1152921504606846975)) {
										v272 = v238 | int32(-536870912)
										v278 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = int32(base.Ui32((v272^base.I32_rotr(v272, int32(16)))&int32(-16711936))>>(uint(v278)%32)) ^ base.I32_rotr(v272, v278)
										v301 = int32(4)
									} else {
										v285 = int32(240)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 1, 1))) = uint8(v285)
										v292 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 2, 4))) = int32(base.Ui32((v238^base.I32_rotr(v238, int32(16)))&int32(-16711936))>>(uint(v292)%32)) ^ base.I32_rotr(v238, v292)
										v301 = int32(5)
									}
								}
							}
						}
						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
						v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 8)))
						v307 = v301 + v233
						v308 = v304
					} else {
						v307 = v218
						v308 = v225
					}
					v309 = base.I32_wrap_i64(v308)
					if base.Ui32(v309) <= base.Ui32(int32(127)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v308)
						v374 = int32(1)
					} else {
						if base.Ui32(v309) <= base.Ui32(int32(16383)) {
							v316 = int32(8)
							v324 = v309<<(uint(v316)%32) | int32(base.Ui32((v309|int32(32768))&int32(65280))>>(uint(v316)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 2))) = uint16(v324)
							v374 = int32(2)
						} else {
							if base.Ui32(v309) <= base.Ui32(int32(2097151)) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 2, 1))) = uint8(v308)
								v330 = int32(65280)
								v332 = int32(8)
								v340 = v309&v330 | int32(base.Ui32((int32(base.Ui32(v309)>>(uint(v332)%32))|int32(49152))&v330)>>(uint(v332)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 2))) = uint16(v340)
								v374 = int32(3)
							} else {
								if base.Ui32(v309) <= base.Ui32(int32(268435455)) {
									v346 = v309 | int32(-536870912)
									v352 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = int32(base.Ui32((v346^base.I32_rotr(v346, int32(16)))&int32(-16711936))>>(uint(v352)%32)) ^ base.I32_rotr(v346, v352)
									v374 = int32(4)
								} else {
									v359 = int32(240)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 1))) = uint8(v359)
									v366 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 1, 4))) = int32(base.Ui32((v309^base.I32_rotr(v309, int32(16)))&int32(-16711936))>>(uint(v366)%32)) ^ base.I32_rotr(v309, v366)
									v374 = int32(5)
								}
							}
						}
					}
					v375 = v374 + v307
					v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
					if base.Ui32(v376) <= base.Ui32(int32(127)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v376)
						v441 = int32(1)
					} else {
						if base.Ui32(v376) <= base.Ui32(int32(16383)) {
							v383 = int32(8)
							v391 = v376<<(uint(v383)%32) | int32(base.Ui32((v376|int32(32768))&int32(65280))>>(uint(v383)%32))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 2))) = uint16(v391)
							v441 = int32(2)
						} else {
							if base.Ui32(v376) <= base.Ui32(int32(2097151)) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 2, 1))) = uint8(v376)
								v397 = int32(65280)
								v399 = int32(8)
								v407 = v376&v397 | int32(base.Ui32((int32(base.Ui32(v376)>>(uint(v399)%32))|int32(49152))&v397)>>(uint(v399)%32))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 2))) = uint16(v407)
								v441 = int32(3)
							} else {
								if base.Ui32(v376) <= base.Ui32(int32(268435455)) {
									v413 = v376 | int32(-536870912)
									v419 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4))) = int32(base.Ui32((v413^base.I32_rotr(v413, int32(16)))&int32(-16711936))>>(uint(v419)%32)) ^ base.I32_rotr(v413, v419)
									v441 = int32(4)
								} else {
									v426 = int32(240)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))) = uint8(v426)
									v433 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 1, 4))) = int32(base.Ui32((v376^base.I32_rotr(v376, int32(16)))&int32(-16711936))>>(uint(v433)%32)) ^ base.I32_rotr(v376, v433)
									v441 = int32(5)
								}
							}
						}
					}
					v442 = v375 + v441
					v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
					if v443 != 0 {
						v212 = v443
						v218 = v442
						continue
					} else {
						break
					}
					break
				}
				v450 = v442
			} else {
				v450 = v210
			}
			v456 = v450 - v144
			v457 = int32(8)
			v463 = v456<<(uint(v457)%32) | int32(base.Ui32(v456&int32(65280))>>(uint(v457)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 2))) = uint16(v463)
			v471 = v450
		}
	}
	return v471
}
