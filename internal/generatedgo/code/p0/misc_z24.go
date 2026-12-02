package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z24cmp_items_by_used_tablesPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 236, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int64)(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 236, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32) int64)(m, v12)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return base.B2i32(base.Ui64(v15) < base.Ui64(v8)) - base.B2i32(base.Ui64(v8) < base.Ui64(v15))
		}
	}
}
func F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	v8 = m.G0
	v10 = v8 - int32(1136)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v15 = F__Z21tablename_to_filenamePKcPcm(m, v12, v10+int32(624))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v22 = F__Z21tablename_to_filenamePKcPcm(m, v19, v10+int32(112))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = l1 - int32(1)
	switch l5 {
	case 0:
		goto L7
	case 1:
		goto L6
	default:
		goto L5
	}
L4:
	;
	if v25 == v202-l0 {
		goto L50
	} else {
		goto L51
	}
L5:
	;
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(36))), 0, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(32))), 0, 4))) = int32(8911915)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = int32(8911900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v10 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v10 + int32(624)
	v160 = int32(16)
	v163 = m.G0
	v165 = v163 - v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4))) = v10 + v160
	if l2 == v144 {
		v195 = l0
		goto L37
	} else {
		goto L38
	}
L6:
	;
	v84 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(100))), 0, 4))) = v84
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(96))), 0, 4))) = int32(8911905)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 88, 4))) = int32(8911900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 92, 4))) = v10 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4))) = v10 + int32(624)
	v103 = m.G0
	v105 = v103 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4))) = v10 + int32(80)
	if l2 == v84 {
		v135 = l0
		goto L23
	} else {
		goto L24
	}
L7:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10-int32(-64))), 0, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = int32(8911900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = int32(8911911)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v10 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = v10 + int32(624)
	v43 = m.G0
	v45 = v43 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = v10 + int32(48)
	if l2 == v28 {
		v75 = l0
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v202 = v75
	goto L4
L9:
	;
	v80 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))) = uint8(v80)
	goto L8
L10:
	;
	v49 = l0 + v25
	v50 = l0
	v52 = l2
	goto L11
L11:
	;
	if v50 == v49 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v75 = v56
	goto L9
L13:
	;
	v75 = v49
	goto L9
L14:
	;
	goto L15
L15:
	;
	v56 = v50
	v58 = v52
	goto L17
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = v70 + int32(4)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	if v74 != 0 {
		v50 = v56
		v52 = v74
		goto L11
	} else {
		goto L21
	}
L17:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v61)
	if v61 == int32(0) {
		goto L16
	} else {
		goto L19
	}
L18:
	;
	v75 = v49
	goto L9
L19:
	;
	v65 = int32(1)
	v68 = v56 + v65
	if v68 != v49 {
		v56 = v68
		v58 = v58 + v65
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	goto L12
L22:
	;
	v202 = v135
	goto L4
L23:
	;
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))) = uint8(v140)
	goto L22
L24:
	;
	v109 = l0 + v25
	v110 = l0
	v112 = l2
	goto L25
L25:
	;
	if v110 == v109 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v135 = v116
	goto L23
L27:
	;
	v135 = v109
	goto L23
L28:
	;
	goto L29
L29:
	;
	v116 = v110
	v118 = v112
	goto L31
L30:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 12, 4))) = v130 + int32(4)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v134 != 0 {
		v110 = v116
		v112 = v134
		goto L25
	} else {
		goto L35
	}
L31:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v121)
	if v121 == int32(0) {
		goto L30
	} else {
		goto L33
	}
L32:
	;
	v135 = v109
	goto L23
L33:
	;
	v125 = int32(1)
	v128 = v116 + v125
	if v128 != v109 {
		v116 = v128
		v118 = v118 + v125
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	goto L26
L36:
	;
	v202 = v195
	goto L4
L37:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 1))) = uint8(v200)
	goto L36
L38:
	;
	v169 = l0 + v25
	v170 = l0
	v172 = l2
	goto L39
L39:
	;
	if v170 == v169 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v195 = v176
	goto L37
L41:
	;
	v195 = v169
	goto L37
L42:
	;
	goto L43
L43:
	;
	v176 = v170
	v178 = v172
	goto L45
L44:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 12, 4))) = v190 + int32(4)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
	if v194 != 0 {
		v170 = v176
		v172 = v194
		goto L39
	} else {
		goto L49
	}
L45:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v181)
	if v181 == int32(0) {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v195 = v169
	goto L37
L47:
	;
	v185 = int32(1)
	v188 = v176 + v185
	if v188 != v169 {
		v176 = v188
		v178 = v178 + v185
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	goto L40
L50:
	;
	v209 = v10 + int32(624)
	v212 = F_strlen(m, v209)
	mBase = m.M
	v213 = F_strlen(m, l2)
	mBase = m.M
	if base.Ui32(v213) < base.Ui32(v212) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	v229 = int32(0)
	goto L52
L52:
	;
	m.G0 = v10 + int32(1136)
	return v229
L53:
	;
	v215 = v209
	goto L55
L54:
	;
	v215 = l2
	goto L55
L55:
	;
	v218 = F_strlen(m, v10+int32(112))
	mBase = m.M
	v219 = F_strlen(m, v215)
	mBase = m.M
	if base.Ui32(v219) < base.Ui32(v218) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v221 = v10 + int32(112)
	goto L58
L57:
	;
	v221 = v215
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v221
	F_my_error(m, int32(1680), int32(0), v10)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v229 = int32(140)
	goto L52
}
func F__Z24fil_crypt_threads_signalb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	v4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
	if v4 != 0 {
		v6 = F___pthread_mutex_lock(m, int32(27586872))
		mBase = m.M
		v8 = int32(0)
		v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
		if v9 == v8 {
		} else {
			if l0 != 0 {
				v12 = int32(27586900)
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
				if v14 == int32(0) {
					v18 = F___private_cond_signal(m, v12, int32(-1))
					mBase = m.M
				} else {
					v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
					if v19 != 0 {
						v21 = int32(27586908)
						for {
							v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
							v28 = base.AtomicRmwCmpxchg32(m, v21, int32(0), v24, v24+int32(1))
							if v24 != v28 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v21, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
				v38 = int32(27586900)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
				if v40 == int32(0) {
					v44 = F___private_cond_signal(m, v38, int32(1))
					mBase = m.M
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
					if v45 != 0 {
						v47 = int32(27586908)
						for {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
							v54 = base.AtomicRmwCmpxchg32(m, v47, int32(0), v50, v50+int32(1))
							if v50 != v54 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v47, int32(1))
						mBase = m.M
					} else {
					}
				}
			}
		}
		v65 = F___pthread_mutex_unlock(m, int32(27586872))
		mBase = m.M
	} else {
	}
	return
}
func F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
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
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(4656)
	m.G0 = v15
	v20 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v4, int32(1024), v4)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v20
	goto L5
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4616, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4644, 4))) = l1
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4624, 8))) = v35
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4640, 4))) = v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	if v40 == v37 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v569 != 0 {
		goto L115
	} else {
		goto L116
	}
L7:
	;
	v562 = v67
	goto L6
L8:
	;
	v313 = F__Z16pars_info_createv(m)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L1
	} else {
		goto L78
	}
L9:
	;
	v47 = v40
	v48 = int32(18637428)
	v49 = v4
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4640, 4))) = v47
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v15+int32(4616), v15+int32(16), int32(1))
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L12
	}
L11:
	;
	if v76 != 0 {
		v562 = v76
		goto L6
	} else {
		goto L22
	}
L12:
	;
	v67 = F__ZL14fts_drop_tableP5trx_tPKcb(m, l0, v15+int32(16), int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v67 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v70 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	if v70 != int32(2) {
		goto L7
	} else {
		goto L17
	}
L15:
	;
	v76 = v49
	goto L16
L16:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	if v77 != 0 {
		v47 = v77
		v48 = v48 + int32(4)
		v49 = v76
		goto L10
	} else {
		goto L21
	}
L17:
	;
	if v67 == int32(1000) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v75 = v49
	goto L20
L19:
	;
	v75 = v67
	goto L20
L20:
	;
	v76 = v75
	goto L16
L21:
	;
	goto L11
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	if v81 == int32(0) {
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v89 = v81
	v94 = v4
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4640, 4))) = v89
	v105 = v15 + int32(16) + v94*int32(654)
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v15+int32(4616), v105, int32(1))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L1
	} else {
		goto L26
	}
L25:
	;
	goto L8
L26:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4640, 4)))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8768171, 0, 1))))
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v114 == int32(0) {
		v137 = v113
		v138 = v114
		goto L29
	} else {
		goto L30
	}
L27:
	;
	F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m, v164, v20)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L44
	}
L28:
	;
	if v139 != 0 {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v139 = v138 - v137
	goto L28
L30:
	;
	if v113 != v114 {
		v137 = v113
		v138 = v114
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v122 = v109 + int32(1)
	v123 = int32(8768172)
	goto L32
L32:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == int32(0) {
		v137 = v126
		v138 = v127
		goto L29
	} else {
		goto L34
	}
L33:
	;
	v137 = v126
	v138 = v127
	goto L29
L34:
	;
	v130 = int32(1)
	if v126 == v127 {
		v122 = v122 + v130
		v123 = v123 + v130
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v141 = F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm(m, v105, l1, int32(1))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L1
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v150 = F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm(m, v105, l1, int32(2))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L1
	} else {
		goto L41
	}
L39:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v141, v20, int32(8667380), int32(6), int32(512), int32(8))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	v164 = v141
	goto L27
L41:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v150, v20, int32(8416957), int32(1), int32(0), int32(50))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m, v150, v20, int32(8618674), int32(1), int32(256), int32(200))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v164 = v150
	goto L27
L44:
	;
	v167 = F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m, v164, l0)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L1
	} else {
		goto L48
	}
L45:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(40))), 0, 4)))
	v234 = v20 + v233
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v235 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(0)
	v562 = int32(11)
	goto L6
L47:
	;
	if v164 != 0 {
		goto L45
	} else {
		goto L60
	}
L48:
	;
	if v167 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v174 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, v164, int32(8785806), int32(3), int32(1))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L52
	}
L50:
	;
	v217 = v167
	goto L51
L51:
	;
	v220 = F__Z9ut_strerr7dberr_t(m, v217)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L1
	} else {
		goto L58
	}
L52:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 28, 4))) = (v176-int32(-1048576))&int32(1072693248) | v176&int32(-1072693249)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 40, 4)))
	v192 = v185 + int32(base.Ui32(v176)>>(uint(int32(20))%32))&int32(1023)*int32(12)
	if v139 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v195 = int32(8667380)
	goto L55
L54:
	;
	v195 = int32(8416957)
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v195
	v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 2))))
	v199 = v192 + int32(10)
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	v201 = int32(16)
	v205 = (v197 | v200<<(uint(v201)%32)) & int32(12578816)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 2))) = uint16(v205)
	v208 = int32(base.Ui32(v205) >> (uint(v201) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))) = uint8(v208)
	v210 = int32(0)
	v213 = F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m, v174, l0, v210, v210, int32(1))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	if v213 == int32(0) {
		goto L47
	} else {
		goto L57
	}
L57:
	;
	v217 = v213
	goto L51
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v220
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v105
	F__Z17sql_print_warningPKcz(m, int32(8513646), v15)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	goto L46
L60:
	;
	goto L46
L61:
	;
	if v280 == v20 {
		goto L73
	} else {
		goto L74
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v234
	v280 = int32(0)
	v282 = v234
	goto L61
L63:
	;
	v241 = v235
	goto L64
L64:
	;
	if base.Ui32(v241) <= base.Ui32(v234) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v260 = v234 - v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = v260
	v280 = v241
	v282 = v260
	goto L61
L66:
	;
	goto L65
L67:
	;
	v252 = v241 + int32(36)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	if base.Ui32(v234) <= base.Ui32(v241+v253) {
		goto L66
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v20, v241)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L1
	} else {
		goto L71
	}
L70:
	;
	goto L69
L71:
	;
	if v257 != 0 {
		v241 = v257
		goto L64
	} else {
		goto L72
	}
L72:
	;
	goto L62
L73:
	;
	v297 = v94 + int32(1)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297<<(uint(int32(2))%32))), 18637424, 4)))
	if v300 != 0 {
		v89 = v300
		v94 = v297
		goto L24
	} else {
		goto L77
	}
L74:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(40))), 0, 4)))
	if v282 != v292 {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v20, v280)
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L1
	} else {
		goto L76
	}
L76:
	;
	goto L73
L77:
	;
	goto L25
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4640, 4))) = int32(8768171)
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v15+int32(4616), v15+int32(3952), int32(1))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L1
	} else {
		goto L79
	}
L79:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v313, int32(8643174), v15+int32(3952))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v330 = F__Z8pars_sqlP11pars_info_tPKc(m, v313, int32(8944831))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L1
	} else {
		goto L81
	}
L81:
	;
	v332 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v330)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L1
	} else {
		goto L82
	}
L82:
	;
	F__Z14que_graph_freeP10que_fork_t(m, v330)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L1
	} else {
		goto L83
	}
L83:
	;
	if l2 != 0 {
		v562 = v332
		goto L6
	} else {
		goto L84
	}
L84:
	;
	if v332 != 0 {
		v562 = v332
		goto L6
	} else {
		goto L85
	}
L85:
	;
	v336 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 2))))
	v338 = l1 + int32(78)
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	if (v336|v339<<(uint(int32(16))%32))&int32(1048575) != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v552 = int32(0)
	v555 = F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m, v547, l0, v552, v552, int32(1))
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L1
	} else {
		goto L114
	}
L87:
	;
	v346 = int32(2)
	v348 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, l1, int32(8720880), v346, v346)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L1
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v512 = F__Z21dict_mem_index_createP12dict_table_tPKcmm(m, l1, int32(8720880), int32(2), int32(1))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L1
	} else {
		goto L113
	}
L90:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 28, 4))) = (v350-int32(-1048576))&int32(1072693248) | v350&int32(-1072693249)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 40, 4)))
	v360 = int32(20)
	v362 = int32(1023)
	v366 = v359 + int32(base.Ui32(v350)>>(uint(v360)%32))&v362*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4))) = int32(8787414)
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 2))))
	v370 = int32(10)
	v371 = v366 + v370
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	v373 = int32(16)
	v377 = (v369 | v372<<(uint(v373)%32)) & int32(12578816)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 2))) = uint16(v377)
	v380 = int32(base.Ui32(v377) >> (uint(v373) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))) = uint8(v380)
	v383 = v15 + int32(8)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 2))))
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	v396 = v384 + int32(base.Ui32(v385|v386<<(uint(v373)%32))>>(uint(v370)%32))&v362*v360
	v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 1, 1))))
	if v401&int32(32) != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 28, 4))) = (v477-int32(-1048576))&int32(1072693248) | v477&int32(-1072693249)
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 40, 4)))
	v493 = v486 + int32(base.Ui32(v477)>>(uint(int32(20))%32))&int32(1023)*int32(12)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 4, 4))) = v494
	v496 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 2))))
	v498 = v493 + int32(10)
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 1))))
	v500 = int32(16)
	v504 = (v496 | v499<<(uint(v500)%32)) & int32(12578816)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 8, 2))) = uint16(v504)
	v507 = int32(base.Ui32(v504) >> (uint(v500) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 1))) = uint8(v507)
	v547 = v348
	goto L86
L92:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	if v404 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L93:
	;
	goto L94
L94:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v440 = base.I32_div_s(v396-v437, int32(20))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	if v441 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L95:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8))) = int64(0)
	goto L91
L96:
	;
	goto L97
L97:
	;
	v409 = F_strlen(m, v404)
	mBase = m.M
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	if v410 != v396 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v418 = v404
	v419 = v409
	v420 = (v396 - v410) >> (uint(int32(5)) % 32)
	goto L101
L99:
	;
	v431 = v404
	v432 = v409
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = v431
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = v432
	goto L91
L101:
	;
	v423 = int32(1)
	v424 = v418 + v419 + v423
	v425 = F_strlen(m, v424)
	mBase = m.M
	v427 = v420 - v423
	if v427 != 0 {
		v418 = v424
		v419 = v425
		v420 = v427
		goto L101
	} else {
		goto L103
	}
L102:
	;
	v431 = v424
	v432 = v425
	goto L100
L103:
	;
	goto L102
L104:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8))) = int64(0)
	goto L91
L105:
	;
	goto L106
L106:
	;
	v446 = F_strlen(m, v441)
	mBase = m.M
	if v396 != v437 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v451 = v441
	v452 = v446
	v453 = v440
	goto L110
L108:
	;
	v464 = v441
	v465 = v446
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 4, 4))) = v465
	goto L91
L110:
	;
	v456 = int32(1)
	v457 = v451 + v452 + v456
	v458 = F_strlen(m, v457)
	mBase = m.M
	v460 = v453 - v456
	if v460 != 0 {
		v451 = v457
		v452 = v458
		v453 = v460
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v464 = v457
	v465 = v458
	goto L109
L112:
	;
	goto L111
L113:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 28, 4))) = (v514-int32(-1048576))&int32(1072693248) | v514&int32(-1072693249)
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 40, 4)))
	v530 = v523 + int32(base.Ui32(v514)>>(uint(int32(20))%32))&int32(1023)*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 4, 4))) = int32(8787414)
	v533 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 8, 2))))
	v535 = v530 + int32(10)
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 1))))
	v537 = int32(16)
	v541 = (v533 | v536<<(uint(v537)%32)) & int32(12578816)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 8, 2))) = uint16(v541)
	v544 = int32(base.Ui32(v541) >> (uint(v537) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 1))) = uint8(v544)
	v547 = v512
	goto L86
L114:
	;
	v562 = v555
	goto L6
L115:
	;
	v573 = v569
	goto L118
L116:
	;
	goto L117
L117:
	;
	m.G0 = v15 + int32(4656)
	return v562
L118:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v20, v573)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L1
	} else {
		goto L120
	}
L119:
	;
	goto L117
L120:
	;
	if v582 != 0 {
		v573 = v582
		goto L118
	} else {
		goto L121
	}
L121:
	;
	goto L119
}
func F__Z24get_sys_var_value_originPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471000, 0, 4)))
	if v5 == v2 {
		v31 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v31
L2:
	;
	v10 = v2
	goto L3
L3:
	;
	v11 = int32(27470988)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 12, 4)))
	if base.Ui32(v10) < base.Ui32(v13) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4)))
	v31 = v29
	goto L1
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
	if l0 != v21 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 20, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v10*int32(12))), 8, 4)))
	v20 = v19
	goto L8
L7:
	;
	v20 = int32(0)
	goto L8
L8:
	;
	goto L5
L9:
	;
	v25 = v10 + int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471000, 0, 4)))
	if base.Ui32(v25) < base.Ui32(v27) {
		v10 = v25
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L4
L12:
	;
	v31 = int32(0)
	goto L1
}
func F__Z24innodb_get_binlog_readerb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	v4 = m.G0
	v6 = F__Znwm(m, int32(1400))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		v12 = int32(0)
		v13 = int32(m.ExcTag)
		v14 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v4
		if v12 == int32(0) {
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v20 == int32(0) {
			} else {
				v24 = F_malloc_usable_size(m, v12)
				mBase = m.M
				v27 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v24))
			}
		}
		F_dlfree(m, v12)
		mBase = m.M
		{
			m.ExcTag = uint32(v13)
			m.ExcVals[0] = uint64(v14)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v8 = int64(0)
		v10 = F__ZN23ha_innodb_binlog_readerC2Ebyy(m, v6, l0, v8, v8)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			v12 = v6
			v13 = int32(m.ExcTag)
			v14 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v4
			if v12 == int32(0) {
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v20 == int32(0) {
				} else {
					v24 = F_malloc_usable_size(m, v12)
					mBase = m.M
					v27 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v24))
				}
			}
			F_dlfree(m, v12)
			mBase = m.M
			{
				m.ExcTag = uint32(v13)
				m.ExcVals[0] = uint64(v14)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__Z24load_global_binlog_stateP21rpl_binlog_state_base(m *base.Module) {
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v2 = F___pthread_mutex_lock(m, int32(27468816))
	F__ZN21rpl_binlog_state_base11load_nolockEPS_(m, int32(27612256), int32(27468748))
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		v8 = F___pthread_mutex_unlock(m, int32(27468816))
		return
	}
}
func F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v477 int32
	_ = v477
	var v484 int32
	_ = v484
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v585 int64
	_ = v585
	var v594 int32
	_ = v594
	var v608 int32
	_ = v608
	var v611 int64
	_ = v611
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int64
	_ = v658
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v674 int32
	_ = v674
	var v720 int32
	_ = v720
	v23 = m.G0
	v25 = v23 - int32(16)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v34 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v25+int32(8), int32(27585512), v32, v33)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__ZN14LockMultiGuardD2Ev(m, v34)
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L2
	} else {
		goto L154
	}
L2:
	;
	return
L3:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v37 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v48 = v37
	goto L5
L5:
	;
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 40, 8)))
	if v32 != v62 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v66 = l3 - int32(2)
	v68 = base.B2i32(int32(0) <= v28)
	goto L12
L7:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 4)))
	if v64 != 0 {
		v48 = v64
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	goto L1
L11:
	;
	goto L1
L12:
	;
	v77 = v48
	goto L15
L14:
	;
	m.ExcPending = 0
	m.G0 = v25
	F__ZSt9terminatev(m)
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L2
	} else {
		goto L153
	}
L15:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	if v68 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 56, 4)))
	v233 = v220
	v234 = v221
	goto L42
L18:
	;
	v94 = int32(0)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 97, 2))))
	if v96 == v94 {
		v133 = v94
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v167 = int32(0)
	v169 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 99, 2))))
	v170 = int32(8)
	v176 = (v169<<(uint(v170)%32) | int32(base.Ui32(v169)>>(uint(v170)%32))) & int32(65535)
	if base.Ui32(int32(116)) <= base.Ui32(v176) {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))))
	if v134 == int32(0) {
		v220 = v133
		v221 = v94
		goto L17
	} else {
		goto L27
	}
L22:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v104 = int32(8)
	v114 = (v101 - int32(1)) & (v91 + (v96<<(uint(v104)%32)|int32(base.Ui32(v96)>>(uint(v104)%32)))&int32(65535) + int32(99))
	if base.Ui32(v114) < base.Ui32(int32(112)) {
		v133 = int32(0)
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(40))), 0, 2))))
	v122 = int32(8)
	if base.Ui32(v114) <= base.Ui32((v121<<(uint(v122)%32)|int32(base.Ui32(v121)>>(uint(v122)%32)))&int32(65535)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v130 = v91 + v114
	goto L26
L25:
	;
	v130 = int32(0)
	goto L26
L26:
	;
	v133 = v130
	goto L21
L27:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v141 = int32(8)
	v149 = (v138 - int32(1)) & (l3 + (v134<<(uint(v141)%32)|int32(base.Ui32(v134)>>(uint(v141)%32)))&int32(65535))
	if base.Ui32(v149) < base.Ui32(int32(112)) {
		v220 = v133
		v221 = v94
		goto L17
	} else {
		goto L28
	}
L28:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(40))), 0, 2))))
	v158 = int32(8)
	if base.Ui32(v149) <= base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(65535)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v166 = v152 + v149
	goto L31
L30:
	;
	v166 = int32(0)
	goto L31
L31:
	;
	v220 = v133
	v221 = v166
	goto L17
L32:
	;
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+int32(40))), 0, 2))))
	v184 = int32(8)
	if base.Ui32(v176) <= base.Ui32((v183<<(uint(v184)%32)|int32(base.Ui32(v183)>>(uint(v184)%32)))&int32(65535)) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	v193 = v167
	goto L34
L34:
	;
	v194 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 2))))
	v195 = int32(8)
	v201 = (v194<<(uint(v195)%32) | int32(base.Ui32(v194)>>(uint(v195)%32))) & int32(65535)
	if base.Ui32(v201) < base.Ui32(int32(116)) {
		v220 = v193
		v221 = v167
		goto L17
	} else {
		goto L38
	}
L35:
	;
	v192 = v91 + v176
	goto L37
L36:
	;
	v192 = int32(0)
	goto L37
L37:
	;
	v193 = v192
	goto L34
L38:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+int32(40))), 0, 2))))
	v210 = int32(8)
	if base.Ui32(v201) <= base.Ui32((v209<<(uint(v210)%32)|int32(base.Ui32(v209)>>(uint(v210)%32)))&int32(65535)) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v218 = v204 + v201
	goto L41
L40:
	;
	v218 = int32(0)
	goto L41
L41:
	;
	v220 = v193
	v221 = v218
	goto L17
L42:
	;
	if l2 != v233 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v616 = int32(base.Ui32(v423&int32(65528)) >> (uint(int32(3)) % 32))
	if v581 != 0 {
		goto L135
	} else {
		goto L136
	}
L45:
	;
	if v233 == int32(0) {
		goto L11
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v585 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 40, 8)))
	v594 = v77
	goto L131
L48:
	;
	if v234 == int32(0) {
		goto L11
	} else {
		goto L49
	}
L49:
	;
	if v68 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	goto L81
L51:
	;
	v257 = int32(4)
	v259 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v257)), 0, 2))))
	v260 = int32(8)
	v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233-v257)), 0, 2))))
	v271 = int32(0)
	v274 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233-int32(2))), 0, 2))))
	if v274 == v271 {
		v310 = v271
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v350 = int32(5)
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-v350)), 0, 2))))
	v353 = int32(8)
	v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233-v350)), 0, 2))))
	v367 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233-int32(2))), 0, 2))))
	v374 = (v367<<(uint(v353)%32) | int32(base.Ui32(v367)>>(uint(v353)%32))) & int32(65535)
	if base.Ui32(int32(116)) <= base.Ui32(v374) {
		goto L69
	} else {
		goto L70
	}
L54:
	;
	v311 = int32(base.Ui32(v259)>>(uint(v260)%32)) | v259<<(uint(v260)%32)
	v312 = int32(base.Ui32(v266)>>(uint(v260)%32)) | v266<<(uint(v260)%32)
	v315 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(2))), 0, 2))))
	if v315 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v282 = int32(8)
	v290 = (v279 - int32(1)) & (v233 + (v274<<(uint(v282)%32)|int32(base.Ui32(v274)>>(uint(v282)%32)))&int32(65535))
	if base.Ui32(v290) < base.Ui32(int32(112)) {
		v310 = int32(0)
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v298 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293+int32(40))), 0, 2))))
	v299 = int32(8)
	if base.Ui32(v290) <= base.Ui32((v298<<(uint(v299)%32)|int32(base.Ui32(v298)>>(uint(v299)%32)))&int32(65535)) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v307 = v293 + v290
	goto L59
L58:
	;
	v307 = int32(0)
	goto L59
L59:
	;
	v310 = v307
	goto L54
L60:
	;
	v423 = v312
	v424 = v310
	v425 = int32(0)
	v429 = v311
	goto L50
L61:
	;
	goto L62
L62:
	;
	v319 = int32(8)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v332 = (v234 + (v315<<(uint(v319)%32)|int32(base.Ui32(v315)>>(uint(v319)%32)))&int32(65535)) & (v329 - int32(1))
	if base.Ui32(v332) < base.Ui32(int32(112)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v423 = v312
	v424 = v310
	v425 = int32(0)
	v429 = v311
	goto L50
L64:
	;
	goto L65
L65:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(40))), 0, 2))))
	v341 = int32(8)
	if base.Ui32(v332) <= base.Ui32((v340<<(uint(v341)%32)|int32(base.Ui32(v340)>>(uint(v341)%32)))&int32(65535)) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v349 = v335 + v332
	goto L68
L67:
	;
	v349 = int32(0)
	goto L68
L68:
	;
	v423 = v312
	v424 = v310
	v425 = v349
	v429 = v311
	goto L50
L69:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v382 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+int32(40))), 0, 2))))
	v383 = int32(8)
	if base.Ui32(v374) <= base.Ui32((v382<<(uint(v383)%32)|int32(base.Ui32(v382)>>(uint(v383)%32)))&int32(65535)) {
		goto L72
	} else {
		goto L73
	}
L70:
	;
	v392 = int32(0)
	goto L71
L71:
	;
	v393 = int32(base.Ui32(v352)>>(uint(v353)%32)) | v352<<(uint(v353)%32)
	v394 = int32(base.Ui32(v359)>>(uint(v353)%32)) | v359<<(uint(v353)%32)
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234-int32(2))), 0, 2))))
	v398 = int32(8)
	v404 = (v397<<(uint(v398)%32) | int32(base.Ui32(v397)>>(uint(v398)%32))) & int32(65535)
	if base.Ui32(v404) < base.Ui32(int32(116)) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v391 = v377 + v374
	goto L74
L73:
	;
	v391 = int32(0)
	goto L74
L74:
	;
	v392 = v391
	goto L71
L75:
	;
	v423 = v394
	v424 = v392
	v425 = int32(0)
	v429 = v393
	goto L50
L76:
	;
	goto L77
L77:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408+int32(40))), 0, 2))))
	v414 = int32(8)
	if base.Ui32(v404) <= base.Ui32((v413<<(uint(v414)%32)|int32(base.Ui32(v413)>>(uint(v414)%32)))&int32(65535)) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v422 = v408 + v404
	goto L80
L79:
	;
	v422 = int32(0)
	goto L80
L80:
	;
	v423 = v394
	v424 = v392
	v425 = v422
	v429 = v393
	goto L50
L81:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v433 = v431 + int32(88)
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	if v440&int32(15) == int32(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L44
L85:
	;
	v446 = int32(10)
	v448 = base.AtomicRmwCmpxchg32(m, v433, int32(4), int32(0), v446)
	v581 = v448 & v446
	goto L84
L86:
	;
	goto L87
L87:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 4, 4)))
	v454 = v452 & int32(1073741823)
	v455 = m.G1
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455+int32(4))), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 20, 4)))
	if v454 != v459 {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	v581 = v574
	goto L84
L89:
	;
	v574 = v568
	goto L88
L90:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 4))) = v544
	v547 = v458 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 12, 4))) = v547
	v550 = v431 + int32(104)
	if v544 != v547 {
		goto L127
	} else {
		goto L128
	}
L91:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 8, 4)))
	if v531 == int32(0) {
		v541 = v528
		goto L90
	} else {
		goto L123
	}
L92:
	;
	v484 = int32(56)
	if v454 == int32(1073741822) {
		v568 = v484
		goto L89
	} else {
		goto L99
	}
L93:
	;
	if v451&int32(8) == int32(0) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	if v451&int32(3) != int32(1) {
		goto L92
	} else {
		goto L97
	}
L95:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 20, 4)))
	if int32(0) <= v465 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 20, 4))) = int32(0)
	v528 = v452 & int32(1073741824)
	goto L91
L97:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v477) {
		v568 = int32(6)
		goto L89
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 20, 4))) = v477 + int32(1)
	v574 = int32(0)
	goto L88
L99:
	;
	if v454 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v451&int32(128) != 0 {
		goto L106
	} else {
		goto L107
	}
L101:
	;
	if v452 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v574 = int32(10)
	goto L88
L104:
	;
	if v451&int32(4) != 0 {
		goto L100
	} else {
		goto L105
	}
L105:
	;
	goto L103
L106:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 76, 4)))
	if v496 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	v509 = v459
	goto L108
L108:
	;
	v514 = base.AtomicRmwCmpxchg32(m, v433, int32(4), v452, v509|v452&int32(1073741824))
	if v452 != v514 {
		goto L115
	} else {
		goto L116
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 76, 4))) = int32(-12)
	goto L111
L110:
	;
	goto L111
L111:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 80, 4))) = v431 + int32(104)
	if v501 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v507 = v459 | int32(-2147483648)
	goto L114
L113:
	;
	v507 = v459
	goto L114
L114:
	;
	v509 = v507
	goto L108
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 80, 4))) = int32(0)
	v518 = int32(12)
	if v451&v518 == v518 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	if v451&int32(8) == int32(0) {
		v541 = v452
		goto L90
	} else {
		goto L122
	}
L118:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 8, 4)))
	if v522 != 0 {
		v568 = v484
		goto L89
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v574 = int32(10)
	goto L88
L121:
	;
	goto L120
L122:
	;
	v528 = v452
	goto L91
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 80, 4))) = int32(0)
	if v451&int32(4) != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v540 = int32(56)
	goto L126
L125:
	;
	v540 = int32(10)
	goto L126
L126:
	;
	v574 = v540
	goto L88
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544-int32(4))), 0, 4))) = v550
	goto L129
L128:
	;
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 72, 4))) = v550
	v556 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 80, 4))) = v556
	if v541 == v556 {
		v568 = v556
		goto L89
	} else {
		goto L130
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 20, 4))) = int32(0)
	v568 = int32(62)
	goto L89
L131:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 16, 4)))
	if v608 == int32(0) {
		goto L11
	} else {
		goto L133
	}
L132:
	;
	v77 = v608
	goto L15
L133:
	;
	v611 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 40, 8)))
	if v585 != v611 {
		v594 = v608
		goto L131
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v433)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L14
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 48, 4)))
	if base.Ui32(v619) <= base.Ui32(v616) {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	goto L137
L139:
	;
	v666 = F___pthread_mutex_unlock(m, v433)
	mBase = m.M
	v233 = v424
	v234 = v425
	goto L42
L140:
	;
	v623 = v77 - int32(-64) + int32(base.Ui32(v616)>>(uint(int32(3))%32))
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))))
	v627 = v616 & int32(7)
	v629 = v624 & base.I32_rotl(int32(-2), v627)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 1))) = uint8(v629)
	if int32(base.Ui32(v624)>>(uint(v627)%32))&int32(1) == int32(0) {
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1328, 4))) = v641 - int32(1)
	if v223&int32(256) != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 56, 4))) = v645 & int32(-257)
	goto L144
L143:
	;
	goto L144
L144:
	;
	goto L145
L145:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16872520), v223, v651, v33, v652, int32(base.Ui32(v429&int32(65528))>>(uint(int32(3))%32)), v653, v431, int32(1))
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	goto L139
L147:
	;
	v657 = int32(m.ExcTag)
	v658 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v25
	F__ZN14LockMultiGuardD2Ev(m, v34)
	mBase = m.M
	v662 = m.ExcPending
	if v662 != 0 {
		goto L14
	} else {
		goto L149
	}
L148:
	;
	goto L146
L149:
	;
	goto L150
L150:
	;
	{
		m.ExcTag = uint32(v657)
		m.ExcVals[0] = uint64(v658)
		m.ExcPending = 1
	}
	goto L152
L152:
	;
	goto L14
L153:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L154:
	;
	m.G0 = v25 + int32(16)
	return
}
func F__Z24mysql_bin_log_commit_posP3THDPyPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v21 int64
	_ = v21
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395614, 0, 1))))
	if v5 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
		if v9 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11<<(uint(int32(5))%32))), 7552, 4)))
			if v15 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v15 + int32(680)
				v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1192, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v21
				return
			}
		}
	}
}
func F__Z24pull_out_semijoin_tablesP4JOIN(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v52 int32
	_ = v52
	var v67 int32
	_ = v67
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
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int64
	_ = v208
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v227 int64
	_ = v227
	var v238 int32
	_ = v238
	var v239 int64
	_ = v239
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v242 int32
	_ = v242
	var v243 int64
	_ = v243
	var v247 int64
	_ = v247
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v299 int64
	_ = v299
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v330 int64
	_ = v330
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int64
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v376 int32
	_ = v376
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v424 int32
	_ = v424
	var v442 int64
	_ = v442
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int64
	_ = v519
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v524 int32
	_ = v524
	var v525 int64
	_ = v525
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v535 int32
	_ = v535
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v593 int32
	_ = v593
	var v603 int32
	_ = v603
	var v604 int64
	_ = v604
	var v607 int64
	_ = v607
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v680 int64
	_ = v680
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int64
	_ = v701
	var v702 int32
	_ = v702
	var v703 int64
	_ = v703
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v774 int32
	_ = v774
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v844 int32
	_ = v844
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v896 int32
	_ = v896
	var v897 int64
	_ = v897
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v931 int32
	_ = v931
	var v932 int64
	_ = v932
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v966 int32
	_ = v966
	var v967 int64
	_ = v967
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v1003 int32
	_ = v1003
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1039 int32
	_ = v1039
	var v1073 int32
	_ = v1073
	v27 = m.G0
	v29 = v27 - int32(80)
	m.G0 = v29
	v32 = v29 + int32(36)
	v34 = v29 + int32(52)
	v36 = v29 + int32(68)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v40 = v38 + int32(244)
	goto L1
L1:
	;
	v52 = v40
	goto L4
L3:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L228
	} else {
		goto L229
	}
L4:
	;
	goto L8
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(16762568)
	if v991 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L7:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v976 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 1))))
	v991 = v975
	v994 = v844
	v1003 = v976
	goto L6
L8:
	;
	goto L11
L9:
	;
	goto L7
L10:
	;
	v966 = int32(m.ExcTag)
	v967 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v972 = F__ZN18Json_writer_objectD2Ev(m, v29-int32(-64))
	mBase = m.M
	v973 = m.ExcPending
	if v973 != 0 {
		goto L3
	} else {
		goto L205
	}
L11:
	;
	goto L14
L12:
	;
	goto L9
L13:
	;
	v931 = int32(m.ExcTag)
	v932 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v937 = F__ZN18Json_writer_objectD2Ev(m, v29+int32(48))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L10
	} else {
		goto L204
	}
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 4)))
	if v68 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L12
L16:
	;
	v896 = int32(m.ExcTag)
	v897 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v902 = F__ZN17Json_writer_arrayD2Ev(m, v29+int32(32))
	mBase = m.M
	v903 = m.ExcPending
	if v903 != 0 {
		goto L13
	} else {
		goto L203
	}
L17:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v604 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 16, 8)))
	v607 = v604 & (v330 ^ int64(-1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 72, 8))) = v607
	if v330 == int64(0) {
		v991 = v161
		v994 = v67
		v1003 = int32(0)
		goto L6
	} else {
		goto L148
	}
L18:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10300, 4)))
	if v71 != 0 {
		goto L31
	} else {
		goto L32
	}
L19:
	;
	goto L20
L20:
	;
	m.G0 = v29 + int32(80)
	return int32(0)
L21:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v166 = v165
	goto L63
L22:
	;
	v144 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 1))) = uint8(v144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(16762568)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = v148
	if v148 == v144 {
		v161 = v144
		goto L21
	} else {
		goto L53
	}
L23:
	;
	v137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 1))) = uint8(v137)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(16762568)
	v161 = v137
	goto L21
L24:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 36, 4)))
	if v132 == int32(0) {
		goto L22
	} else {
		goto L52
	}
L25:
	;
	if v126 == int32(0) {
		goto L23
	} else {
		goto L51
	}
L26:
	;
	v110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 1))) = uint8(v110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4))) = int32(16257352)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4))) = v114
	if v114 == v110 {
		v130 = v97
		goto L24
	} else {
		goto L42
	}
L27:
	;
	v104 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 1))) = uint8(v104)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4))) = int32(16257352)
	v126 = v102
	goto L25
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 36, 4)))
	if v99 == int32(0) {
		goto L26
	} else {
		goto L41
	}
L29:
	;
	if v94 != 0 {
		v97 = v94
		goto L28
	} else {
		goto L40
	}
L30:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 76, 1))) = uint8(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4))) = int32(16257352)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 72, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4))) = v85
	if v85 == v81 {
		v97 = v71
		goto L28
	} else {
		goto L35
	}
L31:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 36, 4)))
	if v72 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 1))) = uint8(v75)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4))) = int32(16257352)
	v94 = v71
	goto L29
L34:
	;
	goto L33
L35:
	;
	goto L36
L36:
	;
	F__ZN11Json_writer12start_objectEv(m, v85)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 10300, 4)))
	v94 = v93
	goto L29
L38:
	;
	goto L16
L39:
	;
	goto L37
L40:
	;
	v102 = int32(0)
	goto L27
L41:
	;
	v102 = v97
	goto L27
L42:
	;
	goto L43
L43:
	;
	v120 = F__ZN11Json_writer10add_memberEPKc(m, v114, int32(8433407))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L47
L45:
	;
	goto L10
L46:
	;
	goto L44
L47:
	;
	F__ZN11Json_writer12start_objectEv(m, v114)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 10300, 4)))
	v126 = v125
	goto L25
L49:
	;
	goto L10
L50:
	;
	goto L48
L51:
	;
	v130 = v126
	goto L24
L52:
	;
	goto L23
L53:
	;
	goto L54
L54:
	;
	v155 = F__ZN11Json_writer10add_memberEPKc(m, v148, int32(8490634))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L58
L56:
	;
	goto L13
L57:
	;
	goto L55
L58:
	;
	F__ZN11Json_writer11start_arrayEv(m, v148)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v161 = v148
	goto L21
L60:
	;
	goto L13
L61:
	;
	goto L59
L62:
	;
	v179 = v69
	goto L75
L63:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	if v170 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L62
L65:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 600, 4)))
	if v171 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	goto L64
L68:
	;
	F__ZL17set_emb_join_nestP4ListI10TABLE_LISTEPS0_(m, v171, v68)
	mBase = m.M
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v166 = v173
	goto L63
L69:
	;
	goto L70
L70:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 148, 4)))
	if v174 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 668, 4))) = v68
	goto L73
L72:
	;
	goto L73
L73:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v166 = v177
	goto L63
L74:
	;
	v330 = v208
	v336 = int32(0)
	v337 = v69
	goto L99
L75:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	if v205 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 72, 8))) = v315
	v991 = v161
	v994 = v67
	v1003 = int32(0)
	goto L6
L77:
	;
	v208 = int64(0)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
	if v211 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 600, 4)))
	if v311 == int32(0) {
		v179 = v204
		goto L75
	} else {
		goto L98
	}
L80:
	;
	v216 = v211
	v217 = v210
	v227 = v208
	goto L83
L81:
	;
	v299 = v208
	goto L82
L82:
	;
	goto L74
L83:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 148, 4)))
	if v238 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v254 = v210
	v255 = v211
	goto L92
L85:
	;
	v239 = int64(0)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 548, 4)))
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 448, 8)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 16, 8)))
	if v241&v243 == v239 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	v250 = v227
	goto L87
L87:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	if v252 != 0 {
		v216 = v252
		v217 = v251
		v227 = v250
		goto L83
	} else {
		goto L91
	}
L88:
	;
	v247 = v239
	goto L90
L89:
	;
	v247 = v241
	goto L90
L90:
	;
	v250 = v247 | v227
	goto L87
L91:
	;
	goto L84
L92:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 148, 4)))
	if v279 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v299 = v250
	goto L82
L94:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 668, 4))) = v68
	goto L96
L95:
	;
	goto L96
L96:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 4, 4)))
	if v283 != 0 {
		v254 = v282
		v255 = v283
		goto L92
	} else {
		goto L97
	}
L97:
	;
	goto L93
L98:
	;
	goto L76
L99:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 4, 4)))
	if v345 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	if v336 == int32(0) {
		goto L17
	} else {
		goto L104
	}
L102:
	;
	v355 = v345
	v356 = v336
	v357 = v344
	goto L103
L103:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 148, 4)))
	if v358 == int32(0) {
		v336 = v356
		v337 = v357
		goto L99
	} else {
		goto L106
	}
L104:
	;
	v350 = int32(0)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4)))
	if v352 == v350 {
		goto L17
	} else {
		goto L105
	}
L105:
	;
	v355 = v352
	v356 = v350
	v357 = v351
	goto L103
L106:
	;
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 440, 8)))
	if v361&(v330|v299) != int64(0) {
		v336 = v356
		v337 = v357
		goto L99
	} else {
		goto L107
	}
L107:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 548, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4)))
	if v367 == int32(0) {
		v336 = v356
		v337 = v357
		goto L99
	} else {
		goto L108
	}
L108:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 16, 8)))
	v376 = v367
	goto L109
L109:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 16, 4)))
	if v401 == int32(64) {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v336 = v356
	v337 = v357
	goto L99
L111:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4)))
	if v593 == v358 {
		v376 = v568
		goto L109
	} else {
		goto L147
	}
L112:
	;
	v535 = v376 + int32(56)
	goto L143
L113:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 112, 4)))
	v407 = v404 + v401*int32(120)
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
	if v408&int32(1) == int32(0) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v415 = v376
	v424 = int32(0)
	goto L115
L115:
	;
	v442 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(8))), 0, 8)))
	if v371&(v330^int64(-1))&v442 != int64(0) {
		v468 = v424
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	v480 = int32(1)
	if (base.I32_wrap_i64(int64(-1)<<(uint(base.I64_extend_i32_u(v479-v480))%64))^int32(-1))<<(uint(v480)%32)|v480 != v468 {
		goto L128
	} else {
		goto L129
	}
L117:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(72))), 0, 4)))
	if v401 == v471 {
		goto L124
	} else {
		goto L125
	}
L118:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(24))), 0, 1))))
	if v448&int32(2) != 0 {
		v468 = v424
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(40))), 0, 1))))
	if v453 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(4))), 0, 4)))
	v459 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 68, 2))))
	if v459&int32(1) != 0 {
		v468 = v424
		goto L117
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415+int32(20))), 0, 4)))
	v468 = int32(1)<<(uint(v465)%32) | v424
	goto L117
L123:
	;
	goto L122
L124:
	;
	v474 = v415 + int32(56)
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	if v475 == v358 {
		v415 = v474
		v424 = v468
		goto L115
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	goto L116
L127:
	;
	goto L126
L128:
	;
	v568 = v415 + int32(56)
	goto L111
L129:
	;
	goto L130
L130:
	;
	v495 = v358 + int32(168)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 172, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 168, 4)))
	if v497 != 0 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	if v161 != 0 {
		goto L139
	} else {
		goto L140
	}
L132:
	;
	v507 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496+v505)), 0, 1))) = uint8(v507)
	goto L131
L133:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 176, 4)))
	if base.Ui32(v496) < base.Ui32(v498) {
		v505 = v497
		goto L132
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v502 = F__ZN13Binary_string11realloc_rawEm(m, v495, v496+int32(1))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L16
	} else {
		goto L137
	}
L136:
	;
	goto L135
L137:
	;
	if v502 != 0 {
		goto L131
	} else {
		goto L138
	}
L138:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v505 = v504
	goto L132
L139:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v161, v510)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L16
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	v514 = int32(1)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 84, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 210, 1))) = uint8(v514)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v519 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 64, 8)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 148, 4)))
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 64, 8))) = v519 | v521
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 56, 8)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 148, 4)))
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 56, 8))) = v525 | v527
	v330 = v330 | v361
	v336 = v514
	v337 = v357
	goto L99
L142:
	;
	goto L141
L143:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535+int32(16))), 0, 4)))
	if v561 != v401 {
		v568 = v535
		goto L111
	} else {
		goto L145
	}
L144:
	;
	v568 = v535
	goto L111
L145:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	if v565 == v358 {
		v535 = v535 + int32(56)
		goto L143
	} else {
		goto L146
	}
L146:
	;
	goto L144
L147:
	;
	goto L110
L148:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 604, 4)))
	if v612 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = int32(16780264)
	v619 = int32(0)
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 24, 4)))
	if v621 == int32(5) {
		v647 = v619
		goto L153
	} else {
		goto L154
	}
L150:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 600, 4)))
	v617 = v613
	goto L149
L151:
	;
	goto L152
L152:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v617 = v614 + int32(232)
	goto L149
L153:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	if v649 != 0 {
		goto L158
	} else {
		goto L159
	}
L154:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 9964, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 12, 4)))
	if v625 == int32(3) {
		v647 = v619
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 20, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 4)))
	if v628 == v629 {
		v647 = v619
		goto L153
	} else {
		goto L156
	}
L156:
	;
	v632 = v29 + int32(12)
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 8, 4))) = v633
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 4, 4))) = v635
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 12, 4))) = v637
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 20, 4))) = v639
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 16, 4))) = v641
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 24, 4))) = v643
	goto L157
L157:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 9964, 4)))
	v647 = v645
	goto L153
L158:
	;
	v651 = v649
	v652 = v69
	v655 = v648
	goto L161
L159:
	;
	goto L160
L160:
	;
	if v607 == int64(0) {
		goto L185
	} else {
		goto L186
	}
L161:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 148, 4)))
	if v676 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L160
L163:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 0, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743)), 4, 4)))
	if v744 != 0 {
		v651 = v744
		v652 = v739
		v655 = v743
		goto L161
	} else {
		goto L184
	}
L164:
	;
	v739 = v655
	goto L163
L165:
	;
	goto L166
L166:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 548, 4)))
	v680 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 440, 8)))
	if v680&v607 != int64(0) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 668, 4))) = v68
	v739 = v655
	goto L163
L168:
	;
	goto L169
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 668, 4))) = int32(0)
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4)))
	v691 = v689 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = v691
	if v691 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4))) = v688
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 600, 4)))
	v701 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 16, 8)))
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 148, 4)))
	v703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 16, 8))) = v701 & (v703 ^ int64(-1))
	goto L175
L171:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	if v693 != v694 {
		goto L170
	} else {
		goto L174
	}
L172:
	;
	v696 = v69
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v696
	goto L170
L174:
	;
	v696 = v652
	goto L173
L175:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 20, 4)))
	v711 = F_alloc_root(m, v709, int32(8))
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v711 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L177:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L16
	} else {
		goto L179
	}
L178:
	;
	goto L176
L179:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 608, 4))) = v617
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 604, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 604, 4))) = v737
	v739 = v652
	goto L163
L181:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721)), 0, 4))) = int32(0)
	goto L180
L182:
	;
	goto L183
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 4, 4))) = v651
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = int32(18584248)
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 4))) = v711
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4))) = v730
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 4))) = v732 + int32(1)
	goto L180
L184:
	;
	goto L162
L185:
	;
	v774 = v617
	goto L188
L186:
	;
	v844 = v67
	goto L187
L187:
	;
	if v647 == int32(0) {
		goto L7
	} else {
		goto L201
	}
L188:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 4, 4)))
	if v68 != v800 {
		v774 = v799
		goto L188
	} else {
		goto L190
	}
L189:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 0, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 4)))
	v805 = v803 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 8, 4))) = v805
	if v805 != 0 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	goto L189
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4))) = v802
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814)), 0, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 252, 4)))
	v818 = v816 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 252, 4))) = v818
	if v818 != 0 {
		goto L197
	} else {
		goto L198
	}
L192:
	;
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 4)))
	if v807 != v808 {
		goto L191
	} else {
		goto L195
	}
L193:
	;
	v810 = v617
	goto L194
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4))) = v810
	goto L191
L195:
	;
	v810 = v774
	goto L194
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v815
	v844 = v52
	goto L187
L197:
	;
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 248, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	if v820 != v821 {
		goto L196
	} else {
		goto L200
	}
L198:
	;
	v823 = v40
	goto L199
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 248, 4))) = v823
	goto L196
L200:
	;
	v823 = v52
	goto L199
L201:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v857 = v29 + int32(12)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 8, 4))) = v858
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 4, 4))) = v860
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 12, 4))) = v862
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 20, 4))) = v864
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 16, 4))) = v866
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 24, 4))) = v868
	goto L202
L202:
	;
	goto L15
L203:
	;
	{
		m.ExcTag = uint32(v896)
		m.ExcVals[0] = uint64(v897)
		m.ExcPending = 1
	}
	goto L13
L204:
	;
	{
		m.ExcTag = uint32(v931)
		m.ExcVals[0] = uint64(v932)
		m.ExcPending = 1
	}
	goto L10
L205:
	;
	goto L206
L206:
	;
	{
		m.ExcTag = uint32(v966)
		m.ExcVals[0] = uint64(v967)
		m.ExcPending = 1
	}
	goto L208
L208:
	;
	goto L3
L209:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4)))
	if v1018 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L210:
	;
	if v1003&int32(1) != 0 {
		goto L209
	} else {
		goto L211
	}
L211:
	;
	goto L212
L212:
	;
	F__ZN11Json_writer9end_arrayEv(m, v991)
	mBase = m.M
	v1011 = m.ExcPending
	if v1011 != 0 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	goto L209
L214:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L3
	} else {
		goto L216
	}
L215:
	;
	goto L213
L216:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L217:
	;
	v1032 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 68, 4)))
	if v1032 == int32(0) {
		v52 = v994
		goto L4
	} else {
		goto L225
	}
L218:
	;
	v1021 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 1))))
	if v1021&int32(1) != 0 {
		goto L217
	} else {
		goto L219
	}
L219:
	;
	goto L220
L220:
	;
	F__ZN11Json_writer10end_objectEv(m, v1018)
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	goto L217
L222:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v1031 = m.ExcPending
	if v1031 != 0 {
		goto L3
	} else {
		goto L224
	}
L223:
	;
	goto L221
L224:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L225:
	;
	v1035 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 76, 1))))
	if v1035&int32(1) != 0 {
		v52 = v994
		goto L4
	} else {
		goto L226
	}
L226:
	;
	F__ZN11Json_writer10end_objectEv(m, v1032)
	mBase = m.M
	v1039 = m.ExcPending
	if v1039 != 0 {
		goto L3
	} else {
		goto L227
	}
L227:
	;
	v52 = v994
	goto L4
L228:
	;
	return int32(0)
L229:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z24set_sys_var_value_originPvN7sys_var5whereEPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471000, 0, 4)))
	if v7 != 0 {
		v11 = int32(0)
		for {
			v13 = int32(27470988)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 12, 4)))
			if base.Ui32(v11) < base.Ui32(v15) {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470988, 20, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v11*int32(12))), 8, 4)))
				v22 = v21
			} else {
				v22 = int32(0)
			}
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
			if l0 == v23 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 96, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 100, 4))) = l2
			} else {
			}
			v28 = v11 + int32(1)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471000, 0, 4)))
			if base.Ui32(v28) < base.Ui32(v30) {
				v11 = v28
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	return
}
